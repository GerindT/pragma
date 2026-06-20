package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/audit"
	"github.com/pyramid-backstage/backend/internal/eventsutil"
	"github.com/pyramid-backstage/backend/internal/inventory"
	ws2 "github.com/pyramid-backstage/backend/internal/ws"
)

func RegisterEventAssetRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &EventHandler{db: db}
	assets := r.Group("/events")
	{
		assets.GET("/:id/assets/summary", h.MaterialsSummary)
		assets.POST("/:id/assets/propose", h.ProposeMaterials)
		assets.POST("/:id/assets/approve", h.ApproveMaterials)
		assets.POST("/:id/assets/reject", h.RejectMaterials)
		assets.GET("/:id/assets", h.ListEventAssets)
		assets.POST("/:id/assets", h.ReserveEventAssets)
		assets.PUT("/:id/assets/:asset_id", h.UpdateEventAsset)
		assets.DELETE("/:id/assets/:asset_id", h.DeleteEventAsset)
		assets.GET("/:id/deployments", h.ListDeployments)
		assets.POST("/:id/deployments", h.CreateDeployment)
		assets.POST("/:id/deployments/return", h.ReturnDeployments)
	}
}

// CheckSpace validates whether a space is free for an event's slots.
func (h *EventHandler) CheckSpace(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event id"})
		return
	}
	var req struct {
		SpaceID int `json:"space_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.SpaceID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "space_id required"})
		return
	}
	ctx := c.Request.Context()
	slots, _ := eventsutil.LoadEventSlots(ctx, h.db, id)
	ok, conflicts := validateBookingSlots(ctx, h.db, req.SpaceID, id, slots)
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"free": ok, "conflicts": conflicts}})
}

type eventAssetRow struct {
	ID               int        `json:"id"`
	EventID          int        `json:"event_id"`
	AssetID          int        `json:"asset_id"`
	AssetName        string     `json:"asset_name"`
	Category         string     `json:"category"`
	QuantityReserved int        `json:"quantity_reserved"`
	Status           string     `json:"status"`
	Notes            string     `json:"notes"`
	ReservedAt       *time.Time `json:"reserved_at"`
}

// ListEventAssets returns assets reserved for an event.
// GET /api/events/:id/assets
func (h *EventHandler) ListEventAssets(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	rows, err := h.db.Query(c.Request.Context(), `
		SELECT ea.id, ea.event_id, ea.asset_id, a.name, COALESCE(a.category,''),
		       COALESCE(ea.quantity_reserved, ea.quantity, 1) AS quantity_reserved,
		       COALESCE(ea.status, 'reserved'), COALESCE(ea.notes, ''), ea.reserved_at
		FROM event_assets ea
		JOIN assets a ON a.id = ea.asset_id
		WHERE ea.event_id = $1
		ORDER BY a.name`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var items []eventAssetRow
	for rows.Next() {
		var r eventAssetRow
		if rows.Scan(&r.ID, &r.EventID, &r.AssetID, &r.AssetName, &r.Category,
			&r.QuantityReserved, &r.Status, &r.Notes, &r.ReservedAt) == nil {
			items = append(items, r)
		}
	}
	if items == nil {
		items = []eventAssetRow{}
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *EventHandler) broadcastInventory(assetID int) {
	ctx := context.Background()
	newAvail, _ := inventory.RecalculateAvailable(ctx, h.db, assetID)
	msgData, _ := json.Marshal(map[string]interface{}{
		"asset_id":            assetID,
		"new_available_count": newAvail,
	})
	ws2.Broadcast(ws2.Message{Type: "inventory_update", Data: msgData})
}

// ReserveEventAssets reserves assets for an event (bulk reserve or replace).
// POST /api/events/:id/assets
func (h *EventHandler) ReserveEventAssets(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		AssetID  int    `json:"asset_id"`
		Quantity int    `json:"quantity"`
		Notes    string `json:"notes"`
		Assets   []struct {
			AssetID  int `json:"asset_id"`
			Quantity int `json:"quantity"`
		} `json:"assets"`
		Replace bool `json:"replace"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	var items []struct {
		AssetID  int
		Quantity int
		Notes    string
	}
	if req.AssetID > 0 && req.Quantity > 0 {
		items = append(items, struct {
			AssetID  int
			Quantity int
			Notes    string
		}{req.AssetID, req.Quantity, req.Notes})
	} else if len(req.Assets) > 0 {
		for _, a := range req.Assets {
			if a.AssetID > 0 && a.Quantity > 0 {
				items = append(items, struct {
					AssetID  int
					Quantity int
					Notes    string
				}{a.AssetID, a.Quantity, ""})
			}
		}
	}

	if len(items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "asset_id and quantity required"})
		return
	}

	tx, err := h.db.Begin(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback(ctx)

	email := userEmailFromContext(c)
	var eventName, spaceName string
	_ = tx.QueryRow(ctx, `SELECT COALESCE(e.name,''), COALESCE(s.name,'Storage') FROM events e LEFT JOIN spaces s ON s.id = e.space_id WHERE e.id = $1`, id).
		Scan(&eventName, &spaceName)

	affected := map[int]struct{}{}

	if req.Replace {
		oldRows, _ := tx.Query(ctx, `SELECT asset_id FROM event_assets WHERE event_id = $1`, id)
		for oldRows.Next() {
			var assetID int
			if oldRows.Scan(&assetID) == nil {
				affected[assetID] = struct{}{}
			}
		}
		oldRows.Close()
		_, _ = tx.Exec(ctx, `DELETE FROM event_assets WHERE event_id = $1`, id)
	}

	for _, a := range items {
		var qty int
		if err := tx.QueryRow(ctx, `SELECT quantity FROM assets WHERE id = $1 FOR UPDATE`, a.AssetID).Scan(&qty); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("asset %d not found", a.AssetID)})
			return
		}

		var reserved int
		_ = tx.QueryRow(ctx, `
			SELECT COALESCE(SUM(COALESCE(ea.quantity_reserved, ea.quantity, 0)), 0)::int
			FROM event_assets ea
			JOIN events e ON e.id = ea.event_id
			WHERE ea.asset_id = $1 AND e.id != $2
			  AND ea.status IN ('approved','reserved')
			  AND e.status IN ('draft','pending','review','confirmed','in_progress')`, a.AssetID, id).Scan(&reserved)

		free := qty - reserved
		if free < a.Quantity {
			c.JSON(http.StatusConflict, gin.H{
				"error":     fmt.Sprintf("insufficient availability for asset %d", a.AssetID),
				"available": free,
				"requested": a.Quantity,
			})
			return
		}

		_, err = tx.Exec(ctx,
			`INSERT INTO event_assets (event_id, asset_id, quantity, quantity_reserved, reserved_by, status, notes)
			 VALUES ($1,$2,$3,$3,$4,'reserved',$5)
			 ON CONFLICT (event_id, asset_id) DO UPDATE SET
			   quantity = $3, quantity_reserved = $3, reserved_by = $4, notes = $5, reserved_at = NOW()`,
			id, a.AssetID, a.Quantity, email, a.Notes)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		affected[a.AssetID] = struct{}{}
		eid := id
		_ = inventory.RecordMovement(ctx, h.db, a.AssetID, "Storage", spaceName, email,
			fmt.Sprintf("Reserved for %s", eventName), &eid)

		_ = eventsutil.AppendChangeLogEntry(ctx, h.db, id, map[string]interface{}{
			"action": "asset_reserved", "timestamp": time.Now().UTC().Format(time.RFC3339),
			"user": email, "asset_id": a.AssetID, "quantity": a.Quantity,
		})
	}

	if err := tx.Commit(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	for assetID := range affected {
		h.broadcastInventory(assetID)
	}

	audit.LogAudit(h.db, c, 0, "", "", "asset_reserved", "event", id, "assets reserved", "", "")
	h.ListEventAssets(c)
}

