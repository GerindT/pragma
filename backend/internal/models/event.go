package models

import "time"

type Event struct {
	ID                  int         `json:"id"`
	Name                string      `json:"name"`
	Description         string      `json:"description"`
	Status              string      `json:"status"`
	StartDate           *time.Time  `json:"start_date"`
	EndDate             *time.Time  `json:"end_date"`
	ClientName          string      `json:"client_name"`
	ClientEmail         string      `json:"client_email"`
	ClientPhone         string      `json:"client_phone"`
	ClientCompany       string      `json:"client_company"`
	EventType           string      `json:"event_type"`
	SetupDate           *time.Time  `json:"setup_date"`
	TeardownDate        *time.Time  `json:"teardown_date"`
	AttendeeCount       int         `json:"attendee_count"`
	CateringRequired    bool        `json:"catering_required"`
	AVRequired          bool        `json:"av_required"`
	SpecialRequirements string      `json:"special_requirements"`
	CustomLayoutJSON    string      `json:"custom_layout_json"`
	CustomLayoutNotes   string      `json:"custom_layout_notes"`
	InternalNotes       string      `json:"internal_notes"`
	QuoteTotal          float64     `json:"quote_total"`
	QuoteBreakdown      string      `json:"quote_breakdown"`
	QuoteHistory        string      `json:"quote_history"`
	StatusLabel         string      `json:"status_label"`
	MaterialsStatus     string      `json:"materials_status"`
	MaterialsPending    int         `json:"materials_pending_count"`
	ChangeLog           string      `json:"change_log"`
	DocumentURLs        string      `json:"document_urls"`
	SpaceID             *int        `json:"space_id"`
	RefNumber           string      `json:"ref_number"`
	SubmissionType      string      `json:"submission_type"`
	SpaceName           string      `json:"space_name,omitempty"`
	FirstSlotDate       string      `json:"first_slot_date,omitempty"`
	FirstSlotLabel      string      `json:"first_slot_label,omitempty"`
	Slots               []EventSlot `json:"slots,omitempty"`
	CreatedAt           time.Time   `json:"created_at"`
	UpdatedAt           time.Time   `json:"updated_at"`
}
