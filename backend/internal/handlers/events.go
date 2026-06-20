package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/audit"
	db2 "github.com/pyramid-backstage/backend/internal/db"
	"github.com/pyramid-backstage/backend/internal/eventsutil"
	"github.com/pyramid-backstage/backend/internal/inventory"
	"github.com/pyramid-backstage/backend/internal/layoututil"
	"github.com/pyramid-backstage/backend/internal/models"
	ws2 "github.com/pyramid-backstage/backend/internal/ws"
)

func RegisterEventRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &EventHandler{db: db}
	th := &TaskHandler{db: db}
	events := r.Group("/events")
	{
		events.GET("", h.List)
		events.GET("/conflicts", h.Conflicts)
		events.GET("/:id", h.Get)
		events.POST("", h.Create)
		events.GET("/:id/tasks", th.ListByEvent)
		events.POST("/:id/tasks", th.CreateForEvent)
		events.POST("/:id/generate-tasks", h.GenerateTasks)
		events.POST("/:id/send-quote", h.SendQuote)
		events.POST("/:id/quote/recalculate", h.RecalculateQuote)
		events.POST("/:id/check-space", h.CheckSpace)
		events.PUT("/:id/assign-space", h.AssignSpace)
		events.PUT("/:id/layout", h.UpdateLayout)
		events.PUT("/:id/slots", h.UpdateSlots)
		events.PUT("/:id", h.Update)
		events.DELETE("/:id", h.Delete)
		events.PATCH("/:id/notes", h.UpdateNotes)
		events.POST("/:id/documents", h.UploadDocument)
	}
}

const eventUploadDir = "./uploads/events"

type EventHandler struct{ db *pgxpool.Pool }

const eventSelectCols = `SELECT e.id, e.name, COALESCE(e.description, '') AS description, e.status, e.start_date, e.end_date,
		COALESCE(e.client_name, '') AS client_name,
		COALESCE(e.client_email, '') AS client_email,
		COALESCE(e.client_phone, '') AS client_phone,
		COALESCE(e.client_company, '') AS client_company,
		COALESCE(e.event_type, '') AS event_type,
		e.setup_date, e.teardown_date,
		COALESCE(e.attendee_count, 0) AS attendee_count,
		COALESCE(e.catering_required, false) AS catering_required,
		COALESCE(e.av_required, false) AS av_required,
		COALESCE(e.special_requirements, '') AS special_requirements,
		COALESCE(e.internal_notes, '') AS internal_notes,
		COALESCE(e.quote_total, 0) AS quote_total,
		COALESCE(e.quote_breakdown, '{}'::jsonb) AS quote_breakdown,
		COALESCE(e.status_label, '') AS status_label,
		COALESCE(e.materials_status, 'none') AS materials_status,
		(SELECT COUNT(*)::int FROM event_assets ea WHERE ea.event_id = e.id AND ea.status = 'pending_approval') AS materials_pending_count,
		COALESCE(e.change_log, '[]'::jsonb) AS change_log,
		COALESCE(e.document_urls, '[]'::jsonb) AS document_urls,
		COALESCE(e.custom_layout_json, '[]') AS custom_layout_json,
		COALESCE(e.custom_layout_notes, '') AS custom_layout_notes,
		e.space_id,
		COALESCE(e.ref_number, '') AS ref_number,
		COALESCE(s.name, '') AS space_name,
		e.created_at, e.updated_at`

const eventFromClause = ` FROM events e LEFT JOIN spaces s ON s.id = e.space_id`

func scanEvent(scanner interface {
	Scan(dest ...interface{}) error
}) (models.Event, error) {
	var e models.Event
	err := scanner.Scan(
		&e.ID, &e.Name, &e.Description, &e.Status,
		&e.StartDate, &e.EndDate,
		&e.ClientName, &e.ClientEmail, &e.ClientPhone, &e.ClientCompany,
		&e.EventType,
		&e.SetupDate, &e.TeardownDate,
		&e.AttendeeCount, &e.CateringRequired, &e.AVRequired,
		&e.SpecialRequirements, &e.InternalNotes,
		&e.QuoteTotal, &e.QuoteBreakdown,
		&e.StatusLabel, &e.MaterialsStatus, &e.MaterialsPending, &e.ChangeLog, &e.DocumentURLs,
		&e.CustomLayoutJSON, &e.CustomLayoutNotes,
		&e.SpaceID, &e.RefNumber,
		&e.SpaceName,
		&e.CreatedAt, &e.UpdatedAt,
	)
	if err == nil {
		e.SubmissionType = eventsutil.SubmissionType(e.SpecialRequirements)
	}
	return e, err
}

