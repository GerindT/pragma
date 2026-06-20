package models

import (
	"encoding/json"
	"time"
)

type Space struct {
	ID            int             `json:"id"`
	Name          string          `json:"name"`
	Capacity      int             `json:"capacity"`
	Location      string          `json:"location"`
	Status        string          `json:"status"`
	Floor         int             `json:"floor"`
	FloorID       *int            `json:"floor_id"`
	RegionJSON    string          `json:"region_json"`
	Amenities     json.RawMessage `json:"amenities"`
	Shape         string          `json:"shape"`
	Images        json.RawMessage `json:"images"`
	Documents     json.RawMessage `json:"documents"`
	AvailableFrom *string         `json:"available_from"`
	AvailableTo   *string         `json:"available_to"`
	LayoutJSON    string          `json:"layout_json"`
	Slots         []SpaceSlot     `json:"slots"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// SpaceSlot is a recurring daily timetable a manager offers for a space.
type SpaceSlot struct {
	ID           int    `json:"id"`
	SpaceID      int    `json:"space_id"`
	Label        string `json:"label"`
	StartTime    string `json:"start_time"`
	EndTime      string `json:"end_time"`
	DisplayOrder int    `json:"display_order"`
}

// EventSlot is one reserved (day, slot) for a booked event.
type EventSlot struct {
	Date      string `json:"date"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Label     string `json:"label"`
}

// RegionRequest persists a space's clickable hotspot on its floor plan.
type RegionRequest struct {
	FloorID    *int   `json:"floor_id"`
	RegionJSON string `json:"region_json"`
}

// SlotsRequest replaces the full set of timetables for a space.
type SlotsRequest struct {
	Slots []SpaceSlot `json:"slots"`
}

type LayoutRequest struct {
	LayoutJSON string `json:"layout_json" binding:"required"`
}
