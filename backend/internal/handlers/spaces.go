package handlers

import (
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
	"github.com/pyramid-backstage/backend/internal/models"
)

const spaceUploadDir = "./uploads/spaces"

func RegisterSpaceRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &SpaceHandler{db: db}
	spaces := r.Group("/spaces")
	{
		spaces.GET("", h.List)
		spaces.GET("/:id", h.Get)
		spaces.POST("", h.Create)
		spaces.PUT("/:id", h.Update)
		spaces.PUT("/:id/layout", h.SaveLayout)
		spaces.PUT("/:id/region", h.SaveRegion)
		spaces.PUT("/:id/slots", h.SaveSlots)
		spaces.POST("/:id/images", h.UploadImage)
		spaces.POST("/:id/documents", h.UploadDocument)
		spaces.DELETE("/:id", h.Delete)
	}
}

type SpaceHandler struct{ db *pgxpool.Pool }

const spaceSelectCols = `id, name, capacity, COALESCE(location,''), status, floor, floor_id,
	COALESCE(region_json,''), COALESCE(amenities,'[]'), COALESCE(shape,'rect'),
	COALESCE(images,'[]'), COALESCE(documents,'[]'),
	TO_CHAR(available_from,'YYYY-MM-DD'), TO_CHAR(available_to,'YYYY-MM-DD'),
	COALESCE(layout_json,'{}'), created_at, updated_at`

func scanSpace(row interface{ Scan(...any) error }, s *models.Space) error {
	return row.Scan(&s.ID, &s.Name, &s.Capacity, &s.Location, &s.Status, &s.Floor, &s.FloorID,
		&s.RegionJSON, &s.Amenities, &s.Shape, &s.Images, &s.Documents,
		&s.AvailableFrom, &s.AvailableTo, &s.LayoutJSON, &s.CreatedAt, &s.UpdatedAt)
}

// loadSlots returns the manager-defined timetables for a space.
func (h *SpaceHandler) loadSlots(c *gin.Context, spaceID int) []models.SpaceSlot {
	slots := []models.SpaceSlot{}
	rows, err := h.db.Query(c.Request.Context(),
		`SELECT id, space_id, label, TO_CHAR(start_time,'HH24:MI'), TO_CHAR(end_time,'HH24:MI'), display_order
		 FROM space_slots WHERE space_id=$1 ORDER BY display_order, start_time`, spaceID)
	if err != nil {
		return slots
	}
	defer rows.Close()
	for rows.Next() {
		var sl models.SpaceSlot
		if err := rows.Scan(&sl.ID, &sl.SpaceID, &sl.Label, &sl.StartTime, &sl.EndTime, &sl.DisplayOrder); err == nil {
			slots = append(slots, sl)
		}
	}
	return slots
}

