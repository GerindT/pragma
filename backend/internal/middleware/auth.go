package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func AuthRequired(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			secret = "pyramid-secret-key-change-in-production"
		}

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid claims"})
			return
		}

		userID := int(claims["user_id"].(float64))
		userEmail := claims["email"].(string)
		userName := claims["name"].(string)
		userRole := claims["role"].(string)

		// Check active session
		tokenHash := sha256Hex(tokenStr)
		var sessionID int
		err = db.QueryRow(c.Request.Context(),
			`SELECT id FROM active_sessions WHERE token_hash=$1 AND is_valid=true`,
			tokenHash).Scan(&sessionID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "session expired or invalidated"})
			return
		}

		// Update last_seen_at
		_, _ = db.Exec(c.Request.Context(),
			`UPDATE active_sessions SET last_seen_at=NOW() WHERE id=$1`, sessionID)

		// Check users.is_active
		var isActive bool
		err = db.QueryRow(c.Request.Context(),
			`SELECT COALESCE(is_active, true) FROM users WHERE id=$1`, userID).Scan(&isActive)
		if err != nil || !isActive {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "account deactivated"})
			return
		}

		c.Set("user_id", userID)
		c.Set("user_email", userEmail)
		c.Set("user_name", userName)
		c.Set("user_role", userRole)

		c.Next()
	}
}

func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("user_role")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "no role"})
			return
		}

		userRole := role.(string)
		for _, r := range roles {
			if userRole == r {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
	}
}

func sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