func (h *EventHandler) enrichEvent(c *gin.Context, e models.Event, withSlots bool) models.Event {
	e.SubmissionType = eventsutil.SubmissionType(e.SpecialRequirements)
	if withSlots {
		slots, err := eventsutil.LoadEventSlots(c.Request.Context(), h.db, e.ID)
		if err == nil {
			e.Slots = slots
		}
	}
	return e
}

func userEmailFromContext(c *gin.Context) string {
	if email, ok := c.Get("user_email"); ok {
		if s, ok := email.(string); ok && s != "" {
			return s
		}
	}
	return "system"
}

func (h *EventHandler) List(c *gin.Context) {
	sql := eventSelectCols + eventFromClause + ` ORDER BY e.created_at DESC`
	rows, err := h.db.Query(c.Request.Context(), sql)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		events = append(events, e)
	}
	c.JSON(http.StatusOK, gin.H{"data": events, "total": len(events)})
}

func (h *EventHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	sql := eventSelectCols + eventFromClause + ` WHERE e.id = $1`
	e, err := scanEvent(h.db.QueryRow(c.Request.Context(), sql, id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}
	e = h.enrichEvent(c, e, true)
	c.JSON(http.StatusOK, gin.H{"data": e})
}

type createEventRequest struct {
	models.Event
	Slots []models.EventSlot `json:"slots"`
}

func (h *EventHandler) Create(c *gin.Context) {
	var req createEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	e := req.Event

	if e.Status == "" {
		e.Status = "draft"
	}
	if e.StatusLabel == "" {
		e.StatusLabel = eventsutil.StatusLabelFor(e.Status)
	}
	refNumber := e.RefNumber
	if refNumber == "" {
		refNumber = eventsutil.GenerateRefNumber()
	}

	spaceID := 0
	if e.SpaceID != nil {
		spaceID = *e.SpaceID
	}

	// Detect space conflicts using date-range check
	if spaceID > 0 && e.StartDate != nil && e.EndDate != nil {
		spaceConflicts, _ := db2.DetectSpaceConflicts(h.db, ctx, spaceID, *e.StartDate, *e.EndDate, 0)
		if len(spaceConflicts) > 0 {
			// Warn but don't block — log conflicts as a warning in the response
			msgData, _ := json.Marshal(map[string]interface{}{
				"space_id":  spaceID,
				"conflicts": spaceConflicts,
			})
			ws2.Broadcast(ws2.Message{Type: "conflict_alert", Data: msgData})
		}
	}

	err := h.db.QueryRow(ctx,
		`INSERT INTO events (
			name, description, status, start_date, end_date,
			client_name, client_email, client_phone, client_company, event_type,
			setup_date, teardown_date, attendee_count, catering_required, av_required,
			special_requirements, internal_notes, quote_total, quote_breakdown,
			status_label, change_log, document_urls, space_id, ref_number
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24)
		RETURNING id, created_at, updated_at`,
		e.Name, e.Description, e.Status, e.StartDate, e.EndDate,
		e.ClientName, e.ClientEmail, e.ClientPhone, e.ClientCompany, e.EventType,
		e.SetupDate, e.TeardownDate, e.AttendeeCount, e.CateringRequired, e.AVRequired,
		e.SpecialRequirements, e.InternalNotes, e.QuoteTotal, e.QuoteBreakdown,
		e.StatusLabel, e.ChangeLog, e.DocumentURLs,
		eventsutil.NullableSpaceID(spaceID), refNumber,
	).Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "event_created", "event", e.ID, fmt.Sprintf("created event: %s", e.Name), "", "")

	slotSpaceID := spaceID
	if len(req.Slots) > 0 && slotSpaceID > 0 {
		if minD, maxD := eventsutil.InsertEventSlots(ctx, h.db, e.ID, slotSpaceID, req.Slots); minD != nil && maxD != nil {
			_, _ = h.db.Exec(ctx,
				`UPDATE events SET start_date = $1, end_date = $2, updated_at = NOW() WHERE id = $3`,
				minD, maxD, e.ID)
		}
	}

	_ = inventory.ProposeEventMaterials(ctx, h.db, e.ID, e.AttendeeCount, e.CateringRequired, e.AVRequired, userEmailFromContext(c))

	created, err := scanEvent(h.db.QueryRow(ctx, eventSelectCols+eventFromClause+` WHERE e.id = $1`, e.ID))
	if err != nil {
		c.JSON(http.StatusCreated, gin.H{"data": e})
		return
	}
	created = h.enrichEvent(c, created, true)
	c.JSON(http.StatusCreated, gin.H{"data": created})
}

