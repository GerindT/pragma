package eventsutil

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/models"
	"github.com/pyramid-backstage/backend/internal/pricing"
)

// GenerateRefNumber returns a unique-looking booking reference.
func GenerateRefNumber() string {
	return fmt.Sprintf("PYR-%s-%05d", time.Now().Format("2006"), rand.Intn(99999))
}

// NullableSpaceID converts 0 to nil for nullable FK columns.
func NullableSpaceID(id int) *int {
	if id == 0 {
		return nil
	}
	return &id
}

// InsertEventSlots writes one event_slots row per reserved (day, slot) and
// returns the min/max booked dates. Returns (nil,nil) when no slots are given.
func InsertEventSlots(ctx context.Context, db *pgxpool.Pool, eventID, spaceID int, slots []models.EventSlot) (*time.Time, *time.Time) {
	var minD, maxD *time.Time
	for _, sl := range slots {
		d, err := time.Parse("2006-01-02", sl.Date)
		if err != nil || sl.StartTime == "" || sl.EndTime == "" {
			continue
		}
		_, _ = db.Exec(ctx,
			`INSERT INTO event_slots (event_id, space_id, slot_date, start_time, end_time, label)
			 VALUES ($1,$2,$3::date,$4::time,$5::time,$6)`,
			eventID, NullableSpaceID(spaceID), sl.Date, sl.StartTime, sl.EndTime, sl.Label)
		dd := d
		if minD == nil || dd.Before(*minD) {
			minD = &dd
		}
		if maxD == nil || dd.After(*maxD) {
			maxD = &dd
		}
	}
	return minD, maxD
}

// StatusLabelFor maps machine status to human label.
func StatusLabelFor(status string) string {
	labels := map[string]string{
		"draft":       "Inquiry",
		"pending":     "Under Review",
		"review":      "Under Review",
		"confirmed":   "Confirmed",
		"in_progress": "In Progress",
		"done":        "Done",
		"cancelled":   "Cancelled",
	}
	if l, ok := labels[status]; ok {
		return l
	}
	return status
}

// SubmissionType detects rental application JSON vs plain text booking.
func SubmissionType(specialRequirements string) string {
	if IsRentalApplication(specialRequirements) {
		return "rental_application"
	}
	return "event_booking"
}

// IsRentalApplication returns true when special_requirements is Albanian application JSON.
func IsRentalApplication(specialRequirements string) bool {
	s := strings.TrimSpace(specialRequirements)
	if !strings.HasPrefix(s, "{") {
		return false
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return false
	}
	_, hasApp := m["aplikim_per"]
	_, hasInfo := m["informacioni_i_aplikantit"]
	return hasApp && hasInfo
}

// LoadEventSlots fetches booked slots for an event.
func LoadEventSlots(ctx context.Context, db *pgxpool.Pool, eventID int) ([]models.EventSlot, error) {
	rows, err := db.Query(ctx,
		`SELECT slot_date::text, start_time::text, end_time::text, COALESCE(label,'')
		 FROM event_slots WHERE event_id = $1 ORDER BY slot_date, start_time`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slots []models.EventSlot
	for rows.Next() {
		var sl models.EventSlot
		var start, end string
		if err := rows.Scan(&sl.Date, &start, &end, &sl.Label); err != nil {
			continue
		}
		sl.StartTime = trimTime(start)
		sl.EndTime = trimTime(end)
		slots = append(slots, sl)
	}
	return slots, nil
}

func trimTime(t string) string {
	if len(t) >= 5 {
		return t[:5]
	}
	return t
}

// QuoteHistoryEntry is one persisted quote snapshot.
type QuoteHistoryEntry struct {
	Timestamp  string                 `json:"timestamp"`
	UserEmail  string                 `json:"user_email"`
	Trigger    string                 `json:"trigger"`
	Total      float64                `json:"total"`
	Breakdown  map[string]float64     `json:"breakdown"`
	LineItems  []pricing.LineItem     `json:"line_items"`
}

// BuildQuoteHistoryEntry creates a history entry from a quote result.
func BuildQuoteHistoryEntry(q pricing.QuoteResult, userEmail, trigger string) QuoteHistoryEntry {
	return QuoteHistoryEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		UserEmail: userEmail,
		Trigger:   trigger,
		Total:     q.Total,
		Breakdown: q.Breakdown,
		LineItems: q.LineItems,
	}
}