// UpdateEventAsset updates a single event asset reservation (quantity and/or status).
// PUT /api/events/:id/assets/:asset_id
func (h *EventHandler) UpdateEventAsset(c *gin.Context) {
	eventID, _ := strconv.Atoi(c.Param("id"))
	assetID, _ := strconv.Atoi(c.Param("asset_id"))
	if eventID == 0 || assetID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event_id or asset_id"})
		return
	}

	var req struct {
		Quantity *int    `json:"quantity"`
		Status   *string `json:"status"`
		Notes    *string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	var oldQty, eaID int
	var oldStatus string
	err := h.db.QueryRow(ctx,
		`SELECT id, COALESCE(quantity_reserved, quantity, 1), COALESCE(status, 'reserved')
		 FROM event_assets WHERE event_id = $1 AND asset_id = $2`, eventID, assetID).Scan(&eaID, &oldQty, &oldStatus)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event asset reservation not found"})
		return
	}

	if req.Quantity != nil && *req.Quantity != oldQty {
		_, free, err := inventory.FreeQuantity(ctx, h.db, assetID, eventID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		extra := *req.Quantity - oldQty
		if extra > free {
			c.JSON(http.StatusConflict, gin.H{"error": "insufficient availability", "available": free})
			return
		}
	}

	if req.Status != nil {
		_, err = h.db.Exec(ctx, `UPDATE event_assets SET status = $1 WHERE id = $2`, *req.Status, eaID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		audit.LogAudit(h.db, c, 0, "", "", "event_asset_status_changed", "event_asset", eaID,
			fmt.Sprintf("status changed from %s to %s", oldStatus, *req.Status), "", "")
		msgData, _ := json.Marshal(map[string]interface{}{"event_asset_id": eaID, "status": *req.Status})
		ws2.Broadcast(ws2.Message{Type: "event_asset_updated", Data: msgData})
	}

	if req.Quantity != nil {
		_, err = h.db.Exec(ctx,
			`UPDATE event_assets SET quantity = $1, quantity_reserved = $1 WHERE id = $2`, *req.Quantity, eaID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	if req.Notes != nil {
		_, _ = h.db.Exec(ctx, `UPDATE event_assets SET notes = $1 WHERE id = $2`, *req.Notes, eaID)
	}

	h.broadcastInventory(assetID)
	h.ListEventAssets(c)
}

// DeleteEventAsset removes an asset reservation.
// DELETE /api/events/:id/assets/:asset_id
func (h *EventHandler) DeleteEventAsset(c *gin.Context) {
	eventID, _ := strconv.Atoi(c.Param("id"))
	assetID, _ := strconv.Atoi(c.Param("asset_id"))
	if eventID == 0 || assetID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event_id or asset_id"})
		return
	}

	ctx := c.Request.Context()

	var eaID, qty int
	err := h.db.QueryRow(ctx,
		`SELECT id, COALESCE(quantity_reserved, quantity, 1)
		 FROM event_assets WHERE event_id = $1 AND asset_id = $2`, eventID, assetID).Scan(&eaID, &qty)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event asset reservation not found"})
		return
	}

	_, err = h.db.Exec(ctx, `DELETE FROM event_assets WHERE id = $1`, eaID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	email := userEmailFromContext(c)
	eid := eventID
	_ = inventory.RecordMovement(ctx, h.db, assetID, "Event floor", "Storage", email, "Reservation released", &eid)
	h.broadcastInventory(assetID)

	audit.LogAudit(h.db, c, 0, "", "", "asset_released", "event", eventID,
		fmt.Sprintf("asset %d released from event %d (qty: %d)", assetID, eventID, qty), "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "asset released"}})
}

func (h *EventHandler) MaterialsSummary(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	s, err := inventory.MaterialsSummaryForEvent(c.Request.Context(), h.db, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": s})
}

func (h *EventHandler) ProposeMaterials(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	ctx := c.Request.Context()
	var attendees int
	var catering, av bool
	if err := h.db.QueryRow(ctx,
		`SELECT COALESCE(attendee_count,0), COALESCE(catering_required,false), COALESCE(av_required,false) FROM events WHERE id=$1`, id).
		Scan(&attendees, &catering, &av); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}
	email := userEmailFromContext(c)
	if err := inventory.ProposeEventMaterials(ctx, h.db, id, attendees, catering, av, email); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	_ = eventsutil.AppendChangeLogEntry(ctx, h.db, id, map[string]interface{}{
		"action": "materials_proposed", "timestamp": time.Now().UTC().Format(time.RFC3339), "user": email,
	})
	msgData, _ := json.Marshal(map[string]interface{}{"event_id": id, "message": "materials proposed"})
	ws2.Broadcast(ws2.Message{Type: "materials_pending", Data: msgData})
	s, _ := inventory.MaterialsSummaryForEvent(ctx, h.db, id)
	c.JSON(http.StatusOK, gin.H{"data": s})
}

func (h *EventHandler) ApproveMaterials(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		AssetIDs []int `json:"asset_ids"`
	}
	_ = c.ShouldBindJSON(&req)
	ctx := c.Request.Context()
	var eventName string
	if err := h.db.QueryRow(ctx, `SELECT COALESCE(name,'') FROM events WHERE id=$1`, id).Scan(&eventName); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}
	email := userEmailFromContext(c)
	if err := inventory.ApproveMaterials(ctx, h.db, id, req.AssetIDs, email, eventName); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = eventsutil.AppendChangeLogEntry(ctx, h.db, id, map[string]interface{}{
		"action": "material_approved", "timestamp": time.Now().UTC().Format(time.RFC3339), "user": email,
	})
	all, _ := inventory.AllMaterialsApproved(ctx, h.db, id)
	if all {
		msgData, _ := json.Marshal(map[string]interface{}{"event_id": id, "message": "all materials approved"})
		ws2.Broadcast(ws2.Message{Type: "materials_approved", Data: msgData})
	}
	s, _ := inventory.MaterialsSummaryForEvent(ctx, h.db, id)
	c.JSON(http.StatusOK, gin.H{"data": s})
}

func (h *EventHandler) RejectMaterials(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		AssetIDs []int  `json:"asset_ids"`
		Reason   string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx := c.Request.Context()
	email := userEmailFromContext(c)
	if err := inventory.RejectMaterials(ctx, h.db, id, req.AssetIDs, req.Reason); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	_ = eventsutil.AppendChangeLogEntry(ctx, h.db, id, map[string]interface{}{
		"action": "material_rejected", "timestamp": time.Now().UTC().Format(time.RFC3339),
		"user": email, "reason": req.Reason,
	})
	s, _ := inventory.MaterialsSummaryForEvent(ctx, h.db, id)
	c.JSON(http.StatusOK, gin.H{"data": s})
}

func materialsGateError(c *gin.Context) {
	c.JSON(http.StatusConflict, gin.H{"error": "all materials must be approved before this action"})
}

func (h *EventHandler) requireMaterialsApproved(c *gin.Context, eventID int) bool {
	ok, err := inventory.AllMaterialsApproved(c.Request.Context(), h.db, eventID)
	if err != nil || !ok {
		materialsGateError(c)
		return false
	}
	return true
}
