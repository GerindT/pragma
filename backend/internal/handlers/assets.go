package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/audit"
	"github.com/pyramid-backstage/backend/internal/inventory"
	"github.com/pyramid-backstage/backend/internal/models"
)

func RegisterAssetRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &AssetHandler{db: db}
	assets := r.Group("/assets")
	{
		assets.GET("", h.List)
		assets.GET("/availability", h.AvailabilityByDate)
		assets.GET("/:id", h.Get)
		assets.GET("/:id/reservations", h.Reservations)
		assets.GET("/:id/movements", h.Movements)
		assets.POST("", h.Create)
		assets.POST("/:id/movements", h.CreateMovement)
		assets.PUT("/:id", h.Update)
		assets.DELETE("/:id", h.Delete)
	}
}

type AssetHandler struct{ db *pgxpool.Pool }

func (h *AssetHandler) List(c *gin.Context) {
	rows, err := h.db.Query(c.Request.Context(),
		`SELECT id, name, category, quantity, available, status, space_id, created_at, updated_at
		 FROM assets ORDER BY created_at DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var assets []models.Asset
	for rows.Next() {
		var a models.Asset
		if err := rows.Scan(&a.ID, &a.Name, &a.Category, &a.Quantity, &a.Available, &a.Status,
			&a.SpaceID, &a.CreatedAt, &a.UpdatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		assets = append(assets, a)
	}
	c.JSON(http.StatusOK, gin.H{"data": assets, "total": len(assets)})
}

func (h *AssetHandler) AvailabilityByDate(c *gin.Context) {
	date := c.Query("date")
	if date == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date required (YYYY-MM-DD)"})
		return
	}
	rows, err := h.db.Query(c.Request.Context(), `
		SELECT a.id, a.name, a.quantity,
		       COALESCE(SUM(COALESCE(ea.quantity_reserved, ea.quantity, 0)), 0)::int AS reserved_on_date
		FROM assets a
		LEFT JOIN event_assets ea ON ea.asset_id = a.id
		LEFT JOIN events e ON e.id = ea.event_id
		  AND e.status IN ('confirmed','in_progress','pending','draft','review')
		  AND e.start_date::date <= $1::date
		  AND COALESCE(e.end_date, e.start_date)::date >= $1::date
		GROUP BY a.id, a.name, a.quantity
		ORDER BY a.name`, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type row struct {
		ID             int    `json:"id"`
		Name           string `json:"name"`
		Available      int    `json:"available"`
		Quantity       int    `json:"quantity"`
		ReservedOnDate int    `json:"reserved_on_date"`
	}
	var items []row
	for rows.Next() {
		var r row
		if rows.Scan(&r.ID, &r.Name, &r.Quantity, &r.ReservedOnDate) == nil {
			r.Available = r.Quantity - r.ReservedOnDate
			if r.Available < 0 {
				r.Available = 0
			}
			items = append(items, r)
		}
	}
	if items == nil {
		items = []row{}
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *AssetHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var a models.Asset
	err := h.db.QueryRow(c.Request.Context(),
		`SELECT id, name, category, quantity, available, status, space_id, created_at, updated_at
		 FROM assets WHERE id = $1`, id).
		Scan(&a.ID, &a.Name, &a.Category, &a.Quantity, &a.Available, &a.Status,
			&a.SpaceID, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": a})
}

func (h *AssetHandler) Reservations(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	rows, err := h.db.Query(c.Request.Context(), `
		SELECT ea.id, ea.event_id, e.name, ea.quantity, ea.reserved_at, e.start_date
		FROM event_assets ea
		JOIN events e ON e.id = ea.event_id
		WHERE ea.asset_id = $1
		ORDER BY ea.reserved_at DESC`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type res struct {
		ID         int    `json:"id"`
		EventID    int    `json:"event_id"`
		EventName  string `json:"event_name"`
		Quantity   int    `json:"quantity"`
		ReservedAt string `json:"reserved_at"`
		StartDate  string `json:"start_date"`
	}
	var items []res
	for rows.Next() {
		var r res
		var startDate *time.Time
		var reservedAt time.Time
		if rows.Scan(&r.ID, &r.EventID, &r.EventName, &r.Quantity, &reservedAt, &startDate) == nil {
			r.ReservedAt = reservedAt.Format(time.RFC3339)
			if startDate != nil {
				r.StartDate = startDate.Format("2006-01-02")
			}
			items = append(items, r)
		}
	}
	if items == nil {
		items = []res{}
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *AssetHandler) Movements(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	rows, err := h.db.Query(c.Request.Context(), `
		SELECT id, from_location, to_location, moved_by, reason, event_id, moved_at
		FROM asset_movements WHERE asset_id = $1 ORDER BY moved_at DESC LIMIT 50`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var items []map[string]interface{}
	for rows.Next() {
		var mid, eventID *int
		var fromLoc, toLoc, movedBy, reason *string
		var movedAt interface{}
		if rows.Scan(&mid, &fromLoc, &toLoc, &movedBy, &reason, &eventID, &movedAt) == nil {
			items = append(items, map[string]interface{}{
				"id": mid, "from_location": fromLoc, "to_location": toLoc,
				"moved_by": movedBy, "reason": reason, "event_id": eventID, "moved_at": movedAt,
			})
		}
	}
	if items == nil {
		items = []map[string]interface{}{}
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *AssetHandler) CreateMovement(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		FromLocation string `json:"from_location"`
		ToLocation   string `json:"to_location"`
		Reason       string `json:"reason"`
		EventID      *int   `json:"event_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.ToLocation == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "to_location required"})
		return
	}
	ctx := c.Request.Context()
	var exists int
	if err := h.db.QueryRow(ctx, `SELECT id FROM assets WHERE id = $1`, id).Scan(&exists); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
		return
	}
	movedBy := userEmailFromContext(c)
	if err := inventory.RecordMovement(ctx, h.db, id, req.FromLocation, req.ToLocation, movedBy, req.Reason, req.EventID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	audit.LogAudit(h.db, c, 0, "", "", "asset_moved", "asset", id, req.Reason, "", "")
	c.JSON(http.StatusCreated, gin.H{"data": gin.H{"message": "movement recorded"}})
}

func (h *AssetHandler) Create(c *gin.Context) {
	var a models.Asset
	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.db.QueryRow(c.Request.Context(),
		`INSERT INTO assets (name, category, quantity, available, status, space_id)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, created_at, updated_at`,
		a.Name, a.Category, a.Quantity, a.Available, a.Status, a.SpaceID).
		Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "asset_created", "asset", a.ID, fmt.Sprintf("created asset: %s", a.Name), "", "")

	c.JSON(http.StatusCreated, gin.H{"data": a})
}

func (h *AssetHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var a models.Asset
	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, err := h.db.Exec(c.Request.Context(),
		`UPDATE assets SET name=$1, category=$2, quantity=$3, available=$4, status=$5, space_id=$6, updated_at=NOW()
		 WHERE id=$7`,
		a.Name, a.Category, a.Quantity, a.Available, a.Status, a.SpaceID, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "asset_updated", "asset", id, fmt.Sprintf("updated asset: %s", a.Name), "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "updated"}})
}

func (h *AssetHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	_, err := h.db.Exec(c.Request.Context(), `DELETE FROM assets WHERE id=$1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "deleted"}})
}
