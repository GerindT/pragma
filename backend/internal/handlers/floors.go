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

const floorUploadDir = "./uploads/floors"

func RegisterFloorRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &FloorHandler{db: db}
	floors := r.Group("/floors")
	{
		floors.GET("", h.List)
		floors.GET("/:id", h.Get)
		floors.POST("", h.Create)
		floors.PUT("/:id", h.Update)
		floors.POST("/:id/image", h.UploadImage)
		floors.DELETE("/:id", h.Delete)
	}
}

type FloorHandler struct{ db *pgxpool.Pool }

func (h *FloorHandler) List(c *gin.Context) {
	rows, err := h.db.Query(c.Request.Context(),
		`SELECT id, name, level, COALESCE(image_url,''), display_order, status, created_at, updated_at
		 FROM floors ORDER BY display_order ASC, id ASC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	floors := []models.Floor{}
	for rows.Next() {
		var f models.Floor
		if err := rows.Scan(&f.ID, &f.Name, &f.Level, &f.ImageURL, &f.DisplayOrder, &f.Status, &f.CreatedAt, &f.UpdatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		floors = append(floors, f)
	}
	c.JSON(http.StatusOK, gin.H{"data": floors, "total": len(floors)})
}

func (h *FloorHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var f models.Floor
	err := h.db.QueryRow(c.Request.Context(),
		`SELECT id, name, level, COALESCE(image_url,''), display_order, status, created_at, updated_at
		 FROM floors WHERE id = $1`, id).
		Scan(&f.ID, &f.Name, &f.Level, &f.ImageURL, &f.DisplayOrder, &f.Status, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "floor not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": f})
}

func (h *FloorHandler) Create(c *gin.Context) {
	var f models.Floor
	if err := c.ShouldBindJSON(&f); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if f.Status == "" {
		f.Status = "active"
	}
	err := h.db.QueryRow(c.Request.Context(),
		`INSERT INTO floors (name, level, image_url, display_order, status)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at, updated_at`,
		f.Name, f.Level, f.ImageURL, f.DisplayOrder, f.Status).
		Scan(&f.ID, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "floor_created", "floor", f.ID, fmt.Sprintf("created floor: %s", f.Name), "", "")

	c.JSON(http.StatusCreated, gin.H{"data": f})
}

func (h *FloorHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var f models.Floor
	if err := c.ShouldBindJSON(&f); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, err := h.db.Exec(c.Request.Context(),
		`UPDATE floors SET name=$1, level=$2, display_order=$3, status=$4, updated_at=NOW()
		 WHERE id=$5`,
		f.Name, f.Level, f.DisplayOrder, f.Status, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "floor_updated", "floor", id, fmt.Sprintf("updated floor: %s", f.Name), "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "updated"}})
}

// UploadImage accepts a multipart "image" file, stores it under uploads/floors,
// and persists the public URL on the floor row.
func (h *FloorHandler) UploadImage(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "image file required"})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".svg":
		// allowed
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported image type"})
		return
	}

	if err := os.MkdirAll(floorUploadDir, 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to prepare upload directory"})
		return
	}

	filename := fmt.Sprintf("floor-%d-%d%s", id, time.Now().UnixNano(), ext)
	dest := filepath.Join(floorUploadDir, filename)
	if err := c.SaveUploadedFile(file, dest); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save image"})
		return
	}

	imageURL := "/api/uploads/floors/" + filename
	_, err = h.db.Exec(c.Request.Context(),
		`UPDATE floors SET image_url=$1, updated_at=NOW() WHERE id=$2`, imageURL, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	audit.LogAudit(h.db, c, 0, "", "", "floor_image_uploaded", "floor", id, fmt.Sprintf("uploaded image for floor %d", id), "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"image_url": imageURL}})
}

func (h *FloorHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	// Detach spaces from this floor first to satisfy the FK.
	if _, err := h.db.Exec(c.Request.Context(), `UPDATE spaces SET floor_id=NULL WHERE floor_id=$1`, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if _, err := h.db.Exec(c.Request.Context(), `DELETE FROM floors WHERE id=$1`, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "deleted"}})
}