func (h *EventHandler) RecalculateQuote(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event id"})
		return
	}
	ctx := c.Request.Context()
	sql := eventSelectCols + eventFromClause + ` WHERE e.id = $1`
	e, err := scanEvent(h.db.QueryRow(ctx, sql, id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}
	slots, _ := eventsutil.LoadEventSlots(ctx, h.db, id)
	email := userEmailFromContext(c)
	q, err := eventsutil.RecalculateAndPersist(ctx, h.db, e, slots, email, "manual_recalc")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	e, _ = scanEvent(h.db.QueryRow(ctx, sql, id))
	e = h.enrichEvent(c, e, true)
	c.JSON(http.StatusOK, gin.H{"data": e, "quote": q})
}

func (h *EventHandler) SendQuote(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event id"})
		return
	}
	ctx := c.Request.Context()
	if ok, _ := inventory.AllMaterialsApproved(ctx, h.db, id); !ok {
		c.JSON(http.StatusConflict, gin.H{"error": "all materials must be approved before sending quote"})
		return
	}
	sql := eventSelectCols + eventFromClause + ` WHERE e.id = $1`
	e, err := scanEvent(h.db.QueryRow(ctx, sql, id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}
	slots, _ := eventsutil.LoadEventSlots(ctx, h.db, id)
	email := userEmailFromContext(c)
	q, err := eventsutil.RecalculateAndPersist(ctx, h.db, e, slots, email, "send_quote")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_ = eventsutil.AppendChangeLogEntry(ctx, h.db, id, map[string]interface{}{
		"action": "quote_sent", "timestamp": now, "user": email, "total": q.Total,
	})
	_, err = h.db.Exec(ctx, `UPDATE events SET status_label = 'Quote Sent', updated_at = NOW() WHERE id = $1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	audit.LogAudit(h.db, c, 0, "", "", "quote_sent", "event", id, fmt.Sprintf("quote sent: €%.2f", q.Total), "", "")

	updated, _ := scanEvent(h.db.QueryRow(ctx, sql, id))
	updated = h.enrichEvent(c, updated, true)
	c.JSON(http.StatusOK, gin.H{"data": updated})
}

func (h *EventHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var e models.Event
	if err := c.ShouldBindJSON(&e); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	var oldStatus string
	var oldQuote float64
	var oldAttendees int
	var oldCatering, oldAV bool
	_ = h.db.QueryRow(ctx,
		`SELECT status, COALESCE(quote_total,0), attendee_count, catering_required, av_required FROM events WHERE id=$1`, id).
		Scan(&oldStatus, &oldQuote, &oldAttendees, &oldCatering, &oldAV)

	if e.Status != "" && e.Status != oldStatus {
		if !eventsutil.ValidStatusTransition(oldStatus, e.Status) {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid status transition from %s to %s", oldStatus, e.Status)})
			return
		}
		if e.Status == "confirmed" && oldStatus != "confirmed" {
			ok, err := inventory.AllMaterialsApproved(ctx, h.db, id)
			if err != nil || !ok {
				c.JSON(http.StatusConflict, gin.H{"error": "all materials must be approved before confirming event"})
				return
			}
		}
		e.StatusLabel = eventsutil.StatusLabelFor(e.Status)
	}

	_, err := h.db.Exec(ctx,
		`UPDATE events SET
			name=$1, description=$2, status=$3, start_date=$4, end_date=$5,
			client_name=$6, client_email=$7, client_phone=$8, client_company=$9, event_type=$10,
			setup_date=$11, teardown_date=$12, attendee_count=$13, catering_required=$14, av_required=$15,
			special_requirements=$16, internal_notes=$17, quote_total=$18, quote_breakdown=$19,
			status_label=$20, change_log=$21, document_urls=$22,
			space_id=COALESCE($23, space_id),
			updated_at=NOW()
		WHERE id=$24`,
		e.Name, e.Description, e.Status, e.StartDate, e.EndDate,
		e.ClientName, e.ClientEmail, e.ClientPhone, e.ClientCompany, e.EventType,
		e.SetupDate, e.TeardownDate, e.AttendeeCount, e.CateringRequired, e.AVRequired,
		e.SpecialRequirements, e.InternalNotes, e.QuoteTotal, e.QuoteBreakdown,
		e.StatusLabel, e.ChangeLog, e.DocumentURLs,
		e.SpaceID, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	email := userEmailFromContext(c)
	now := time.Now().UTC().Format(time.RFC3339)

	if oldStatus != "" && oldStatus != e.Status {
		_ = eventsutil.AppendChangeLogEntry(ctx, h.db, id, map[string]interface{}{
			"action": "status_changed", "timestamp": now, "user": email,
			"from": oldStatus, "to": e.Status, "status_label": e.StatusLabel,
		})
		audit.LogAudit(h.db, c, 0, "", "", "event_stage_changed", "event", id,
			fmt.Sprintf("status changed from %s to %s", oldStatus, e.Status), "", "")

		// Auto-trigger task generation when transitioning to confirmed
		if e.Status == "confirmed" && oldStatus != "confirmed" {
			_ = inventory.PromoteToReservedOnConfirm(ctx, h.db, id)
			go autoGenerateTasks(ctx, h.db, id, email)
		}
		// Auto-return deployments when event completes or is cancelled
		if (e.Status == "done" || e.Status == "cancelled") && oldStatus != e.Status {
			reason := fmt.Sprintf("Event %s — auto return", e.Status)
			_, _ = inventory.AutoReturnEventDeployments(ctx, h.db, id, reason)
		}
	} else {
		audit.LogAudit(h.db, c, 0, "", "", "event_updated", "event", id, fmt.Sprintf("updated event: %s", e.Name), "", "")
	}

	priceFieldsChanged := e.AttendeeCount != oldAttendees || e.CateringRequired != oldCatering || e.AVRequired != oldAV
	if priceFieldsChanged {
		fresh, err := scanEvent(h.db.QueryRow(ctx, eventSelectCols+` FROM events WHERE id = $1`, id))
		if err == nil {
			slots, _ := eventsutil.LoadEventSlots(ctx, h.db, id)
			_, _ = eventsutil.RecalculateAndPersist(ctx, h.db, fresh, slots, email, "field_change")
		}
	} else if e.QuoteTotal != oldQuote && e.QuoteTotal > 0 {
		_ = eventsutil.AppendChangeLogEntry(ctx, h.db, id, map[string]interface{}{
			"action": "quote_updated", "timestamp": now, "user": email,
			"from_total": oldQuote, "to_total": e.QuoteTotal,
		})
	}

	updated, err := scanEvent(h.db.QueryRow(ctx, eventSelectCols+eventFromClause+` WHERE e.id = $1`, id))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "updated"}})
		return
	}
	updated = h.enrichEvent(c, updated, true)

	if updated.SpaceID != nil && *updated.SpaceID > 0 {
		slots, _ := eventsutil.LoadEventSlots(ctx, h.db, id)
		checkAndBroadcastConflicts(ctx, h.db, *updated.SpaceID, id, slots)

		// Also run broader date-range conflict detection
		if updated.StartDate != nil && updated.EndDate != nil {
			spaceConflicts, _ := db2.DetectSpaceConflicts(h.db, ctx, *updated.SpaceID, *updated.StartDate, *updated.EndDate, id)
			if len(spaceConflicts) > 0 {
				msgData, _ := json.Marshal(map[string]interface{}{
					"space_id":  *updated.SpaceID,
					"conflicts": spaceConflicts,
				})
				ws2.Broadcast(ws2.Message{Type: "conflict_alert", Data: msgData})
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": updated})
}

func (h *EventHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var name string
	_ = h.db.QueryRow(c.Request.Context(), `SELECT name FROM events WHERE id=$1`, id).Scan(&name)

	_, err := h.db.Exec(c.Request.Context(), `DELETE FROM events WHERE id=$1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "event_deleted", "event", id, fmt.Sprintf("deleted event: %s", name), "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "deleted"}})
}

func (h *EventHandler) Conflicts(c *gin.Context) {
	// If space_id and date are provided, return conflicts for that space on that date (legacy)
	spaceIDStr := c.Query("space_id")
	dateStr := c.Query("date")
	if spaceIDStr != "" && dateStr != "" {
		spaceID, _ := strconv.Atoi(spaceIDStr)
		sql := eventSelectCols + eventFromClause + `
		WHERE e.space_id = $1::int
		  AND e.status IN ('draft','pending','review','confirmed','in_progress')
		  AND e.start_date::date <= $2::date AND e.end_date::date >= $2::date
		ORDER BY e.start_date`
		rows, err := h.db.Query(c.Request.Context(), sql, spaceID, dateStr)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var conflicts []models.Event
		for rows.Next() {
			e, err := scanEvent(rows)
			if err != nil {
				continue
			}
			conflicts = append(conflicts, e)
		}
		c.JSON(http.StatusOK, gin.H{"data": conflicts})
		return
	}

	// Otherwise: scan all events that have a space assigned, detect conflicts per event
	ctx := c.Request.Context()
	rows, err := h.db.Query(ctx,
		`SELECT e.id, e.name, e.start_date, e.end_date, e.status_label, COALESCE(e.space_id, 0), COALESCE(s.name, '')
		 FROM events e
		 LEFT JOIN spaces s ON s.id = e.space_id
		 WHERE e.space_id IS NOT NULL
		   AND e.status IN ('draft','pending','review','confirmed','in_progress')
		 ORDER BY e.start_date`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type eventInfo struct {
		ID          int
		Name        string
		StartDate   *time.Time
		EndDate     *time.Time
		StatusLabel string
		SpaceID     int
		SpaceName   string
	}
	var events []eventInfo
	for rows.Next() {
		var ei eventInfo
		if rows.Scan(&ei.ID, &ei.Name, &ei.StartDate, &ei.EndDate, &ei.StatusLabel, &ei.SpaceID, &ei.SpaceName) == nil {
			events = append(events, ei)
		}
	}

	type conflictEntry struct {
		EventID            int    `json:"event_id"`
		EventName          string `json:"event_name"`
		SpaceName          string `json:"space_name"`
		ConflictingEventID int    `json:"conflicting_event_id"`
		ConflictingEvent   string `json:"conflicting_event_name"`
		ConflictingDate    string `json:"conflicting_event_date"`
	}
	var result []conflictEntry

	for i := 0; i < len(events); i++ {
		for j := i + 1; j < len(events); j++ {
			a, b := events[i], events[j]
			if a.SpaceID != b.SpaceID || a.SpaceID == 0 {
				continue
			}
			if a.StartDate == nil || a.EndDate == nil || b.StartDate == nil || b.EndDate == nil {
				continue
			}
			// Check date overlap
			if a.StartDate.Before(*b.EndDate) && a.EndDate.After(*b.StartDate) {
				result = append(result, conflictEntry{
					EventID:            a.ID,
					EventName:          a.Name,
					SpaceName:          a.SpaceName,
					ConflictingEventID: b.ID,
					ConflictingEvent:   b.Name,
					ConflictingDate:    b.StartDate.Format("2006-01-02"),
				})
			}
		}
	}

	if result == nil {
		result = []conflictEntry{}
	}
	c.JSON(http.StatusOK, gin.H{"data": result, "total": len(result)})
}

// AssignSpace assigns or reassigns a space to an event.
// PUT /api/events/:id/assign-space
func (h *EventHandler) AssignSpace(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		SpaceID int `json:"space_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.SpaceID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "space_id required"})
		return
	}

	ctx := c.Request.Context()

	ok, err := inventory.AllMaterialsApproved(ctx, h.db, id)
	if err != nil || !ok {
		c.JSON(http.StatusConflict, gin.H{"error": "all materials must be approved before assigning space"})
		return
	}

	// Verify space exists
	var spaceName string
	err = h.db.QueryRow(ctx, `SELECT name FROM spaces WHERE id = $1`, req.SpaceID).Scan(&spaceName)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "space not found"})
		return
	}

	// Get event dates for conflict detection
	var startDate, endDate time.Time
	var oldSpaceID *int
	err = h.db.QueryRow(ctx,
		`SELECT start_date, end_date, space_id FROM events WHERE id = $1`, id).Scan(&startDate, &endDate, &oldSpaceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}

	// Detect conflicts with other events on this space
	conflicts, err := db2.DetectSpaceConflicts(h.db, ctx, req.SpaceID, startDate, endDate, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if len(conflicts) > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "space has conflicting bookings", "conflicts": conflicts})
		return
	}

	// Update event with space assignment
	_, err = h.db.Exec(ctx,
		`UPDATE events SET space_id = $1, space_name = $2, updated_at = NOW() WHERE id = $3`,
		req.SpaceID, spaceName, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Append to change_log
	email := userEmailFromContext(c)
	now := time.Now().UTC().Format(time.RFC3339)
	_ = eventsutil.AppendChangeLogEntry(ctx, h.db, id, map[string]interface{}{
		"action":    "space_assigned",
		"timestamp": now,
		"user":      email,
		"space_id":  req.SpaceID,
		"space_name": spaceName,
	})

	// Broadcast via WebSocket
	msgData, _ := json.Marshal(map[string]interface{}{
		"event_id":   id,
		"space_id":   req.SpaceID,
		"space_name": spaceName,
	})
	ws2.Broadcast(ws2.Message{Type: "space_assigned", Data: msgData})

	// Audit log
	audit.LogAudit(h.db, c, 0, "", "", "space_assigned", "event", id,
		fmt.Sprintf("space %s (id:%d) assigned to event %d", spaceName, req.SpaceID, id), "", "")

	// Return updated event
	sql := eventSelectCols + eventFromClause + ` WHERE e.id = $1`
	e, err := scanEvent(h.db.QueryRow(ctx, sql, id))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "space assigned"}})
		return
	}
	e = h.enrichEvent(c, e, true)
	c.JSON(http.StatusOK, gin.H{"data": e})
}

// GenerateTasks creates checklist tasks for an event based on its type and requirements.
// POST /api/events/:id/generate-tasks
func (h *EventHandler) GenerateTasks(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	ctx := c.Request.Context()
	createdBy := authEmail(c)

	var count int
	_ = h.db.QueryRow(ctx, `SELECT COUNT(*) FROM tasks WHERE event_id = $1`, id).Scan(&count)
	if count > 0 {
		tasks, err := queryEventTasks(ctx, h.db, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": tasks, "total": len(tasks), "message": "tasks already exist"})
		return
	}

	var eventType string
	var startDate time.Time
	var avRequired, cateringRequired bool
	err := h.db.QueryRow(ctx,
		`SELECT COALESCE(event_type,'conference'), start_date, COALESCE(av_required,false), COALESCE(catering_required,false)
		 FROM events WHERE id = $1`, id).Scan(&eventType, &startDate, &avRequired, &cateringRequired)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}

	templates := db2.GenerateEventTasks(eventType, startDate, avRequired, cateringRequired)
	insertedCount := 0
	for _, tmpl := range templates {
		dueDate := db2.CalculateTaskDueDate(startDate, tmpl.DaysOffset, tmpl.HoursBefore)
		if _, err := InsertGeneratedTask(ctx, h.db, id, tmpl.Title, tmpl.AssignedRole, dueDate, createdBy); err == nil {
			insertedCount++
		}
	}

	msgData, _ := json.Marshal(map[string]interface{}{
		"event_id": id,
		"count":    insertedCount,
	})
	ws2.Broadcast(ws2.Message{Type: "tasks_generated", Data: msgData})

	tasks, err := queryEventTasks(ctx, h.db, id)
	if err != nil {
		c.JSON(http.StatusCreated, gin.H{"data": gin.H{"message": "tasks generated", "count": insertedCount}})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": tasks, "total": len(tasks)})
}

func (h *EventHandler) UpdateNotes(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		InternalNotes string `json:"internal_notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	entry := map[string]interface{}{
		"action":    "notes_updated",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"user":      userEmailFromContext(c),
		"note":      req.InternalNotes,
	}
	entryJSON, err := json.Marshal(entry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to marshal change_log entry"})
		return
	}

	_, err = h.db.Exec(c.Request.Context(),
		`UPDATE events
		 SET internal_notes = $1,
		     change_log = COALESCE(change_log, '[]'::jsonb) || $2::jsonb,
		     updated_at = NOW()
		 WHERE id = $3`,
		req.InternalNotes, string(entryJSON), id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "event_notes_updated", "event", id, "notes updated", "", "")

	sql := eventSelectCols + eventFromClause + ` WHERE e.id = $1`
	e, err := scanEvent(h.db.QueryRow(c.Request.Context(), sql, id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}
	e = h.enrichEvent(c, e, true)
	c.JSON(http.StatusOK, gin.H{"data": e})
}

// UploadDocument stores a file and appends metadata to document_urls.
func (h *EventHandler) UploadDocument(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event id"})
		return
	}
	ctx := c.Request.Context()

	var exists int
	if err := h.db.QueryRow(ctx, `SELECT id FROM events WHERE id = $1`, id).Scan(&exists); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file required"})
		return
	}

	allowedExt := []string{".pdf", ".png", ".jpg", ".jpeg", ".webp", ".gif", ".doc", ".docx", ".xls", ".xlsx", ".txt"}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	ok := false
	for _, e := range allowedExt {
		if e == ext {
			ok = true
			break
		}
	}
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported file type"})
		return
	}

	if err := os.MkdirAll(eventUploadDir, 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to prepare upload directory"})
		return
	}

	filename := fmt.Sprintf("event-%d-%d%s", id, time.Now().UnixNano(), ext)
	if err := c.SaveUploadedFile(file, filepath.Join(eventUploadDir, filename)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	url := "/api/uploads/events/" + filename
	email := userEmailFromContext(c)
	now := time.Now().UTC().Format(time.RFC3339)
	element := fmt.Sprintf(
		`{"name":%q,"url":%q,"uploaded_at":%q,"uploaded_by":%q}`,
		file.Filename, url, now, email,
	)

	var updated []byte
	err = h.db.QueryRow(ctx,
		`UPDATE events SET document_urls = COALESCE(document_urls, '[]'::jsonb) || $1::jsonb, updated_at = NOW()
		 WHERE id = $2 RETURNING document_urls`,
		element, id).Scan(&updated)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "event_document_uploaded", "event", id,
		fmt.Sprintf("uploaded document: %s", file.Filename), "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"url": url, "document_urls": string(updated)}})
}

