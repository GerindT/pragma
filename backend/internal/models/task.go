package models

import "time"

type Task struct {
	ID              int        `json:"id"`
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	Status          string     `json:"status"`
	Priority        string     `json:"priority"`
	EventID         int        `json:"event_id"`
	AssignedTo      string     `json:"assigned_to"`
	DueDate         *time.Time `json:"due_date"`
	CreatedBy       string     `json:"created_by"`
	CompletedBy     string     `json:"completed_by,omitempty"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	CommentCount    int        `json:"comment_count,omitempty"`
	AttachmentCount int        `json:"attachment_count,omitempty"`
}

type TaskComment struct {
	ID        int       `json:"id"`
	TaskID    int       `json:"task_id"`
	UserID    int       `json:"user_id"`
	UserEmail string    `json:"user_email"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type TaskAttachment struct {
	ID         int       `json:"id"`
	TaskID     int       `json:"task_id"`
	Name       string    `json:"name"`
	URL        string    `json:"url"`
	MimeType   string    `json:"mime_type"`
	UploadedBy string    `json:"uploaded_by"`
	CreatedAt  time.Time `json:"created_at"`
}

type TaskActivity struct {
	ID        int       `json:"id"`
	TaskID    int       `json:"task_id"`
	UserEmail string    `json:"user_email"`
	Action    string    `json:"action"`
	Details   string    `json:"details"`
	CreatedAt time.Time `json:"created_at"`
}

type TaskDetail struct {
	Task
	Comments    []TaskComment    `json:"comments"`
	Attachments []TaskAttachment `json:"attachments"`
	Activity    []TaskActivity   `json:"activity"`
}
