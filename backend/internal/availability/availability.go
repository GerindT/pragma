package availability

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/models"
)

var activeStatuses = []string{"draft", "pending", "review", "confirmed", "in_progress"}

// Conflict describes overlapping bookings on the same space.
type Conflict struct {
	SpaceID    int      `json:"space_id"`
	SpaceName  string   `json:"space_name"`
	Date       string   `json:"date"`
	EventIDs   []int    `json:"event_ids"`
	EventNames []string `json:"event_names"`
	SlotLabel  string   `json:"slot_label,omitempty"`
}

// OccupancyBlock is one booked window on a space.
type OccupancyBlock struct {
	EventID       int    `json:"event_id"`
	EventName     string `json:"event_name"`
	RefNumber     string `json:"ref_number"`
	StatusLabel   string `json:"status_label"`
	ClientName    string `json:"client_name"`
	AttendeeCount int    `json:"attendee_count"`
	Date          string `json:"date"`
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
	Label         string `json:"label"`
	Status        string `json:"status"`
	SpaceID       int    `json:"space_id,omitempty"`
}

// CalendarSlot is a bookable timetable row for a space.
type CalendarSlot struct {
	Label     string `json:"label"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

// CalendarSpace is a space with its slot definitions for the grid UI.
type CalendarSpace struct {
	SpaceID   int            `json:"space_id"`
	SpaceName string         `json:"space_name"`
	Capacity  int            `json:"capacity"`
	Floor     int            `json:"floor"`
	FloorID   int            `json:"floor_id"`
	FloorName string         `json:"floor_name"`
	Slots     []CalendarSlot `json:"slots"`
}

// CalendarFloor groups spaces on the same floor for the calendar UI.
type CalendarFloor struct {
	FloorID   int             `json:"floor_id"`
	FloorName string          `json:"floor_name"`
	Level     int             `json:"level"`
	Spaces    []CalendarSpace `json:"spaces"`
}

// UnassignedBlock is a booking without a space assigned yet.
type UnassignedBlock struct {
	EventID       int    `json:"event_id"`
	EventName     string `json:"event_name"`
	RefNumber     string `json:"ref_number"`
	ClientName    string `json:"client_name"`
	Date          string `json:"date"`
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
	Label         string `json:"label"`
	Status        string `json:"status"`
	StatusLabel   string `json:"status_label"`
	AttendeeCount int    `json:"attendee_count"`
}

// CalendarPayload is the combined response for the slot calendar UI.
type CalendarPayload struct {
	Floors     []CalendarFloor   `json:"floors"`
	Spaces     []CalendarSpace   `json:"spaces"`
	Blocks     []OccupancyBlock  `json:"blocks"`
	Unassigned []UnassignedBlock `json:"unassigned"`
}

// SpaceOccupancy groups blocks for one space.
type SpaceOccupancy struct {
	SpaceID   int              `json:"space_id"`
	SpaceName string           `json:"space_name"`
	Blocks    []OccupancyBlock `json:"blocks"`
}

func statusInClause() string {
	return `'draft','pending','review','confirmed','in_progress'`
}

func trimTime(t string) string {
	if len(t) >= 5 {
		return t[:5]
	}
	return t
}

func timesOverlap(startA, endA, startB, endB string) bool {
	return startA < endB && startB < endA
}

// OccupancyGrid returns booked blocks per space between from and to (inclusive dates).
func OccupancyGrid(ctx context.Context, db *pgxpool.Pool, from, to time.Time) ([]SpaceOccupancy, error) {
	fromStr := from.Format("2006-01-02")
	toStr := to.Format("2006-01-02")

	rows, err := db.Query(ctx, fmt.Sprintf(`
		SELECT COALESCE(es.space_id, 0), COALESCE(s.name, ''),
		       es.slot_date::text, es.start_time::text, es.end_time::text, COALESCE(es.label, ''),
		       e.id, e.name, e.status,
		       COALESCE(e.ref_number, ''), COALESCE(e.status_label, ''),
		       COALESCE(e.client_name, ''), COALESCE(e.attendee_count, 0)
		FROM event_slots es
		JOIN events e ON e.id = es.event_id
		LEFT JOIN spaces s ON s.id = es.space_id
		WHERE es.slot_date >= $1::date AND es.slot_date <= $2::date
		  AND e.status IN (%s)
		ORDER BY es.space_id, es.slot_date, es.start_time`, statusInClause()), fromStr, toStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bySpace := map[int]*SpaceOccupancy{}
	for rows.Next() {
		var spaceID, eventID, attendeeCount int
		var spaceName, date, start, end, label, eventName, status string
		var refNumber, statusLabel, clientName string
		if err := rows.Scan(&spaceID, &spaceName, &date, &start, &end, &label, &eventID, &eventName, &status,
			&refNumber, &statusLabel, &clientName, &attendeeCount); err != nil {
			continue
		}
		if bySpace[spaceID] == nil {
			bySpace[spaceID] = &SpaceOccupancy{SpaceID: spaceID, SpaceName: spaceName, Blocks: []OccupancyBlock{}}
		}
		bySpace[spaceID].Blocks = append(bySpace[spaceID].Blocks, OccupancyBlock{
			EventID: eventID, EventName: eventName, RefNumber: refNumber, StatusLabel: statusLabel,
			ClientName: clientName, AttendeeCount: attendeeCount, Date: date,
			StartTime: trimTime(start), EndTime: trimTime(end), Label: label, Status: status, SpaceID: spaceID,
		})
	}

	// Whole-day events with space_id but no event_slots rows
	rows2, err := db.Query(ctx, fmt.Sprintf(`
		SELECT e.space_id, COALESCE(s.name, ''), e.start_date::date::text, e.end_date::date::text,
		       e.id, e.name, e.status,
		       COALESCE(e.ref_number, ''), COALESCE(e.status_label, ''),
		       COALESCE(e.client_name, ''), COALESCE(e.attendee_count, 0)
		FROM events e
		LEFT JOIN spaces s ON s.id = e.space_id
		WHERE e.space_id IS NOT NULL
		  AND e.status IN (%s)
		  AND NOT EXISTS (SELECT 1 FROM event_slots es WHERE es.event_id = e.id)
		  AND e.start_date::date <= $2::date
		  AND COALESCE(e.end_date, e.start_date)::date >= $1::date
		ORDER BY e.space_id, e.start_date`, statusInClause()), fromStr, toStr)
	if err == nil {
		defer rows2.Close()
		for rows2.Next() {
			var spaceID, eventID, attendeeCount int
			var spaceName, startD, endD, eventName, status string
			var refNumber, statusLabel, clientName string
			if rows2.Scan(&spaceID, &spaceName, &startD, &endD, &eventID, &eventName, &status,
				&refNumber, &statusLabel, &clientName, &attendeeCount) != nil {
				continue
			}
			if bySpace[spaceID] == nil {
				bySpace[spaceID] = &SpaceOccupancy{SpaceID: spaceID, SpaceName: spaceName, Blocks: []OccupancyBlock{}}
			}
			d, _ := time.Parse("2006-01-02", startD)
			end, _ := time.Parse("2006-01-02", endD)
			if end.IsZero() {
				end = d
			}
			for !d.After(end) {
				ds := d.Format("2006-01-02")
				if ds >= fromStr && ds <= toStr {
					bySpace[spaceID].Blocks = append(bySpace[spaceID].Blocks, OccupancyBlock{
						EventID: eventID, EventName: eventName, RefNumber: refNumber, StatusLabel: statusLabel,
						ClientName: clientName, AttendeeCount: attendeeCount, Date: ds,
						StartTime: "09:00", EndTime: "18:00", Label: "All day", Status: status, SpaceID: spaceID,
					})
				}
				d = d.AddDate(0, 0, 1)
			}
		}
	}

	out := make([]SpaceOccupancy, 0, len(bySpace))
	for _, so := range bySpace {
		out = append(out, *so)
	}
	return out, nil
}

// SpaceConflicts finds per-space double-bookings in a date range.
func SpaceConflicts(ctx context.Context, db *pgxpool.Pool, from, to time.Time) ([]Conflict, error) {
	grid, err := OccupancyGrid(ctx, db, from, to)
	if err != nil {
		return nil, err
	}

	var conflicts []Conflict
	seen := map[string]bool{}

	for _, sp := range grid {
		// Group blocks by date
		byDate := map[string][]OccupancyBlock{}
		for _, b := range sp.Blocks {
			byDate[b.Date] = append(byDate[b.Date], b)
		}
		for date, blocks := range byDate {
			for i := 0; i < len(blocks); i++ {
				for j := i + 1; j < len(blocks); j++ {
					a, b := blocks[i], blocks[j]
					if a.EventID == b.EventID {
						continue
					}
					if !timesOverlap(a.StartTime, a.EndTime, b.StartTime, b.EndTime) {
						continue
					}
					key := fmt.Sprintf("%d-%s-%d-%d", sp.SpaceID, date, a.EventID, b.EventID)
					if seen[key] {
						continue
					}
					seen[key] = true
					conflicts = append(conflicts, Conflict{
						SpaceID: sp.SpaceID, SpaceName: sp.SpaceName, Date: date,
						EventIDs: []int{a.EventID, b.EventID}, EventNames: []string{a.EventName, b.EventName},
						SlotLabel: a.Label,
					})
				}
			}
		}
	}
	if conflicts == nil {
		conflicts = []Conflict{}
	}
	return conflicts, nil
}

// CheckSpaceFree returns false if proposed slots conflict with existing bookings.
func CheckSpaceFree(ctx context.Context, db *pgxpool.Pool, spaceID, excludeEventID int, slots []models.EventSlot) (bool, []Conflict) {
	if spaceID == 0 || len(slots) == 0 {
		return true, nil
	}

	var conflicts []Conflict
	for _, sl := range slots {
		if sl.Date == "" || sl.StartTime == "" || sl.EndTime == "" {
			continue
		}
		start := trimTime(sl.StartTime)
		end := trimTime(sl.EndTime)

		rows, err := db.Query(ctx, fmt.Sprintf(`
			SELECT e.id, e.name, es.start_time::text, es.end_time::text, COALESCE(es.label, ''), COALESCE(s.name, '')
			FROM event_slots es
			JOIN events e ON e.id = es.event_id
			LEFT JOIN spaces s ON s.id = es.space_id
			WHERE es.space_id = $1 AND es.slot_date = $2::date
			  AND e.id != $3
			  AND e.status IN (%s)`, statusInClause()), spaceID, sl.Date, excludeEventID)
		if err != nil {
			continue
		}
		for rows.Next() {
			var eventID int
			var eventName, existStart, existEnd, label, spaceName string
			if rows.Scan(&eventID, &eventName, &existStart, &existEnd, &label, &spaceName) != nil {
				continue
			}
			if timesOverlap(start, end, trimTime(existStart), trimTime(existEnd)) {
				conflicts = append(conflicts, Conflict{
					SpaceID: spaceID, SpaceName: spaceName, Date: sl.Date,
					EventIDs: []int{eventID}, EventNames: []string{eventName}, SlotLabel: label,
				})
			}
		}
		rows.Close()

		// Whole-day events on this space/date without slot rows
		var cnt int
		_ = db.QueryRow(ctx, fmt.Sprintf(`
			SELECT COUNT(*) FROM events e
			WHERE e.space_id = $1 AND e.id != $2
			  AND e.status IN (%s)
			  AND NOT EXISTS (SELECT 1 FROM event_slots es WHERE es.event_id = e.id)
			  AND e.start_date::date <= $3::date
			  AND COALESCE(e.end_date, e.start_date)::date >= $3::date`, statusInClause()),
			spaceID, excludeEventID, sl.Date).Scan(&cnt)
		if cnt > 0 {
			conflicts = append(conflicts, Conflict{
				SpaceID: spaceID, Date: sl.Date,
				EventNames: []string{"Existing whole-day booking"},
			})
		}
	}

	return len(conflicts) == 0, conflicts
}

// SpaceHasConflictOnDates checks if a space has any booking on given dates (for wizard UI).
func SpaceHasConflictOnDates(ctx context.Context, db *pgxpool.Pool, spaceID, excludeEventID int, dates []string) bool {
	for _, d := range dates {
		var cnt int
		_ = db.QueryRow(ctx, fmt.Sprintf(`
			SELECT COUNT(DISTINCT e.id) FROM events e
			LEFT JOIN event_slots es ON es.event_id = e.id AND es.space_id = $1 AND es.slot_date = $2::date
			WHERE e.id != $3 AND e.status IN (%s)
			  AND (
			    (es.id IS NOT NULL)
			    OR (e.space_id = $1 AND NOT EXISTS (SELECT 1 FROM event_slots es2 WHERE es2.event_id = e.id)
			        AND e.start_date::date <= $2::date AND COALESCE(e.end_date, e.start_date)::date >= $2::date)
			  )`, statusInClause()), spaceID, d, excludeEventID).Scan(&cnt)
		if cnt > 0 {
			return true
		}
	}
	return false
}

// FullyBookedSpaceIDsForDate returns space IDs with no remaining slots on the given date.
func FullyBookedSpaceIDsForDate(ctx context.Context, db *pgxpool.Pool, dateStr string) ([]int, error) {
	day, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, err
	}
	dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.AddDate(0, 0, 1).Add(-time.Second)

	rows, err := db.Query(ctx, fmt.Sprintf(`
		WITH slot_counts AS (
			SELECT space_id, COUNT(*) AS total FROM space_slots GROUP BY space_id
		),
		taken_counts AS (
			SELECT es.space_id, COUNT(DISTINCT es.label) AS taken
			FROM event_slots es JOIN events e ON e.id = es.event_id
			WHERE e.status IN (%s) AND es.slot_date = $1::date
			GROUP BY es.space_id
		),
		wholeday AS (
			SELECT DISTINCT e.space_id FROM events e
			WHERE e.space_id IS NOT NULL AND e.status IN (%s)
			  AND e.start_date <= $3 AND e.end_date >= $2
			  AND NOT EXISTS (SELECT 1 FROM event_slots es2 WHERE es2.event_id = e.id)
		)
		SELECT sc.space_id FROM slot_counts sc
		LEFT JOIN taken_counts tc ON tc.space_id = sc.space_id
		WHERE COALESCE(tc.taken, 0) >= sc.total
		UNION
		SELECT space_id FROM wholeday WHERE space_id IS NOT NULL`, statusInClause(), statusInClause()),
		dateStr, dayStart, dayEnd)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int
	for rows.Next() {
		var sid int
		if rows.Scan(&sid) == nil {
			ids = append(ids, sid)
		}
	}
	return ids, nil
}

// FullyBookedDatesForSpace returns dates in [from, to] when the space has no free slots.
func FullyBookedDatesForSpace(ctx context.Context, db *pgxpool.Pool, spaceID int, from, to time.Time) ([]string, error) {
	fromStr := from.Format("2006-01-02")
	toStr := to.Format("2006-01-02")

	var slotTotal int
	_ = db.QueryRow(ctx, `SELECT COUNT(*) FROM space_slots WHERE space_id = $1`, spaceID).Scan(&slotTotal)

	booked := map[string]bool{}

	if slotTotal > 0 {
		rows, err := db.Query(ctx, fmt.Sprintf(`
			SELECT es.slot_date::text, COUNT(DISTINCT es.label) AS taken
			FROM event_slots es
			JOIN events e ON e.id = es.event_id
			WHERE es.space_id = $1 AND es.slot_date >= $2::date AND es.slot_date <= $3::date
			  AND e.status IN (%s)
			GROUP BY es.slot_date`, statusInClause()), spaceID, fromStr, toStr)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var d string
			var taken int
			if rows.Scan(&d, &taken) == nil && taken >= slotTotal {
				booked[d] = true
			}
		}
		rows.Close()
	}

	legacyRows, err := db.Query(ctx, fmt.Sprintf(`
		SELECT DISTINCT d::text FROM generate_series($2::date, $3::date, '1 day'::interval) d
		WHERE EXISTS (
			SELECT 1 FROM events e
			WHERE e.space_id = $1 AND e.status IN (%s)
			  AND NOT EXISTS (SELECT 1 FROM event_slots es WHERE es.event_id = e.id)
			  AND e.start_date::date <= d::date
			  AND COALESCE(e.end_date, e.start_date)::date >= d::date
		)`, statusInClause()), spaceID, fromStr, toStr)
	if err == nil {
		for legacyRows.Next() {
			var d string
			if legacyRows.Scan(&d) == nil {
				booked[d] = true
			}
		}
		legacyRows.Close()
	}

	dates := make([]string, 0, len(booked))
	for d := range booked {
		dates = append(dates, d)
	}
	return dates, nil
}

// CalendarData builds the combined slot calendar payload for the admin UI.
func CalendarData(ctx context.Context, db *pgxpool.Pool, from, to time.Time) (*CalendarPayload, error) {
	fromStr := from.Format("2006-01-02")
	toStr := to.Format("2006-01-02")

	grid, err := OccupancyGrid(ctx, db, from, to)
	if err != nil {
		return nil, err
	}

	var blocks []OccupancyBlock
	for _, sp := range grid {
		if sp.SpaceID == 0 {
			continue
		}
		blocks = append(blocks, sp.Blocks...)
	}

	// Spaces with slot definitions (grouped by floor in response)
	spaceRows, err := db.Query(ctx, `
		SELECT s.id, s.name, s.capacity, s.floor, COALESCE(s.floor_id, 0),
		       COALESCE(f.name, 'Floor ' || s.floor::text),
		       COALESCE(f.level, s.floor),
		       COALESCE(f.display_order, s.floor * 100)
		FROM spaces s
		LEFT JOIN floors f ON f.id = s.floor_id
		WHERE s.status = 'available' OR EXISTS (
			SELECT 1 FROM event_slots es
			JOIN events e ON e.id = es.event_id
			WHERE es.space_id = s.id AND es.slot_date >= $1::date AND es.slot_date <= $2::date
			  AND e.status IN ('draft','pending','review','confirmed','in_progress')
		)
		ORDER BY COALESCE(f.display_order, s.floor * 100), COALESCE(f.level, s.floor), s.name`, fromStr, toStr)
	if err != nil {
		return nil, err
	}
	defer spaceRows.Close()

	var spaces []CalendarSpace
	floorMap := map[int]*CalendarFloor{}
	floorOrder := []int{}

	for spaceRows.Next() {
		var cs CalendarSpace
		var level, displayOrder int
		if spaceRows.Scan(&cs.SpaceID, &cs.SpaceName, &cs.Capacity, &cs.Floor, &cs.FloorID,
			&cs.FloorName, &level, &displayOrder) != nil {
			continue
		}
		slotRows, err := db.Query(ctx, `
			SELECT label, TO_CHAR(start_time,'HH24:MI'), TO_CHAR(end_time,'HH24:MI')
			FROM space_slots WHERE space_id = $1 ORDER BY display_order, start_time`, cs.SpaceID)
		if err == nil {
			for slotRows.Next() {
				var sl CalendarSlot
				if slotRows.Scan(&sl.Label, &sl.StartTime, &sl.EndTime) == nil {
					cs.Slots = append(cs.Slots, sl)
				}
			}
			slotRows.Close()
		}
		if len(cs.Slots) == 0 {
			cs.Slots = []CalendarSlot{{Label: "All day", StartTime: "09:00", EndTime: "18:00"}}
		}
		spaces = append(spaces, cs)

		fid := cs.FloorID
		if fid == 0 {
			fid = -cs.Floor - 1000
		}
		if floorMap[fid] == nil {
			floorMap[fid] = &CalendarFloor{
				FloorID: fid, FloorName: cs.FloorName, Level: level, Spaces: []CalendarSpace{},
			}
			floorOrder = append(floorOrder, fid)
		}
		floorMap[fid].Spaces = append(floorMap[fid].Spaces, cs)
	}
	if spaces == nil {
		spaces = []CalendarSpace{}
	}

	floors := make([]CalendarFloor, 0, len(floorOrder))
	for _, fid := range floorOrder {
		if fl := floorMap[fid]; fl != nil {
			floors = append(floors, *fl)
		}
	}
	if floors == nil {
		floors = []CalendarFloor{}
	}

	// Unassigned: events with slots in range but no space_id
	unassignedRows, err := db.Query(ctx, fmt.Sprintf(`
		SELECT e.id, e.name, COALESCE(e.ref_number,''), COALESCE(e.client_name,''),
		       es.slot_date::text, es.start_time::text, es.end_time::text, COALESCE(es.label,''),
		       e.status, COALESCE(e.status_label,''), COALESCE(e.attendee_count, 0)
		FROM event_slots es
		JOIN events e ON e.id = es.event_id
		WHERE e.space_id IS NULL
		  AND es.slot_date >= $1::date AND es.slot_date <= $2::date
		  AND e.status IN (%s)
		ORDER BY es.slot_date, es.start_time`, statusInClause()), fromStr, toStr)
	if err != nil {
		return nil, err
	}
	defer unassignedRows.Close()

	var unassigned []UnassignedBlock
	for unassignedRows.Next() {
		var u UnassignedBlock
		var start, end string
		if unassignedRows.Scan(&u.EventID, &u.EventName, &u.RefNumber, &u.ClientName,
			&u.Date, &start, &end, &u.Label, &u.Status, &u.StatusLabel, &u.AttendeeCount) == nil {
			u.StartTime = trimTime(start)
			u.EndTime = trimTime(end)
			unassigned = append(unassigned, u)
		}
	}
	if unassigned == nil {
		unassigned = []UnassignedBlock{}
	}
	if blocks == nil {
		blocks = []OccupancyBlock{}
	}

	return &CalendarPayload{Floors: floors, Spaces: spaces, Blocks: blocks, Unassigned: unassigned}, nil
}