// UpdateLayout saves event-specific floor plan customizations.
func (h *EventHandler) UpdateLayout(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event id"})
		return
	}

	var req struct {
		CustomLayoutJSON  json.RawMessage `json:"custom_layout_json"`
		CustomLayoutNotes string          `json:"custom_layout_notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	validated, err := layoututil.NormalizeAndValidate(ctx, h.db, req.CustomLayoutJSON)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err = h.db.Exec(ctx,
		`UPDATE events SET custom_layout_json = $1, custom_layout_notes = $2, updated_at = NOW() WHERE id = $3`,
		validated, req.CustomLayoutNotes, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	email := userEmailFromContext(c)
	_ = eventsutil.AppendChangeLogEntry(ctx, h.db, id, map[string]interface{}{
		"action": "layout_updated", "timestamp": time.Now().UTC().Format(time.RFC3339), "user": email,
	})
	audit.LogAudit(h.db, c, 0, "", "", "event_layout_updated", "event", id, "custom layout updated", "", "")

	sql := eventSelectCols + eventFromClause + ` WHERE e.id = $1`
	e, err := scanEvent(h.db.QueryRow(ctx, sql, id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}
	e = h.enrichEvent(c, e, true)
	c.JSON(http.StatusOK, gin.H{"data": e})
}

// UpdateSlots replaces booked time slots for an event.
func (h *EventHandler) UpdateSlots(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event id"})
		return
	}

	var req struct {
		Slots   []models.EventSlot `json:"slots"`
		SpaceID *int               `json:"space_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	spaceID := 0
	if req.SpaceID != nil {
		spaceID = *req.SpaceID
	} else {
		_ = h.db.QueryRow(ctx, `SELECT COALESCE(space_id, 0) FROM events WHERE id = $1`, id).Scan(&spaceID)
	}

	if spaceID > 0 && len(req.Slots) > 0 {
		ok, conflicts := validateBookingSlots(ctx, h.db, spaceID, id, req.Slots)
		if !ok {
			c.JSON(http.StatusConflict, gin.H{"error": "scheduling conflict", "conflicts": conflicts})
			return
		}
	}

	if _, err := h.db.Exec(ctx, `DELETE FROM event_slots WHERE event_id = $1`, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var startDate, endDate interface{}
	if len(req.Slots) > 0 {
		minD, maxD := eventsutil.InsertEventSlots(ctx, h.db, id, spaceID, req.Slots)
		if minD != nil {
			startDate = *minD
		}
		if maxD != nil {
			endDate = *maxD
		}
	}

	_, err = h.db.Exec(ctx,
		`UPDATE events SET start_date = COALESCE($2, start_date), end_date = COALESCE($3, end_date), updated_at = NOW() WHERE id = $1`,
		id, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	email := userEmailFromContext(c)
	_ = eventsutil.AppendChangeLogEntry(ctx, h.db, id, map[string]interface{}{
		"action": "schedule_updated", "timestamp": time.Now().UTC().Format(time.RFC3339), "user": email,
		"slot_count": len(req.Slots),
	})

	sql := eventSelectCols + eventFromClause + ` WHERE e.id = $1`
	e, err := scanEvent(h.db.QueryRow(ctx, sql, id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}
	slots, _ := eventsutil.LoadEventSlots(ctx, h.db, id)
	if len(slots) > 0 {
		_, _ = eventsutil.RecalculateAndPersist(ctx, h.db, e, slots, email, "schedule_changed")
	}

	checkAndBroadcastConflicts(ctx, h.db, spaceID, id, req.Slots)

	e = h.enrichEvent(c, e, true)
	c.JSON(http.StatusOK, gin.H{"data": e})
}

// autoGenerateTasks runs in a goroutine to generate tasks when an event is confirmed.
func autoGenerateTasks(ctx context.Context, db *pgxpool.Pool, eventID int, createdBy string) {
	if createdBy == "" {
		createdBy = "system"
	}

	var count int
	_ = db.QueryRow(ctx, `SELECT COUNT(*) FROM tasks WHERE event_id = $1`, eventID).Scan(&count)
	if count > 0 {
		return
	}

	var eventType string
	var startDate time.Time
	var avRequired, cateringRequired bool
	err := db.QueryRow(ctx,
		`SELECT COALESCE(event_type,'conference'), start_date, COALESCE(av_required,false), COALESCE(catering_required,false)
		 FROM events WHERE id = $1`, eventID).Scan(&eventType, &startDate, &avRequired, &cateringRequired)
	if err != nil {
		return
	}

	templates := db2.GenerateEventTasks(eventType, startDate, avRequired, cateringRequired)
	insertedCount := 0
	for _, tmpl := range templates {
		dueDate := db2.CalculateTaskDueDate(startDate, tmpl.DaysOffset, tmpl.HoursBefore)
		if _, err := InsertGeneratedTask(ctx, db, eventID, tmpl.Title, tmpl.AssignedRole, dueDate, createdBy); err == nil {
			insertedCount++
		}
	}

	if insertedCount > 0 {
		msgData, _ := json.Marshal(map[string]interface{}{
			"event_id": eventID,
			"count":    insertedCount,
			"message":  fmt.Sprintf("%d setup/teardown tasks generated", insertedCount),
		})
		ws2.Broadcast(ws2.Message{Type: "tasks_generated", Data: msgData})
		for _, tmpl := range templates {
			assignData, _ := json.Marshal(map[string]interface{}{
				"event_id":    eventID,
				"title":       tmpl.Title,
				"assigned_to": tmpl.AssignedRole,
				"message":     fmt.Sprintf("New task assigned: %s", tmpl.Title),
			})
			ws2.Broadcast(ws2.Message{Type: "task_assigned", Data: assignData})
		}
	}
}
