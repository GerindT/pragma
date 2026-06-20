package models

import "time"

type Floor struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Level        int       `json:"level"`
	ImageURL     string    `json:"image_url"`
	DisplayOrder int       `json:"display_order"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
