package db

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SpaceConflictInfo represents a single conflicting event on a space.
type SpaceConflictInfo struct {
	EventID      int       `json:"event_id"`
	EventName    string    `json:"event_name"`
	StartDate    time.Time `json:"start_date"`
	EndDate      time.Time `json:"end_date"`
	StatusLabel  string    `json:"status_label"`
}

// DetectSpaceConflicts checks whether a space has conflicting bookings in a date range.
// Returns empty slice (not nil) if no conflicts are found.
func DetectSpaceConflicts(db *pgxpool.Pool, ctx context.Context, spaceID int, startDate, endDate time.Time, excludeEventID int) ([]gin.H, error) {
	rows, err := db.Query(ctx,
		`SELECT e.id, e.name, e.start_date, e.end_date, COALESCE(e.status_label, '')
		 FROM events e
		 WHERE e.space_id = $1 AND e.id != $2
		   AND e.status IN ('draft','pending','review','confirmed','in_progress')
		   AND (e.start_date <= $4::timestamptz AND e.end_date >= $3::timestamptz)`,
		spaceID, excludeEventID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	conflicts := make([]gin.H, 0)
	for rows.Next() {
		var id int
		var name, statusLabel string
		var sd, ed time.Time
		if err := rows.Scan(&id, &name, &sd, &ed, &statusLabel); err != nil {
			continue
		}
		conflicts = append(conflicts, gin.H{
			"event_id":     id,
			"event_name":   name,
			"start_date":   sd,
			"end_date":     ed,
			"status_label": statusLabel,
		})
	}
	return conflicts, nil
}

// DetectAssetConflicts checks if an asset has enough availability for a requested quantity
// across events that overlap a date range. Returns (hasConflict, message, error).
func DetectAssetConflicts(db *pgxpool.Pool, ctx context.Context, assetID int, startDate, endDate time.Time, quantityNeeded int, excludeEventID int) (bool, string, error) {
	var totalReserved int
	err := db.QueryRow(ctx,
		`SELECT COALESCE(SUM(ea.quantity_reserved), 0)::int
		 FROM event_assets ea
		 JOIN events e ON e.id = ea.event_id
		 WHERE ea.asset_id = $1 AND e.id != $2
		   AND e.status_label NOT IN ('Cancelled','Draft')
		   AND (e.start_date <= $4::timestamptz AND e.end_date >= $3::timestamptz)`,
		assetID, excludeEventID, startDate, endDate).Scan(&totalReserved)
	if err != nil {
		return false, "", err
	}

	var totalAvailable int
	err = db.QueryRow(ctx,
		`SELECT COALESCE(available, 0) FROM assets WHERE id = $1`, assetID).Scan(&totalAvailable)
	if err != nil {
		return false, "asset not found", err
	}

	if totalReserved+quantityNeeded > totalAvailable+totalReserved {
		// actual check: available - totalReserved < quantityNeeded
		if totalAvailable-totalReserved < quantityNeeded {
			return true, "insufficient asset availability", nil
		}
	}
	return false, "", nil
}