func (h *SpaceHandler) List(c *gin.Context) {
	rows, err := h.db.Query(c.Request.Context(),
		`SELECT `+spaceSelectCols+` FROM spaces ORDER BY created_at DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var spaces []models.Space
	for rows.Next() {
		var s models.Space
		if err := scanSpace(rows, &s); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		spaces = append(spaces, s)
	}
	c.JSON(http.StatusOK, gin.H{"data": spaces, "total": len(spaces)})
}

func (h *SpaceHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var s models.Space
	err := scanSpace(h.db.QueryRow(c.Request.Context(),
		`SELECT `+spaceSelectCols+` FROM spaces WHERE id = $1`, id), &s)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "space not found"})
		return
	}
	s.Slots = h.loadSlots(c, id)
	c.JSON(http.StatusOK, gin.H{"data": s})
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (h *SpaceHandler) Create(c *gin.Context) {
	var s models.Space
	if err := c.ShouldBindJSON(&s); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(s.Amenities) == 0 {
		s.Amenities = []byte("[]")
	}
	if len(s.Images) == 0 {
		s.Images = []byte("[]")
	}
	if len(s.Documents) == 0 {
		s.Documents = []byte("[]")
	}
	if s.Shape == "" {
		s.Shape = "rect"
	}
	err := h.db.QueryRow(c.Request.Context(),
		`INSERT INTO spaces (name, capacity, location, status, floor, floor_id, region_json, amenities,
		 shape, images, documents, available_from, available_to)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,NULLIF($12,'')::date,NULLIF($13,'')::date)
		 RETURNING id, created_at, updated_at`,
		s.Name, s.Capacity, s.Location, s.Status, s.Floor, s.FloorID, s.RegionJSON, s.Amenities,
		s.Shape, s.Images, s.Documents, deref(s.AvailableFrom), deref(s.AvailableTo)).
		Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": s})
}

func (h *SpaceHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var s models.Space
	if err := c.ShouldBindJSON(&s); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(s.Amenities) == 0 {
		s.Amenities = []byte("[]")
	}
	if len(s.Images) == 0 {
		s.Images = []byte("[]")
	}
	if len(s.Documents) == 0 {
		s.Documents = []byte("[]")
	}
	if s.Shape == "" {
		s.Shape = "rect"
	}
	_, err := h.db.Exec(c.Request.Context(),
		`UPDATE spaces SET name=$1, capacity=$2, location=$3, status=$4, floor=$5,
		 floor_id=$6, region_json=$7, amenities=$8, shape=$9, images=$10, documents=$11,
		 available_from=NULLIF($12,'')::date, available_to=NULLIF($13,'')::date, updated_at=NOW()
		 WHERE id=$14`,
		s.Name, s.Capacity, s.Location, s.Status, s.Floor, s.FloorID, s.RegionJSON, s.Amenities,
		s.Shape, s.Images, s.Documents, deref(s.AvailableFrom), deref(s.AvailableTo), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "updated"}})
}

func (h *SpaceHandler) SaveLayout(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req models.LayoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, err := h.db.Exec(c.Request.Context(),
		`UPDATE spaces SET layout_json=$1, updated_at=NOW() WHERE id=$2`,
		req.LayoutJSON, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "layout_saved", "space", id, fmt.Sprintf("layout saved for space %d", id), "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "layout saved"}})
}

// SaveRegion persists a space's clickable hotspot (and optional floor link) on a floor plan.
func (h *SpaceHandler) SaveRegion(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req models.RegionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, err := h.db.Exec(c.Request.Context(),
		`UPDATE spaces SET region_json=$1, floor_id=COALESCE($2, floor_id), updated_at=NOW() WHERE id=$3`,
		req.RegionJSON, req.FloorID, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "region_saved", "space", id, fmt.Sprintf("region saved for space %d", id), "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "region saved"}})
}

// SaveSlots replaces the full timetable set for a space.
func (h *SpaceHandler) SaveSlots(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req models.SlotsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx := c.Request.Context()
	tx, err := h.db.Begin(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM space_slots WHERE space_id=$1`, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	for i, sl := range req.Slots {
		if sl.StartTime == "" || sl.EndTime == "" {
			continue
		}
		label := sl.Label
		if label == "" {
			label = sl.StartTime + "-" + sl.EndTime
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO space_slots (space_id, label, start_time, end_time, display_order)
			 VALUES ($1,$2,$3::time,$4::time,$5)`, id, label, sl.StartTime, sl.EndTime, i); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	if err := tx.Commit(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "slots saved"}})
}

// UploadImage stores a space photo and appends its URL to the images gallery.
func (h *SpaceHandler) UploadImage(c *gin.Context) {
	h.uploadMedia(c, "image", []string{".png", ".jpg", ".jpeg", ".webp", ".gif"}, "images", false)
}

// UploadDocument stores a document and appends {name,url} to documents.
func (h *SpaceHandler) UploadDocument(c *gin.Context) {
	h.uploadMedia(c, "file", []string{".pdf", ".png", ".jpg", ".jpeg", ".doc", ".docx", ".xls", ".xlsx", ".txt"}, "documents", true)
}

func (h *SpaceHandler) uploadMedia(c *gin.Context, field string, allowedExt []string, column string, withName bool) {
	id, _ := strconv.Atoi(c.Param("id"))

	file, err := c.FormFile(field)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": field + " required"})
		return
	}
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
	if err := os.MkdirAll(spaceUploadDir, 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to prepare upload directory"})
		return
	}
	filename := fmt.Sprintf("space-%d-%d%s", id, time.Now().UnixNano(), ext)
	if err := c.SaveUploadedFile(file, filepath.Join(spaceUploadDir, filename)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}
	url := "/api/uploads/spaces/" + filename

	// Append to the JSONB array. Documents store {name,url}; images store a bare url string.
	var element string
	if withName {
		element = fmt.Sprintf(`{"name":%q,"url":%q}`, file.Filename, url)
	} else {
		element = fmt.Sprintf("%q", url)
	}
	var updated []byte
	err = h.db.QueryRow(c.Request.Context(),
		`UPDATE spaces SET `+column+`=COALESCE(`+column+`,'[]') || $1::jsonb, updated_at=NOW() WHERE id=$2 RETURNING `+column,
		element, id).Scan(&updated)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"url": url, column: string(updated)}})
}

func (h *SpaceHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	_, err := h.db.Exec(c.Request.Context(), `DELETE FROM spaces WHERE id=$1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "deleted"}})
}
