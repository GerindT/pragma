package inventory

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func statusInClause() string {
	return "'draft','pending','review','confirmed','in_progress'"
}

// ReservedQuantity returns total units reserved for active events.
func ReservedQuantity(ctx context.Context, db *pgxpool.Pool, assetID, excludeEventID int) (int, error) {
	var total int
	err := db.QueryRow(ctx, fmt.Sprintf(`
		SELECT COALESCE(SUM(COALESCE(ea.quantity_reserved, ea.quantity, 0)), 0)::int
		FROM event_assets ea
		JOIN events e ON e.id = ea.event_id
		WHERE ea.asset_id = $1 AND e.id != $2
		  AND ea.status IN ('approved','reserved')
		  AND e.status IN (%s)`, statusInClause()), assetID, excludeEventID).Scan(&total)
	return total, err
}

// FreeQuantity returns how many units can still be reserved.
func FreeQuantity(ctx context.Context, db *pgxpool.Pool, assetID, excludeEventID int) (quantity, free int, err error) {
	err = db.QueryRow(ctx, `SELECT quantity FROM assets WHERE id = $1`, assetID).Scan(&quantity)
	if err != nil {
		return 0, 0, err
	}
	reserved, err := ReservedQuantity(ctx, db, assetID, excludeEventID)
	if err != nil {
		return quantity, 0, err
	}
	free = quantity - reserved
	if free < 0 {
		free = 0
	}
	return quantity, free, nil
}

// RecalculateAvailable syncs assets.available from quantity minus active reservations.
func RecalculateAvailable(ctx context.Context, db *pgxpool.Pool, assetID int) (int, error) {
	_, free, err := FreeQuantity(ctx, db, assetID, 0)
	if err != nil {
		return 0, err
	}
	_, err = db.Exec(ctx, `UPDATE assets SET available = $1, updated_at = NOW() WHERE id = $2`, free, assetID)
	return free, err
}

// RecordMovement inserts an asset_movements row.
func RecordMovement(ctx context.Context, db *pgxpool.Pool, assetID int, fromLoc, toLoc, movedBy, reason string, eventID *int) error {
	_, err := db.Exec(ctx,
		`INSERT INTO asset_movements (asset_id, from_location, to_location, moved_by, reason, event_id)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		assetID, fromLoc, toLoc, movedBy, reason, eventID)
	return err
}

// ReleaseEventAssets removes reservations for an event and recalculates affected assets.
func ReleaseEventAssets(ctx context.Context, db *pgxpool.Pool, eventID int, reason string) error {
	rows, err := db.Query(ctx,
		`SELECT ea.asset_id, COALESCE(ea.quantity_reserved, ea.quantity, 1), COALESCE(a.name, '')
		 FROM event_assets ea JOIN assets a ON a.id = ea.asset_id WHERE ea.event_id = $1`, eventID)
	if err != nil {
		return err
	}
	defer rows.Close()

	var assetIDs []int
	for rows.Next() {
		var assetID, qty int
		var name string
		if rows.Scan(&assetID, &qty, &name) != nil {
			continue
		}
		assetIDs = append(assetIDs, assetID)
		eid := eventID
		_ = RecordMovement(ctx, db, assetID, "Event floor", "Storage", "system", reason, &eid)
	}

	_, err = db.Exec(ctx, `DELETE FROM event_assets WHERE event_id = $1`, eventID)
	if err != nil {
		return err
	}

	for _, aid := range assetIDs {
		_, _ = RecalculateAvailable(ctx, db, aid)
	}
	return nil
}
