package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/audit"
	"github.com/pyramid-backstage/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type AdminHandler struct{ db *pgxpool.Pool }

func RegisterAdminRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &AdminHandler{db: db}
	admin := r.Group("/admin")
	{
		admin.GET("/users", h.ListUsers)
		admin.POST("/users", h.CreateUser)
		admin.PUT("/users/:id", h.UpdateUser)
		admin.PUT("/users/:id/deactivate", h.DeactivateUser)
		admin.PUT("/users/:id/activate", h.ActivateUser)
		admin.PUT("/users/:id/reset-password", h.ResetPassword)
		admin.GET("/audit-logs", h.ListAuditLogs)
		admin.GET("/sessions", h.ListSessions)
		admin.DELETE("/sessions/:id", h.DeleteSession)
		admin.DELETE("/sessions/user/:id", h.DeleteUserSessions)
	}
}

// ────────────────────────────── Users ──────────────────────────────

func (h *AdminHandler) ListUsers(c *gin.Context) {
	rows, err := h.db.Query(c.Request.Context(),
		`SELECT id, name, email, role, COALESCE(is_active, true) AS is_active,
		        COALESCE(last_login_at, created_at) AS last_login_at, COALESCE(login_count, 0) AS login_count,
		        COALESCE(created_by, '') AS created_by, COALESCE(avatar_initials, '') AS avatar_initials,
		        created_at
		 FROM users ORDER BY created_at DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type UserRow struct {
		ID             int        `json:"id"`
		Name           string     `json:"name"`
		Email          string     `json:"email"`
		Role           string     `json:"role"`
		IsActive       bool       `json:"is_active"`
		LastLoginAt    *time.Time `json:"last_login_at"`
		LoginCount     int        `json:"login_count"`
		CreatedBy      string     `json:"created_by"`
		AvatarInitials string     `json:"avatar_initials"`
		CreatedAt      time.Time  `json:"created_at"`
	}

	var users []UserRow
	for rows.Next() {
		var u UserRow
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.IsActive,
			&u.LastLoginAt, &u.LoginCount, &u.CreatedBy, &u.AvatarInitials, &u.CreatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		users = append(users, u)
	}
	c.JSON(http.StatusOK, gin.H{"data": users, "total": len(users)})
}

func (h *AdminHandler) CreateUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	// Get current user's name for created_by
	createdByName, _ := c.Get("user_name")
	createdBy := ""
	if n, ok := createdByName.(string); ok {
		createdBy = n
	}

	// Generate avatar_initials from name
	initials := generateInitials(req.Name)

	var userID int
	var createdAt time.Time
	err = h.db.QueryRow(c.Request.Context(),
		`INSERT INTO users (name, email, password, role, created_by, avatar_initials)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, created_at`,
		req.Name, req.Email, string(hash), req.Role, createdBy, initials,
	).Scan(&userID, &createdAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "user_created", "user", userID, fmt.Sprintf("created user %s", req.Email), "", "")

	c.JSON(http.StatusCreated, gin.H{
		"data": gin.H{
			"id":              userID,
			"name":            req.Name,
			"email":           req.Email,
			"role":            req.Role,
			"is_active":       true,
			"created_by":      createdBy,
			"avatar_initials": initials,
			"created_at":      createdAt,
		},
	})
}

func (h *AdminHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err = h.db.Exec(c.Request.Context(),
		`UPDATE users SET name=$1, email=$2, role=$3 WHERE id=$4`,
		req.Name, req.Email, req.Role, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "user_updated", "user", id, fmt.Sprintf("updated user %d", id), "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "updated"}})
}

func (h *AdminHandler) DeactivateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	_, err = h.db.Exec(c.Request.Context(),
		`UPDATE users SET is_active=false WHERE id=$1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Invalidate all sessions for this user
	_, _ = h.db.Exec(c.Request.Context(),
		`UPDATE active_sessions SET is_valid=false WHERE user_id=$1`, id)

	audit.LogAudit(h.db, c, 0, "", "", "user_deactivated", "user", id, fmt.Sprintf("deactivated user %d", id), "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "user deactivated"}})
}

func (h *AdminHandler) ActivateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	_, err = h.db.Exec(c.Request.Context(),
		`UPDATE users SET is_active=true WHERE id=$1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "user_activated", "user", id, fmt.Sprintf("activated user %d", id), "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "user activated"}})
}

func (h *AdminHandler) ResetPassword(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var req models.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	_, err = h.db.Exec(c.Request.Context(),
		`UPDATE users SET password=$1 WHERE id=$2`, string(hash), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Kill all sessions for this user
	_, _ = h.db.Exec(c.Request.Context(),
		`UPDATE active_sessions SET is_valid=false WHERE user_id=$1 AND is_valid=true`, id)

	audit.LogAudit(h.db, c, 0, "", "", "password_reset", "user", id, fmt.Sprintf("password reset for user %d", id), "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "password reset, all sessions revoked"}})
}

// ────────────────────────────── Audit Logs ──────────────────────────────

func (h *AdminHandler) ListAuditLogs(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "50")
	offsetStr := c.DefaultQuery("offset", "0")
	userIDStr := c.Query("user_id")
	action := c.Query("action")
	entityType := c.Query("entity_type")
	dateFrom := c.Query("date_from")
	dateTo := c.Query("date_to")

	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 {
		limit = 50
	}

	baseQuery := `SELECT id, user_id, user_email, user_role, action, entity_type, entity_id, details, ip_address, user_agent, created_at FROM audit_logs`
	countQuery := `SELECT COUNT(*) FROM audit_logs`

	var conditions []string
	var args []interface{}
	argIdx := 1

	if userIDStr != "" {
		userID, _ := strconv.Atoi(userIDStr)
		conditions = append(conditions, fmt.Sprintf("user_id=$%d", argIdx))
		args = append(args, userID)
		argIdx++
	}
	if action != "" {
		conditions = append(conditions, fmt.Sprintf("action=$%d", argIdx))
		args = append(args, action)
		argIdx++
	}
	if entityType != "" {
		conditions = append(conditions, fmt.Sprintf("entity_type=$%d", argIdx))
		args = append(args, entityType)
		argIdx++
	}
	if dateFrom != "" {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d::timestamptz", argIdx))
		args = append(args, dateFrom)
		argIdx++
	}
	if dateTo != "" {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d::timestamptz", argIdx))
		args = append(args, dateTo)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	// Get total count
	var total int
	err := h.db.QueryRow(c.Request.Context(), countQuery+whereClause, args...).Scan(&total)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Paginated query
	orderAndLimit := fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := h.db.Query(c.Request.Context(), baseQuery+whereClause+orderAndLimit, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type AuditLogRow struct {
		ID         int             `json:"id"`
		UserID     *int            `json:"user_id"`
		UserEmail  *string         `json:"user_email"`
		UserRole   *string         `json:"user_role"`
		Action     *string         `json:"action"`
		EntityType *string         `json:"entity_type"`
		EntityID   *int            `json:"entity_id"`
		Details    json.RawMessage `json:"details"`
		IPAddress  *string         `json:"ip_address"`
		UserAgent  *string         `json:"user_agent"`
		CreatedAt  time.Time       `json:"created_at"`
	}

	var logs []map[string]interface{}
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		entry := map[string]interface{}{
			"id": vals[0], "user_id": vals[1], "user_email": vals[2], "user_role": vals[3],
			"action": vals[4], "entity_type": vals[5], "entity_id": vals[6],
			"details": stringify(vals[7]), "ip_address": stringify(vals[8]),
			"user_agent": stringify(vals[9]), "created_at": vals[10],
		}
		logs = append(logs, entry)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   logs,
		"total":  total,
	})
}

func stringify(v interface{}) string {
	if v == nil { return "" }
	if s, ok := v.(string); ok { return s }
	if b, ok := v.([]byte); ok { return string(b) }
	return fmt.Sprintf("%v", v)
}

// ────────────────────────────── Sessions ──────────────────────────────

func (h *AdminHandler) ListSessions(c *gin.Context) {
	rows, err := h.db.Query(c.Request.Context(),
		`SELECT s.id, s.user_id, u.name, u.email, u.role,
		        s.ip_address, s.user_agent, s.last_seen_at, s.created_at
		 FROM active_sessions s
		 JOIN users u ON s.user_id = u.id
		 WHERE s.is_valid = true
		 ORDER BY s.last_seen_at DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type SessionRow struct {
		ID         int       `json:"id"`
		UserID     int       `json:"user_id"`
		UserName   string    `json:"user_name"`
		UserEmail  string    `json:"user_email"`
		UserRole   string    `json:"user_role"`
		IP         string    `json:"ip"`
		UserAgent  string    `json:"user_agent"`
		LastSeen   time.Time `json:"last_seen"`
		CreatedAt  time.Time `json:"created_at"`
	}

	var sessions []SessionRow
	for rows.Next() {
		var s SessionRow
		if err := rows.Scan(&s.ID, &s.UserID, &s.UserName, &s.UserEmail, &s.UserRole,
			&s.IP, &s.UserAgent, &s.LastSeen, &s.CreatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		sessions = append(sessions, s)
	}
	c.JSON(http.StatusOK, gin.H{"data": sessions, "total": len(sessions)})
}

func (h *AdminHandler) DeleteSession(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid session id"})
		return
	}

	_, err = h.db.Exec(c.Request.Context(),
		`UPDATE active_sessions SET is_valid=false WHERE id=$1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "session_revoked", "session", id, "admin revoked session", "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "session revoked"}})
}

func (h *AdminHandler) DeleteUserSessions(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	_, err = h.db.Exec(c.Request.Context(),
		`UPDATE active_sessions SET is_valid=false WHERE user_id=$1 AND is_valid=true`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "all_sessions_revoked", "user", id, "admin revoked all sessions", "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "all user sessions revoked"}})
}

// ────────────────────────────── Helpers ──────────────────────────────

func generateInitials(name string) string {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return ""
	}
	if len(parts) == 1 {
		if len(parts[0]) > 0 {
			return strings.ToUpper(string(parts[0][0]))
		}
		return ""
	}
	first := string(parts[0][0])
	last := string(parts[len(parts)-1][0])
	return strings.ToUpper(first + last)
}
