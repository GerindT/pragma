package ai

import "encoding/json"

// ChatMessage is one turn in a conversation.
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// BookingContext is the live booking state sent from the frontend.
type BookingContext struct {
	Locale             string          `json:"locale"`
	Stage              string          `json:"stage"`
	SpaceID            int             `json:"spaceId"`
	SpaceName          string          `json:"spaceName"`
	FloorID            int             `json:"floorId"`
	FloorName          string          `json:"floorName"`
	AttendeeCount      int             `json:"attendeeCount"`
	SelectedDates      []string        `json:"selectedDates"`
	SelectedSlots      json.RawMessage `json:"selectedSlots"`
	PartialApplication json.RawMessage `json:"partialApplication"`
}

// Action is a structured suggestion the client may apply.
type Action struct {
	Type     string          `json:"type"`
	Dates    []string        `json:"dates,omitempty"`
	Slots    json.RawMessage `json:"slots,omitempty"`
	Fields   json.RawMessage `json:"fields,omitempty"`
	SpaceID  int             `json:"spaceId,omitempty"`
	Reason   string          `json:"reason,omitempty"`
	Template string          `json:"template,omitempty"`
}

// CustomerChatResponse is returned to the booking assistant UI.
type CustomerChatResponse struct {
	Reply        string          `json:"reply"`
	Actions      []Action        `json:"actions"`
	Availability json.RawMessage `json:"availability,omitempty"`
}

// EnrichedContext holds server-side data injected into the prompt.
type EnrichedContext struct {
	SlotSummary   string `json:"slot_summary,omitempty"`
	SpaceMatches  string `json:"space_matches,omitempty"`
	SpaceCapacity int    `json:"space_capacity,omitempty"`
}
