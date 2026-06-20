package audit

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// LogAudit writes an audit entry into the audit_logs table.
//
// If userID is 0, the function attempts to auto-extract user information
// from the gin.Context. Supply a nil ctx if running outside an HTTP request.
func LogAudit(db *pgxpool.Pool, ctx *gin.Context, userID int, userEmail, userRole, action, entityType string, entityID int, details, ip, userAgent string) {
	// Auto-extract from context when userID is 0.
	if userID == 0 && ctx != nil {
		if id, ok := ctx.Get("user_id"); ok {
			if v, ok := id.(int); ok {
				userID = v
			} else if v, ok := id.(float64); ok {
				userID = int(v)
			}
		}
		if e, ok := ctx.Get("user_email"); ok {
			userEmail, _ = e.(string)
		}
		if r, ok := ctx.Get("user_role"); ok {
			userRole, _ = r.(string)
		}
	}

	if ctx != nil {
		if ip == "" {
			ip = ctx.ClientIP()
		}
		if userAgent == "" {
			userAgent = ctx.GetHeader("User-Agent")
		}
	}

	// Fire-and-forget: we do not block the request on audit logging.
	go func() {
		_, _ = db.Exec(context.Background(),
			`INSERT INTO audit_logs (user_id, user_email, user_role, action, entity_type, entity_id, details, ip_address, user_agent)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			userID, userEmail, userRole, action, entityType, entityID, details, ip, userAgent,
		)
	}()
}
