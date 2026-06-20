package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/inventory"
)

func RegisterInventoryCalendarRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &InventoryCalendarHandler{db: db}
	inv := r.Group("/inventory")
	{
		inv.GET("/logistics", h.Logistics)
		inv.GET("/logistics/cell", h.LogisticsCell)
		inv.GET("/calendar", h.Logistics) // legacy alias
		inv.GET("/calendar/cell", h.LogisticsCell)
	}
}

type InventoryCalendarHandler struct{ db *pgxpool.Pool }

func (h *InventoryCalendarHandler) parseRange(c *gin.Context) (time.Time, time.Time, int, bool, error) {
	fromStr := c.Query("from")
	toStr := c.Query("to")
	if fromStr == "" || toStr == "" {
		return time.Time{}, time.Time{}, 0, false, errBadRange
	}
	from, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		return time.Time{}, time.Time{}, 0, false, errBadFrom
	}
	to, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		return time.Time{}, time.Time{}, 0, false, errBadTo
	}
	assetID, _ := strconv.Atoi(c.Query("asset_id"))
	includePending := c.Query("include_pending") == "true" || c.Query("include_pending") == "1"
	return from, to, assetID, includePending, nil
}

var (
	errBadRange = &rangeErr{"from and to required (YYYY-MM-DD)"}
	errBadFrom  = &rangeErr{"invalid from date"}
	errBadTo    = &rangeErr{"invalid to date"}
)

type rangeErr struct{ msg string }

func (e *rangeErr) Error() string { return e.msg }

func (h *InventoryCalendarHandler) Logistics(c *gin.Context) {
	from, to, assetID, includePending, err := h.parseRange(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	payload, err := inventory.LogisticsGrid(c.Request.Context(), h.db, from, to, assetID, includePending)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": payload})
}

func (h *InventoryCalendarHandler) LogisticsCell(c *gin.Context) {
	spaceID, _ := strconv.Atoi(c.Query("space_id"))
	date := c.Query("date")
	label := c.Query("label")
	assetID, _ := strconv.Atoi(c.Query("asset_id"))
	if date == "" || assetID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date and asset_id required"})
		return
	}
	refs, err := inventory.CellDeployments(c.Request.Context(), h.db, spaceID, date, label, assetID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if refs == nil {
		refs = []inventory.LogisticsEventRef{}
	}
	c.JSON(http.StatusOK, gin.H{"data": refs})
}