// AppendChangeLogEntry appends a JSON object to events.change_log.
func AppendChangeLogEntry(ctx context.Context, db *pgxpool.Pool, eventID int, entry map[string]interface{}) error {
	entryJSON, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx,
		`UPDATE events SET change_log = COALESCE(change_log, '[]'::jsonb) || $1::jsonb, updated_at = NOW() WHERE id = $2`,
		string(entryJSON), eventID)
	return err
}

// PersistQuote writes quote fields and appends quote_history.
func PersistQuote(ctx context.Context, db *pgxpool.Pool, eventID int, q pricing.QuoteResult, historyEntry QuoteHistoryEntry) error {
	breakdownJSON, err := json.Marshal(q.Breakdown)
	if err != nil {
		return err
	}
	histJSON, err := json.Marshal(historyEntry)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx,
		`UPDATE events SET
			quote_total = $1,
			quote_breakdown = $2,
			quote_history = COALESCE(quote_history, '[]'::jsonb) || $3::jsonb,
			updated_at = NOW()
		 WHERE id = $4`,
		q.Total, string(breakdownJSON), string(histJSON), eventID)
	return err
}

// LoadAssetRates builds quote rates linked to inventory asset categories in the database.
func LoadAssetRates(ctx context.Context, db *pgxpool.Pool) pricing.AssetRates {
	rates := pricing.DefaultAssetRates()
	rows, err := db.Query(ctx, `SELECT LOWER(name), LOWER(category), quantity FROM assets WHERE status != 'unavailable'`)
	if err != nil {
		return rates
	}
	defer rows.Close()
	for rows.Next() {
		var name, cat string
		var qty int
		if rows.Scan(&name, &cat, &qty) != nil || qty <= 0 {
			continue
		}
		switch {
		case strings.Contains(name, "chair"):
			rates["chairs"] = categoryDailyRate(cat, rates["chairs"])
		case strings.Contains(name, "table"):
			rates["tables"] = categoryDailyRate(cat, rates["tables"])
		case strings.Contains(name, "mic"):
			rates["microphones"] = categoryDailyRate(cat, rates["microphones"])
		case strings.Contains(name, "screen"):
			rates["screen"] = categoryDailyRate(cat, rates["screen"])
		case strings.Contains(name, "projector"):
			rates["projector"] = categoryDailyRate(cat, rates["projector"])
		case strings.Contains(name, "laptop"):
			rates["laptop"] = categoryDailyRate(cat, rates["laptop"])
		}
	}
	return rates
}

func categoryDailyRate(category string, fallback float64) float64 {
	switch category {
	case "furniture":
		return fallback
	case "audio":
		return 15
	case "visual":
		return 35
	case "electronics":
		return 25
	default:
		return fallback
	}
}

// RecalculateAndPersist runs the quote engine and saves results.
func RecalculateAndPersist(ctx context.Context, db *pgxpool.Pool, e models.Event, slots []models.EventSlot, userEmail, trigger string) (pricing.QuoteResult, error) {
	rates := LoadAssetRates(ctx, db)
	q := pricing.CalculateQuoteWithRates(e, slots, rates)
	entry := BuildQuoteHistoryEntry(q, userEmail, trigger)
	if err := PersistQuote(ctx, db, e.ID, q, entry); err != nil {
		return q, err
	}
	clEntry := map[string]interface{}{
		"action":    "quote_recalculated",
		"timestamp": entry.Timestamp,
		"user":      userEmail,
		"trigger":   trigger,
		"total":     q.Total,
	}
	_ = AppendChangeLogEntry(ctx, db, e.ID, clEntry)
	return q, nil
}
