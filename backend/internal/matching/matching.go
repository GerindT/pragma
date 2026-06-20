package matching

import (
	"context"
	"math"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SpaceMatch is a scored space recommendation.
type SpaceMatch struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Capacity  int     `json:"capacity"`
	Floor     int     `json:"floor"`
	Status    string  `json:"status"`
	Available bool    `json:"available"`
	Score     float64 `json:"score"`
	Reason    string  `json:"reason"`
}

// ScoreSpaces ranks spaces for an event request.
func ScoreSpaces(ctx context.Context, db *pgxpool.Pool, attendees int, avRequired, cateringRequired bool, bookedSpaceIDs map[int]bool) ([]SpaceMatch, error) {
	rows, err := db.Query(ctx,
		`SELECT id, name, capacity, floor, status FROM spaces WHERE status = 'available' ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []SpaceMatch
	for rows.Next() {
		var m SpaceMatch
		if rows.Scan(&m.ID, &m.Name, &m.Capacity, &m.Floor, &m.Status) != nil {
			continue
		}
		m.Available = !bookedSpaceIDs[m.ID]
		if m.Capacity < attendees {
			m.Score = 0
			m.Reason = "Insufficient capacity"
			matches = append(matches, m)
			continue
		}
		if !m.Available {
			m.Score = 0
			m.Reason = "Fully booked on date"
			matches = append(matches, m)
			continue
		}

		capScore := 100.0 - math.Min(50, math.Abs(float64(m.Capacity-attendees))*2)
		floorScore := 10.0
		if m.Floor == 0 {
			floorScore = 15
		}
		amenityScore := 0.0
		if avRequired || cateringRequired {
			amenityScore = 10
		}
		m.Score = capScore + floorScore + amenityScore
		switch {
		case m.Capacity >= attendees && m.Capacity <= attendees*3/2:
			m.Reason = "Best capacity fit"
		case m.Capacity >= attendees:
			m.Reason = "Adequate capacity"
		default:
			m.Reason = "Available"
		}
		matches = append(matches, m)
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Score != matches[j].Score {
			return matches[i].Score > matches[j].Score
		}
		return matches[i].Capacity < matches[j].Capacity
	})
	return matches, nil
}
