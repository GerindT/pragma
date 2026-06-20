package eventsutil

import "strings"

// ValidStatusTransition returns true when moving from one event status to another is allowed.
func ValidStatusTransition(from, to string) bool {
	if from == "" || to == "" || from == to {
		return true
	}
	allowed := map[string][]string{
		"draft":       {"pending", "review", "cancelled"},
		"pending":     {"review", "confirmed", "cancelled", "draft"},
		"review":      {"confirmed", "pending", "cancelled", "draft"},
		"confirmed":   {"in_progress", "done", "cancelled"},
		"in_progress": {"done", "cancelled", "confirmed"},
		"done":        {"cancelled"},
		"cancelled":   {"draft"},
	}
	for _, s := range allowed[from] {
		if s == to {
			return true
		}
	}
	return false
}

// QuoteSentLabel normalizes the human label for quote-sent events.
func QuoteSentLabel(label string) bool {
	return strings.Contains(strings.ToLower(strings.TrimSpace(label)), "quote sent")
}
