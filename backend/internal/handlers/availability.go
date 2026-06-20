package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/availability"
	"github.com/pyramid-backstage/backend/internal/eventsutil"
)

func RegisterAvailabilityRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &AvailabilityHandler{db: db}
	r.GET("/availability/occupancy", h.Occupancy)
	r.GET("/availability/calendar", h.Calendar)
	r.GET("/availability/conflicts", h.Conflicts)
}

type AvailabilityHandler struct{ db *pgxpool.Pool }

func parseDateRange(c *gin.Context) (time.Time, time.Time, bool) {
	fromStr := c.Query("from")
	toStr := c.Query("to")
	if fromStr == "" {
		fromStr = time.Now().Format("2006-01-02")
	}
	if toStr == "" {
		toStr = time.Now().AddDate(0, 0, 6).Format("2006-01-02")
	}
	from, err1 := time.Parse("2006-01-02", fromStr)
	to, err2 := time.Parse("2006-01-02", toStr)
	if err1 != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid from/to date, use YYYY-MM-DD"})
		return time.Time{}, time.Time{}, false
	}
	return from, to, true
}

func (h *AvailabilityHandler) Occupancy(c *gin.Context) {
	from, to, ok := parseDateRange(c)
	if !ok {
		return
	}
	grid, err := availability.OccupancyGrid(c.Request.Context(), h.db, from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": grid})
}

func (h *AvailabilityHandler) Calendar(c *gin.Context) {
	from, to, ok := parseDateRange(c)
	if !ok {
		return
	}
	payload, err := availability.CalendarData(c.Request.Context(), h.db, from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": payload})
}

func (h *AvailabilityHandler) Conflicts(c *gin.Context) {
	from, to, ok := parseDateRange(c)
	if !ok {
		return
	}
	conflicts, err := availability.SpaceConflicts(c.Request.Context(), h.db, from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": conflicts, "total": len(conflicts)})
}

// CheckSpaceFreeHandler is used by POST /api/events/:id/check-space
func CheckSpaceFreeHandler(c *gin.Context, db *pgxpool.Pool, eventID int, spaceID int) {
	ctx := c.Request.Context()
	slots, _ := eventsutil.LoadEventSlots(ctx, db, eventID)
	ok, conflicts := availability.CheckSpaceFree(ctx, db, spaceID, eventID, slots)
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"free": ok, "conflicts": conflicts}})
}
