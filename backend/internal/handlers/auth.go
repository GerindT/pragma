package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/audit"
	"github.com/pyramid-backstage/backend/internal/middleware"
	"github.com/pyramid-backstage/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct{ db *pgxpool.Pool }

func RegisterAuthRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &AuthHandler{db: db}
	auth := r.Group("/auth")
	{
		auth.POST("/login", middleware.LoginRateLimit(), h.Login)
		auth.POST("/register", middleware.LoginRateLimit(), h.Register)
		auth.POST("/logout", h.Logout)
		auth.GET("/me", h.Me)
	}
}

// POST /api/auth/login — works for ALL roles (admin, staff, customer)
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	ip := c.ClientIP()

	// Check if IP is locked
	var lockedUntil *time.Time
	err := h.db.QueryRow(c.Request.Context(),
		`SELECT locked_until FROM login_attempts WHERE ip_address=$1 AND locked_until > NOW()`,
		ip).Scan(&lockedUntil)
	if err == nil && lockedUntil != nil {
		c.JSON(http.StatusLocked, gin.H{"error": "IP is temporarily locked due to too many failed attempts", "locked_until": lockedUntil})
		return
	}

	var user models.User
	scanErr := h.db.QueryRow(c.Request.Context(),
		`SELECT id, email, password, name, role, COALESCE(is_active, true),
		        COALESCE(phone,''), COALESCE(company,''), COALESCE(is_verified, false),
		        COALESCE(last_login_at, 'epoch'::timestamptz), COALESCE(login_count, 0),
		        COALESCE(created_by,''), COALESCE(avatar_initials,''), created_at, COALESCE(updated_at, created_at)
		 FROM users WHERE email=$1`, req.Email).
		Scan(&user.ID, &user.Email, &user.Password, &user.Name, &user.Role, &user.IsActive,
			&user.Phone, &user.Company, &user.IsVerified,
			&user.LastLoginAt, &user.LoginCount,
			&user.CreatedBy, &user.AvatarInitials, &user.CreatedAt, &user.UpdatedAt)

	if scanErr != nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		// Failed login: upsert login_attempts
		_, _ = h.db.Exec(c.Request.Context(),
			`INSERT INTO login_attempts (ip_address, attempt_count, first_attempt)
			 VALUES ($1, 1, NOW())
			 ON CONFLICT (ip_address) DO UPDATE
			 SET attempt_count = login_attempts.attempt_count + 1,
			     first_attempt = CASE
			         WHEN login_attempts.first_attempt IS NULL OR login_attempts.first_attempt < NOW() - INTERVAL '5 minutes'
			         THEN NOW()
			         ELSE login_attempts.first_attempt
			     END`,
			ip)

		// Check if we should lock
		var attemptCount int
		var firstAttempt time.Time
		err := h.db.QueryRow(c.Request.Context(),
			`SELECT attempt_count, COALESCE(first_attempt, NOW()) FROM login_attempts WHERE ip_address=$1`, ip).
			Scan(&attemptCount, &firstAttempt)
		if err == nil && attemptCount >= 3 && time.Since(firstAttempt) < 5*time.Minute {
			_, _ = h.db.Exec(c.Request.Context(),
				`UPDATE login_attempts SET locked_until=$1 WHERE ip_address=$2`,
				time.Now().Add(15*time.Minute), ip)
		}

		audit.LogAudit(h.db, c, 0, req.Email, "", "login_failed", "auth", 0, "invalid credentials", ip, c.GetHeader("User-Agent"))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	// Check if user is active
	if !user.IsActive {
		audit.LogAudit(h.db, c, user.ID, user.Email, user.Role, "login_failed", "auth", 0, "account deactivated", ip, c.GetHeader("User-Agent"))
		c.JSON(http.StatusForbidden, gin.H{"error": "account deactivated"})
		return
	}

	// Success: clear login_attempts
	_, _ = h.db.Exec(c.Request.Context(),
		`DELETE FROM login_attempts WHERE ip_address=$1`, ip)

	// Update last_login_at and login_count
	_, _ = h.db.Exec(c.Request.Context(),
		`UPDATE users SET last_login_at=NOW(), login_count=COALESCE(login_count,0)+1, updated_at=NOW() WHERE id=$1`, user.ID)

	// Issue token
	token, err := issueToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to issue token"})
		return
	}

	// Create active_sessions record
	tokenHash := sha256Hex(token)
	userAgent := c.GetHeader("User-Agent")
	_, _ = h.db.Exec(c.Request.Context(),
		`INSERT INTO active_sessions (user_id, token_hash, ip_address, user_agent)
		 VALUES ($1, $2, $3, $4)`,
		user.ID, tokenHash, ip, userAgent)

	// Audit: login_success
	audit.LogAudit(h.db, c, user.ID, user.Email, user.Role, "login_success", "auth", 0, "", ip, userAgent)

	// Refresh user data (last_login_at, login_count)
	_ = h.db.QueryRow(c.Request.Context(),
		`SELECT COALESCE(last_login_at, NOW()), COALESCE(login_count, 1) FROM users WHERE id=$1`, user.ID).
		Scan(&user.LastLoginAt, &user.LoginCount)

	c.JSON(http.StatusOK, gin.H{
		"data": models.LoginResponse{
			Token: token,
			User:  user,
		},
	})
}

