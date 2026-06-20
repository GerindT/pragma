package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/availability"
	"github.com/pyramid-backstage/backend/internal/matching"
	"github.com/pyramid-backstage/backend/internal/models"
)

// EnrichBookingContext queries live availability and space matches for the AI prompt.
func EnrichBookingContext(ctx context.Context, db *pgxpool.Pool, bc BookingContext) (EnrichedContext, json.RawMessage) {
	out := EnrichedContext{}
	var availabilityPayload map[string]interface{}

	if bc.SpaceID > 0 {
		capacity, _ := loadSpaceCapacity(ctx, db, bc.SpaceID)
		out.SpaceCapacity = capacity

		from, to := dateRangeFromContext(bc)
		slots := loadSpaceSlots(ctx, db, bc.SpaceID)
		taken := loadTakenSlots(ctx, db, bc.SpaceID, from, to)

		slotLabels := make([]string, 0, len(slots))
		for _, s := range slots {
			slotLabels = append(slotLabels, fmt.Sprintf("%s (%s-%s)", s.Label, s.StartTime, s.EndTime))
		}

		takenSummary := make([]string, 0, len(taken))
		for _, t := range taken {
			takenSummary = append(takenSummary, fmt.Sprintf("%s: %s", t["date"], t["label"]))
		}

		out.SlotSummary = fmt.Sprintf("Space %q (id=%d, capacity=%d). Slot definitions: [%s]. Already booked: [%s]",
			bc.SpaceName, bc.SpaceID, capacity, strings.Join(slotLabels, ", "), strings.Join(takenSummary, ", "))

		availabilityPayload = map[string]interface{}{
			"space_id":   bc.SpaceID,
			"space_name": bc.SpaceName,
			"capacity":   capacity,
			"from":       from.Format("2006-01-02"),
			"to":         to.Format("2006-01-02"),
			"slots":      slots,
			"taken":      taken,
		}
	}

	attendees := bc.AttendeeCount
	if attendees <= 0 {
		attendees = 1
	}

	dateForMatch := ""
	if len(bc.SelectedDates) > 0 {
		dateForMatch = bc.SelectedDates[0]
	}

	booked := map[int]bool{}
	if dateForMatch != "" {
		if ids, err := availability.FullyBookedSpaceIDsForDate(ctx, db, dateForMatch); err == nil {
			for _, sid := range ids {
				booked[sid] = true
			}
		}
	}

	matches, err := matching.ScoreSpaces(ctx, db, attendees, false, false, booked)
	if err == nil && len(matches) > 0 {
		top := matches
		if len(top) > 5 {
			top = top[:5]
		}
		parts := make([]string, 0, len(top))
		for _, m := range top {
			parts = append(parts, fmt.Sprintf("id=%d %q cap=%d score=%.0f avail=%v (%s)",
				m.ID, m.Name, m.Capacity, m.Score, m.Available, m.Reason))
		}
		out.SpaceMatches = strings.Join(parts, "; ")
		if availabilityPayload == nil {
			availabilityPayload = map[string]interface{}{}
		}
		availabilityPayload["recommended_spaces"] = top
	}

	var availJSON json.RawMessage
	if availabilityPayload != nil {
		availJSON, _ = json.Marshal(availabilityPayload)
	}
	return out, availJSON
}

func dateRangeFromContext(bc BookingContext) (time.Time, time.Time) {
	from := time.Now()
	to := from.AddDate(0, 1, 0)

	if len(bc.SelectedDates) > 0 {
		if d, err := time.Parse("2006-01-02", bc.SelectedDates[0]); err == nil {
			from = d
		}
		if d, err := time.Parse("2006-01-02", bc.SelectedDates[len(bc.SelectedDates)-1]); err == nil {
			to = d.AddDate(0, 7, 0)
		}
	}
	return from, to
}

func loadSpaceCapacity(ctx context.Context, db *pgxpool.Pool, spaceID int) (int, error) {
	var cap int
	err := db.QueryRow(ctx, `SELECT capacity FROM spaces WHERE id=$1`, spaceID).Scan(&cap)
	return cap, err
}

func loadSpaceSlots(ctx context.Context, db *pgxpool.Pool, spaceID int) []models.SpaceSlot {
	slots := []models.SpaceSlot{}
	rows, err := db.Query(ctx,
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

func loadTakenSlots(ctx context.Context, db *pgxpool.Pool, spaceID int, from, to time.Time) []map[string]string {
	rows, err := db.Query(ctx,
		`SELECT TO_CHAR(es.slot_date,'YYYY-MM-DD'), es.label, TO_CHAR(es.start_time,'HH24:MI')
		 FROM event_slots es JOIN events e ON e.id = es.event_id
		 WHERE es.space_id=$1 AND e.status IN ('draft','pending','review','confirmed','in_progress')
		 AND es.slot_date BETWEEN $2 AND $3`, spaceID, from, to)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []map[string]string{}
	for rows.Next() {
		var d, label, start string
		if rows.Scan(&d, &label, &start) == nil {
			out = append(out, map[string]string{"date": d, "label": label, "start_time": start})
		}
	}
	return out
}
