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
	"github.com/pyramid-backstage/backend/internal/models"
)

const taskUploadDir = "./uploads/tasks"

const taskSelectCols = `t.id, t.title, COALESCE(t.description,''), t.status, t.priority, t.event_id,
	COALESCE(t.assigned_to,''), t.due_date, COALESCE(t.created_by,''), COALESCE(t.completed_by,''),
	t.completed_at, t.created_at, t.updated_at`

func RegisterTaskRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &TaskHandler{db: db}
	tasks := r.Group("/tasks")
	{
		tasks.GET("/:id", h.Get)
		tasks.PUT("/:id", h.Update)
		tasks.PATCH("/:id/status", h.UpdateStatus)
		tasks.DELETE("/:id", h.Delete)
		tasks.POST("/:id/comments", h.AddComment)
		tasks.POST("/:id/attachments", h.UploadAttachment)
	}
}

type TaskHandler struct{ db *pgxpool.Pool }

func (h *TaskHandler) ListByEvent(c *gin.Context) {
	eventID, _ := strconv.Atoi(c.Param("id"))
	ctx := c.Request.Context()

	rows, err := h.db.Query(ctx,
		`SELECT `+taskSelectCols+`,
		 (SELECT COUNT(*)::int FROM task_comments WHERE task_id = t.id),
		 (SELECT COUNT(*)::int FROM task_attachments WHERE task_id = t.id)
		 FROM tasks t WHERE t.event_id = $1 ORDER BY t.created_at`, eventID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	tasks := []models.Task{}
	for rows.Next() {
		t, err := scanTaskRow(rows)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		tasks = append(tasks, t)
	}
	c.JSON(http.StatusOK, gin.H{"data": tasks, "total": len(tasks)})
}

func (h *TaskHandler) CreateForEvent(c *gin.Context) {
	eventID, _ := strconv.Atoi(c.Param("id"))
	ctx := c.Request.Context()

	var body struct {
		Title       string     `json:"title"`
		Description string     `json:"description"`
		Priority    string     `json:"priority"`
		AssignedTo  string     `json:"assigned_to"`
		DueDate     *time.Time `json:"due_date"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if strings.TrimSpace(body.Title) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title required"})
		return
	}

	priority := body.Priority
	if priority == "" {
		priority = "medium"
	}
	email := authEmail(c)

	var t models.Task
	var completedBy *string
	err := h.db.QueryRow(ctx,
		`INSERT INTO tasks (title, description, status, priority, event_id, assigned_to, due_date, created_by)
		 VALUES ($1, $2, 'pending', $3, $4, $5, $6, $7)
		 RETURNING id, title, COALESCE(description,''), status, priority, event_id,
		 COALESCE(assigned_to,''), due_date, COALESCE(created_by,''), completed_by,
		 completed_at, created_at, updated_at`,
		body.Title, body.Description, priority, eventID, body.AssignedTo, body.DueDate, email).
		Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.EventID,
			&t.AssignedTo, &t.DueDate, &t.CreatedBy, &completedBy, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt)
	if completedBy != nil {
		t.CompletedBy = *completedBy
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	logTaskActivity(h.db, ctx, t.ID, email, "created", map[string]interface{}{
		"title":  t.Title,
		"source": "manual",
	})
	audit.LogAudit(h.db, c, 0, "", "", "task_created", "task", t.ID, fmt.Sprintf("created task: %s", t.Title), "", "")

	c.JSON(http.StatusCreated, gin.H{"data": t})
}

func (h *TaskHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	ctx := c.Request.Context()

	t, err := h.loadTask(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	detail := models.TaskDetail{Task: t}
	detail.Comments, _ = h.loadComments(ctx, id)
	detail.Attachments, _ = h.loadAttachments(ctx, id)
	detail.Activity, _ = h.loadActivity(ctx, id)

	c.JSON(http.StatusOK, gin.H{"data": detail})
}

func (h *TaskHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	ctx := c.Request.Context()

	var body struct {
		Title       string     `json:"title"`
		Description string     `json:"description"`
		Priority    string     `json:"priority"`
		AssignedTo  string     `json:"assigned_to"`
		DueDate     *time.Time `json:"due_date"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	old, err := h.loadTask(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	priority := body.Priority
	if priority == "" {
		priority = old.Priority
	}
	title := body.Title
	if title == "" {
		title = old.Title
	}

	_, err = h.db.Exec(ctx,
		`UPDATE tasks SET title=$1, description=$2, priority=$3, assigned_to=$4, due_date=$5, updated_at=NOW()
		 WHERE id=$6`,
		title, body.Description, priority, body.AssignedTo, body.DueDate, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	email := authEmail(c)
	logTaskActivity(h.db, ctx, id, email, "updated", map[string]interface{}{
		"title": title,
	})
	audit.LogAudit(h.db, c, 0, "", "", "task_updated", "task", id, fmt.Sprintf("updated task: %s", title), "", "")

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "updated"}})
}

func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	ctx := c.Request.Context()

	var body struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	status := normalizeTaskStatus(body.Status)
	if status == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}

	old, err := h.loadTask(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	email := authEmail(c)
	var completedBy *string
	var completedAt *time.Time
	if status == "done" {
		completedBy = &email
		now := time.Now()
		completedAt = &now
	} else {
		completedBy = nil
		completedAt = nil
	}

	_, err = h.db.Exec(ctx,
		`UPDATE tasks SET status=$1, completed_by=$2, completed_at=$3, updated_at=NOW() WHERE id=$4`,
		status, completedBy, completedAt, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	logTaskActivity(h.db, ctx, id, email, "status_changed", map[string]interface{}{
		"from": old.Status,
		"to":   status,
	})
	audit.LogAudit(h.db, c, 0, "", "", "task_status_changed", "task", id,
		fmt.Sprintf("status changed from %s to %s for task: %s", old.Status, status, old.Title), "", "")

	t, _ := h.loadTask(ctx, id)
	c.JSON(http.StatusOK, gin.H{"data": t})
}

func (h *TaskHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	ctx := c.Request.Context()

	old, err := h.loadTask(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	_, err = h.db.Exec(ctx, `DELETE FROM tasks WHERE id=$1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	email := authEmail(c)
	audit.LogAudit(h.db, c, 0, "", "", "task_deleted", "task", id, fmt.Sprintf("deleted task: %s", old.Title), "", "")
	_ = email

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "deleted"}})
}

func (h *TaskHandler) AddComment(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	ctx := c.Request.Context()

	var body struct {
		Body string `json:"body"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if strings.TrimSpace(body.Body) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body required"})
		return
	}

	if _, err := h.loadTask(ctx, id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	email := authEmail(c)
	userID := authUserID(c)

	var comment models.TaskComment
	err := h.db.QueryRow(ctx,
		`INSERT INTO task_comments (task_id, user_id, user_email, body)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, task_id, COALESCE(user_id,0), user_email, body, created_at`,
		id, userID, email, body.Body).
		Scan(&comment.ID, &comment.TaskID, &comment.UserID, &comment.UserEmail, &comment.Body, &comment.CreatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	logTaskActivity(h.db, ctx, id, email, "comment_added", map[string]interface{}{
		"comment_id": comment.ID,
		"preview":    truncate(body.Body, 80),
	})

	c.JSON(http.StatusCreated, gin.H{"data": comment})
}

func (h *TaskHandler) UploadAttachment(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	ctx := c.Request.Context()

	if _, err := h.loadTask(ctx, id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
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

	if err := os.MkdirAll(taskUploadDir, 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to prepare upload directory"})
		return
	}

	filename := fmt.Sprintf("task-%d-%d%s", id, time.Now().UnixNano(), ext)
	if err := c.SaveUploadedFile(file, filepath.Join(taskUploadDir, filename)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	url := "/api/uploads/tasks/" + filename
	mimeType := file.Header.Get("Content-Type")
	email := authEmail(c)

	var att models.TaskAttachment
	err = h.db.QueryRow(ctx,
		`INSERT INTO task_attachments (task_id, name, url, mime_type, uploaded_by)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, task_id, name, url, COALESCE(mime_type,''), uploaded_by, created_at`,
		id, file.Filename, url, mimeType, email).
		Scan(&att.ID, &att.TaskID, &att.Name, &att.URL, &att.MimeType, &att.UploadedBy, &att.CreatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	logTaskActivity(h.db, ctx, id, email, "attachment_added", map[string]interface{}{
		"attachment_id": att.ID,
		"filename":      file.Filename,
	})

	c.JSON(http.StatusCreated, gin.H{"data": att})
}

func scanTaskRow(rows interface {
	Scan(dest ...any) error
}) (models.Task, error) {
	var t models.Task
	var completedBy *string
	err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.EventID,
		&t.AssignedTo, &t.DueDate, &t.CreatedBy, &completedBy, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
		&t.CommentCount, &t.AttachmentCount)
	if completedBy != nil {
		t.CompletedBy = *completedBy
	}
	return t, err
}

func scanTaskRowBasic(rows interface {
	Scan(dest ...any) error
}) (models.Task, error) {
	var t models.Task
	var completedBy *string
	err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.EventID,
		&t.AssignedTo, &t.DueDate, &t.CreatedBy, &completedBy, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt)
	if completedBy != nil {
		t.CompletedBy = *completedBy
	}
	return t, err
}

func (h *TaskHandler) loadTask(ctx context.Context, id int) (models.Task, error) {
	row := h.db.QueryRow(ctx,
		`SELECT `+taskSelectCols+` FROM tasks t WHERE t.id = $1`, id)
	return scanTaskRowBasic(row)
}

func (h *TaskHandler) loadComments(ctx context.Context, taskID int) ([]models.TaskComment, error) {
	rows, err := h.db.Query(ctx,
		`SELECT id, task_id, COALESCE(user_id,0), user_email, body, created_at
		 FROM task_comments WHERE task_id = $1 ORDER BY created_at`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.TaskComment{}
	for rows.Next() {
		var c models.TaskComment
		if rows.Scan(&c.ID, &c.TaskID, &c.UserID, &c.UserEmail, &c.Body, &c.CreatedAt) == nil {
			out = append(out, c)
		}
	}
	return out, nil
}

func (h *TaskHandler) loadAttachments(ctx context.Context, taskID int) ([]models.TaskAttachment, error) {
	rows, err := h.db.Query(ctx,
		`SELECT id, task_id, name, url, COALESCE(mime_type,''), uploaded_by, created_at
		 FROM task_attachments WHERE task_id = $1 ORDER BY created_at`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.TaskAttachment{}
	for rows.Next() {
		var a models.TaskAttachment
		if rows.Scan(&a.ID, &a.TaskID, &a.Name, &a.URL, &a.MimeType, &a.UploadedBy, &a.CreatedAt) == nil {
			out = append(out, a)
		}
	}
	return out, nil
}

func (h *TaskHandler) loadActivity(ctx context.Context, taskID int) ([]models.TaskActivity, error) {
	rows, err := h.db.Query(ctx,
		`SELECT id, task_id, user_email, action, COALESCE(details::text,'{}'), created_at
		 FROM task_activity WHERE task_id = $1 ORDER BY created_at DESC`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.TaskActivity{}
	for rows.Next() {
		var a models.TaskActivity
		if rows.Scan(&a.ID, &a.TaskID, &a.UserEmail, &a.Action, &a.Details, &a.CreatedAt) == nil {
			out = append(out, a)
		}
	}
	return out, nil
}

func authEmail(c *gin.Context) string {
	if e, ok := c.Get("user_email"); ok {
		return e.(string)
	}
	return "unknown"
}

func authUserID(c *gin.Context) int {
	if id, ok := c.Get("user_id"); ok {
		return id.(int)
	}
	return 0
}

func normalizeTaskStatus(s string) string {
	switch s {
	case "todo":
		return "pending"
	case "pending", "in_progress", "done":
		return s
	default:
		return ""
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func logTaskActivity(db *pgxpool.Pool, ctx context.Context, taskID int, userEmail, action string, details map[string]interface{}) {
	detailsJSON, _ := json.Marshal(details)
	go func() {
		_, _ = db.Exec(context.Background(),
			`INSERT INTO task_activity (task_id, user_email, action, details) VALUES ($1, $2, $3, $4)`,
			taskID, userEmail, action, detailsJSON)
	}()
}

// InsertGeneratedTask inserts one auto-generated task and logs activity.
func InsertGeneratedTask(ctx context.Context, db *pgxpool.Pool, eventID int, title, assignedTo string, dueDate time.Time, createdBy string) (int, error) {
	var taskID int
	err := db.QueryRow(ctx,
		`INSERT INTO tasks (title, description, status, priority, event_id, assigned_to, due_date, created_by)
		 VALUES ($1, '', 'pending', 'medium', $2, $3, $4, $5) RETURNING id`,
		title, eventID, assignedTo, dueDate, createdBy).Scan(&taskID)
	if err != nil {
		return 0, err
	}
	logTaskActivity(db, ctx, taskID, createdBy, "created", map[string]interface{}{
		"title":  title,
		"source": "auto_template",
	})
	return taskID, nil
}

func queryEventTasks(ctx context.Context, db *pgxpool.Pool, eventID int) ([]models.Task, error) {
	rows, err := db.Query(ctx,
		`SELECT `+taskSelectCols+`,
		 (SELECT COUNT(*)::int FROM task_comments WHERE task_id = t.id),
		 (SELECT COUNT(*)::int FROM task_attachments WHERE task_id = t.id)
		 FROM tasks t WHERE t.event_id = $1 ORDER BY t.created_at`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks := []models.Task{}
	for rows.Next() {
		t, err := scanTaskRow(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}