// POST /api/auth/register — customer self-registration (role forced to 'customer')
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(req.Password) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password must be at least 6 characters"})
		return
	}

	// Check email unique across ALL users
	var exists bool
	err := h.db.QueryRow(c.Request.Context(),
		`SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)`, req.Email).Scan(&exists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	if exists {
		c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
		return
	}

	// Hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	var user models.User
	err = h.db.QueryRow(c.Request.Context(),
		`INSERT INTO users (name, email, password, role, phone, company, is_verified)
		 VALUES ($1, $2, $3, 'customer', $4, $5, false)
		 RETURNING id, name, email, role, phone, company, is_verified, is_active, created_at, updated_at`,
		req.Name, req.Email, string(hashed), req.Phone, req.Company,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Role, &user.Phone, &user.Company,
		&user.IsVerified, &user.IsActive, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create account"})
		return
	}

	// Issue JWT
	token, err := issueToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to issue token"})
		return
	}

	// Create active_sessions record
	tokenHash := sha256Hex(token)
	ip := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")
	_, _ = h.db.Exec(c.Request.Context(),
		`INSERT INTO active_sessions (user_id, token_hash, ip_address, user_agent)
		 VALUES ($1, $2, $3, $4)`,
		user.ID, tokenHash, ip, userAgent)

	// Update login stats
	_, _ = h.db.Exec(c.Request.Context(),
		`UPDATE users SET last_login_at=NOW(), login_count=1 WHERE id=$1`, user.ID)

	audit.LogAudit(h.db, c, user.ID, user.Email, "customer", "customer_register", "customer", user.ID, "", ip, userAgent)

	c.JSON(http.StatusCreated, gin.H{
		"data": models.LoginResponse{
			Token: token,
			User:  user,
		},
	})
}

// POST /api/auth/logout — invalidates session
func (h *AuthHandler) Logout(c *gin.Context) {
	header := c.GetHeader("Authorization")
	if header == "" || !strings.HasPrefix(header, "Bearer ") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing token"})
		return
	}
	tokenStr := strings.TrimPrefix(header, "Bearer ")
	tokenHash := sha256Hex(tokenStr)

	result, err := h.db.Exec(c.Request.Context(),
		`UPDATE active_sessions SET is_valid=false WHERE token_hash=$1 AND is_valid=true`, tokenHash)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to logout"})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "logout", "auth", 0, "", "", "")

	if result.RowsAffected() == 0 {
		c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "logged out"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "logged out"}})
}

// GET /api/auth/me — returns user from JWT context (works for all roles)
func (h *AuthHandler) Me(c *gin.Context) {
	userID, _ := c.Get("user_id")
	userRole, _ := c.Get("user_role")
	userName, _ := c.Get("user_name")
	userEmail, _ := c.Get("user_email")

	// Fetch full user profile
	var user models.User
	err := h.db.QueryRow(c.Request.Context(),
		`SELECT id, email, COALESCE(password,''), name, role,
		        COALESCE(phone,''), COALESCE(company,''), COALESCE(is_verified, false),
		        COALESCE(is_active, true),
		        COALESCE(last_login_at, 'epoch'::timestamptz), COALESCE(login_count, 0),
		        COALESCE(created_by,''), COALESCE(avatar_initials,''),
		        created_at, COALESCE(updated_at, created_at)
		 FROM users WHERE id=$1`, userID).
		Scan(&user.ID, &user.Email, &user.Password, &user.Name, &user.Role,
			&user.Phone, &user.Company, &user.IsVerified,
			&user.IsActive,
			&user.LastLoginAt, &user.LoginCount,
			&user.CreatedBy, &user.AvatarInitials,
			&user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	// Clear password from response
	user.Password = ""

	_ = userID
	_ = userRole
	_ = userName
	_ = userEmail

	c.JSON(http.StatusOK, gin.H{"data": user})
}

func issueToken(user models.User) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "pyramid-secret-key-change-in-production"
	}

	now := time.Now()
	expiry := 8 * time.Hour
	if user.Role == "customer" {
		expiry = 24 * time.Hour
	}
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"name":    user.Name,
		"role":    user.Role,
		"exp":     now.Add(expiry).Unix(),
		"iat":     now.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
