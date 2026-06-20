package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/availability"
	"github.com/pyramid-backstage/backend/internal/eventsutil"
	"github.com/pyramid-backstage/backend/internal/inventory"
)

type DashboardHandler struct{ db *pgxpool.Pool }

func RegisterDashboardRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &DashboardHandler{db: db}
	r.GET("/dashboard", h.Dashboard)
}

func (h *DashboardHandler) Dashboard(c *gin.Context) {
	ctx := c.Request.Context()
	now := time.Now()
	today := now.Format("2006-01-02")
	weekEnd := now.AddDate(0, 0, 6)

	var totalEvents, confirmedEvents, pendingInquiries, availableSpaces, totalAssets, assetsInUse int
	var overdueTasks, lowStockCount, materialsPendingCount, materialsOverdueReturnCount int

	h.db.QueryRow(ctx, `SELECT COUNT(*) FROM events`).Scan(&totalEvents)
	h.db.QueryRow(ctx, `SELECT COUNT(*) FROM events WHERE status='confirmed'`).Scan(&confirmedEvents)
	h.db.QueryRow(ctx, `SELECT COUNT(*) FROM events WHERE status IN ('draft','pending','review')`).Scan(&pendingInquiries)
	h.db.QueryRow(ctx, `SELECT COUNT(*) FROM spaces WHERE status='available'`).Scan(&availableSpaces)
	h.db.QueryRow(ctx, `SELECT COUNT(*) FROM assets`).Scan(&totalAssets)
	h.db.QueryRow(ctx, `SELECT COUNT(*) FROM assets WHERE available < quantity`).Scan(&assetsInUse)
	h.db.QueryRow(ctx, `SELECT COUNT(*) FROM assets WHERE available < 5`).Scan(&lowStockCount)
	h.db.QueryRow(ctx, `SELECT COUNT(*) FROM events WHERE materials_status = 'pending'`).Scan(&materialsPendingCount)
	materialsOverdueReturnCount, _ = inventory.OverdueReturnCount(ctx, h.db)
	h.db.QueryRow(ctx, `SELECT COUNT(*) FROM tasks WHERE status != 'done' AND due_date < NOW()`).Scan(&overdueTasks)

	conflicts, _ := availability.SpaceConflicts(ctx, h.db, now, weekEnd)
	occupancy, _ := availability.OccupancyGrid(ctx, h.db, now, weekEnd)

	var spacesBookedToday int
	h.db.QueryRow(ctx, `
		SELECT COUNT(DISTINCT COALESCE(es.space_id, e.space_id))
		FROM events e
		LEFT JOIN event_slots es ON es.event_id = e.id AND es.slot_date = $1::date
		WHERE e.status IN ('draft','pending','review','confirmed','in_progress')
		  AND (
		    es.id IS NOT NULL
		    OR (e.space_id IS NOT NULL AND e.start_date::date <= $1::date AND COALESCE(e.end_date, e.start_date)::date >= $1::date)
		  )`, today).Scan(&spacesBookedToday)

	stats := gin.H{
		"total_events":          totalEvents,
		"confirmed_events":      confirmedEvents,
		"pending_inquiries":     pendingInquiries,
		"available_spaces":      availableSpaces,
		"spaces_booked_today":   spacesBookedToday,
		"total_assets":          totalAssets,
		"assets_in_use":         assetsInUse,
		"pending_tasks":         0,
		"overdue_tasks":         overdueTasks,
	}

	actionCounts := gin.H{
		"pending_inquiry_count":   pendingInquiries,
		"conflicts_count":         len(conflicts),
		"low_stock_count":         lowStockCount,
		"overdue_tasks_count":     overdueTasks,
		"materials_pending_count":        materialsPendingCount,
		"materials_overdue_return_count": materialsOverdueReturnCount,
	}

	// Rich upcoming events
	type upcomingEvent struct {
		ID             int        `json:"id"`
		Name           string     `json:"name"`
		RefNumber      string     `json:"ref_number"`
		Status         string     `json:"status"`
		StatusLabel    string     `json:"status_label"`
		StartDate      *time.Time `json:"start_date"`
		AttendeeCount  int        `json:"attendee_count"`
		SpaceID        *int       `json:"space_id"`
		SpaceName      string     `json:"space_name"`
		FirstSlotDate  string     `json:"first_slot_date"`
		FirstSlotLabel string     `json:"first_slot_label"`
		FirstSlotTime  string     `json:"first_slot_time"`
		QuoteTotal     float64    `json:"quote_total"`
		SubmissionType string     `json:"submission_type"`
	}
	var upcoming []upcomingEvent
	rows, err := h.db.Query(ctx, `
		SELECT e.id, e.name, COALESCE(e.ref_number,''), e.status, COALESCE(e.status_label,''),
		       e.start_date, COALESCE(e.attendee_count,0), e.space_id, COALESCE(s.name,''),
		       COALESCE(e.quote_total,0), COALESCE(e.special_requirements,'')
		FROM events e
		LEFT JOIN spaces s ON s.id = e.space_id
		WHERE e.start_date >= NOW() - INTERVAL '1 day'
		  AND e.status NOT IN ('done','cancelled')
		ORDER BY e.start_date ASC NULLS LAST
		LIMIT 8`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var ue upcomingEvent
			var specialReq string
			if rows.Scan(&ue.ID, &ue.Name, &ue.RefNumber, &ue.Status, &ue.StatusLabel,
				&ue.StartDate, &ue.AttendeeCount, &ue.SpaceID, &ue.SpaceName,
				&ue.QuoteTotal, &specialReq) == nil {
				ue.SubmissionType = eventsutil.SubmissionType(specialReq)
				slots, _ := eventsutil.LoadEventSlots(ctx, h.db, ue.ID)
				if len(slots) > 0 {
					ue.FirstSlotDate = slots[0].Date
					ue.FirstSlotLabel = slots[0].Label
					ue.FirstSlotTime = slots[0].StartTime + " – " + slots[0].EndTime
				} else if ue.StartDate != nil {
					ue.FirstSlotDate = ue.StartDate.Format("2006-01-02")
				}
				upcoming = append(upcoming, ue)
			}
		}
	}
	if upcoming == nil {
		upcoming = []upcomingEvent{}
	}

	type recentActivity struct {
		Action     string    `json:"action"`
		UserEmail  string    `json:"user_email"`
		EntityType string    `json:"entity_type"`
		CreatedAt  time.Time `json:"created_at"`
	}
	var activity []recentActivity
	rows2, err := h.db.Query(ctx,
		`SELECT action, COALESCE(user_email,''), COALESCE(entity_type,''), created_at
		 FROM audit_logs ORDER BY created_at DESC LIMIT 10`)
	if err == nil {
		defer rows2.Close()
		for rows2.Next() {
			var ra recentActivity
			if rows2.Scan(&ra.Action, &ra.UserEmail, &ra.EntityType, &ra.CreatedAt) == nil {
				activity = append(activity, ra)
			}
		}
	}
	if activity == nil {
		activity = []recentActivity{}
	}

	type lowStockAsset struct {
		ID           int    `json:"id"`
		Name         string `json:"name"`
		Category     string `json:"category"`
		Available    int    `json:"available"`
		DemandWeek   int    `json:"demand_this_week"`
	}
	var lowStock []lowStockAsset
	rows3, err := h.db.Query(ctx, `
		SELECT a.id, a.name, COALESCE(a.category,''), a.available,
		       COALESCE((
		         SELECT SUM(ea.quantity)::int FROM event_assets ea
		         JOIN events e ON e.id = ea.event_id
		         WHERE ea.asset_id = a.id
		           AND e.status IN ('confirmed','in_progress','pending')
		           AND e.start_date <= NOW() + INTERVAL '7 days'
		       ), 0)
		FROM assets a
		WHERE a.available < 5
		ORDER BY a.available ASC`)
	if err == nil {
		defer rows3.Close()
		for rows3.Next() {
			var ls lowStockAsset
			if rows3.Scan(&ls.ID, &ls.Name, &ls.Category, &ls.Available, &ls.DemandWeek) == nil {
				lowStock = append(lowStock, ls)
			}
		}
	}
	if lowStock == nil {
		lowStock = []lowStockAsset{}
	}

	if conflicts == nil {
		conflicts = []availability.Conflict{}
	}
	if occupancy == nil {
		occupancy = []availability.SpaceOccupancy{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"stats":            stats,
			"action_counts":    actionCounts,
			"upcoming_events":  upcoming,
			"recent_activity":  activity,
			"low_stock_assets": lowStock,
			"conflict_alerts":  conflicts,
			"occupancy":        occupancy,
		},
	})
}
