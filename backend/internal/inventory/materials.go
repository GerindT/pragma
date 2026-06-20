package inventory

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// MaterialsSummary aggregates approval state for an event's material lines.
type MaterialsSummary struct {
	Pending       int  `json:"pending"`
	Approved      int  `json:"approved"`
	Rejected      int  `json:"rejected"`
	Total         int  `json:"total"`
	AllApproved   bool `json:"all_approved"`
	MaterialsStatus string `json:"materials_status"`
}

const (
	MaterialsNone    = "none"
	MaterialsPending = "pending"
	MaterialsApproved = "approved"
	MaterialsRejected = "rejected"
)

// assetNameByKeyword resolves asset id by partial name match.
func assetIDByName(ctx context.Context, db *pgxpool.Pool, keyword string) (int, error) {
	var id int
	err := db.QueryRow(ctx,
		`SELECT id FROM assets WHERE LOWER(name) LIKE $1 AND status != 'unavailable' ORDER BY id LIMIT 1`,
		"%"+strings.ToLower(keyword)+"%").Scan(&id)
	return id, err
}

// ProposeEventMaterials inserts estimated material lines with pending_approval status.
func ProposeEventMaterials(ctx context.Context, db *pgxpool.Pool, eventID, attendees int, catering, avRequired bool, reservedBy string) error {
	if eventID == 0 {
		return fmt.Errorf("invalid event id")
	}

	type proposal struct {
		keyword string
		qty     int
	}
	var items []proposal

	if catering && attendees > 0 {
		items = append(items, proposal{"chair", attendees})
		tables := (attendees + 5) / 6
		if tables < 1 {
			tables = 1
		}
		items = append(items, proposal{"table", tables})
	}
	if avRequired {
		items = append(items,
			proposal{"microphone", 2},
			proposal{"screen", 1},
			proposal{"projector", 1},
		)
	}

	if len(items) == 0 {
		_ = SyncMaterialsStatus(ctx, db, eventID)
		return nil
	}

	for _, p := range items {
		assetID, err := assetIDByName(ctx, db, p.keyword)
		if err != nil {
			continue
		}
		_, _ = db.Exec(ctx,
			`INSERT INTO event_assets (event_id, asset_id, quantity, quantity_reserved, reserved_by, status)
			 VALUES ($1,$2,$3,$3,$4,'pending_approval')
			 ON CONFLICT (event_id, asset_id) DO UPDATE SET
			   quantity = EXCLUDED.quantity, quantity_reserved = EXCLUDED.quantity_reserved,
			   status = CASE WHEN event_assets.status IN ('approved','reserved') THEN event_assets.status ELSE 'pending_approval' END`,
			eventID, assetID, p.qty, reservedBy)
	}

	return SyncMaterialsStatus(ctx, db, eventID)
}

// MaterialsSummaryForEvent returns approval counts for an event.
func MaterialsSummaryForEvent(ctx context.Context, db *pgxpool.Pool, eventID int) (MaterialsSummary, error) {
	var s MaterialsSummary
	rows, err := db.Query(ctx,
		`SELECT COALESCE(status,'pending_approval'), COUNT(*) FROM event_assets WHERE event_id = $1 GROUP BY status`, eventID)
	if err != nil {
		return s, err
	}
	defer rows.Close()

	for rows.Next() {
		var status string
		var cnt int
		if rows.Scan(&status, &cnt) != nil {
			continue
		}
		s.Total += cnt
		switch status {
		case "approved", "reserved":
			s.Approved += cnt
		case "rejected":
			s.Rejected += cnt
		default:
			s.Pending += cnt
		}
	}

	_ = db.QueryRow(ctx, `SELECT COALESCE(materials_status,'none') FROM events WHERE id = $1`, eventID).Scan(&s.MaterialsStatus)

	if s.Total == 0 {
		s.AllApproved = true
		s.MaterialsStatus = MaterialsNone
	} else {
		s.AllApproved = s.Pending == 0 && s.Rejected == 0 && s.Approved == s.Total
	}
	return s, nil
}

// AllMaterialsApproved returns true when every line is approved or reserved.
func AllMaterialsApproved(ctx context.Context, db *pgxpool.Pool, eventID int) (bool, error) {
	s, err := MaterialsSummaryForEvent(ctx, db, eventID)
	if err != nil {
		return false, err
	}
	return s.AllApproved, nil
}

// SyncMaterialsStatus updates events.materials_status from event_assets aggregate.
func SyncMaterialsStatus(ctx context.Context, db *pgxpool.Pool, eventID int) error {
	s, err := MaterialsSummaryForEvent(ctx, db, eventID)
	if err != nil {
		return err
	}
	status := MaterialsNone
	if s.Total > 0 {
		switch {
		case s.Rejected > 0:
			status = MaterialsRejected
		case s.AllApproved:
			status = MaterialsApproved
		default:
			status = MaterialsPending
		}
	}
	_, err = db.Exec(ctx, `UPDATE events SET materials_status = $1, updated_at = NOW() WHERE id = $2`, status, eventID)
	return err
}

// ApproveMaterials marks lines approved and recalculates stock.
func ApproveMaterials(ctx context.Context, db *pgxpool.Pool, eventID int, assetIDs []int, approvedBy, eventName string) error {
	query := `UPDATE event_assets SET status = 'approved' WHERE event_id = $1 AND status IN ('pending_approval','rejected')`
	args := []interface{}{eventID}
	if len(assetIDs) > 0 {
		query += ` AND asset_id = ANY($2)`
		args = append(args, assetIDs)
	}

	tag, err := db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 && len(assetIDs) > 0 {
		return fmt.Errorf("no pending materials to approve")
	}

	rows, _ := db.Query(ctx,
		`SELECT asset_id FROM event_assets WHERE event_id = $1 AND status = 'approved'`, eventID)
	if rows != nil {
		defer rows.Close()
		eid := eventID
		for rows.Next() {
			var aid int
			if rows.Scan(&aid) == nil {
				_ = RecordMovement(ctx, db, aid, "Storage", "Approved pool", approvedBy,
					fmt.Sprintf("Approved for %s", eventName), &eid)
				_, _ = RecalculateAvailable(ctx, db, aid)
			}
		}
	}

	if err := SyncMaterialsStatus(ctx, db, eventID); err != nil {
		return err
	}

	all, _ := AllMaterialsApproved(ctx, db, eventID)
	if all {
		_, _ = db.Exec(ctx,
			`UPDATE events SET status_label = 'Materials Approved', materials_status = 'approved', updated_at = NOW() WHERE id = $1`, eventID)
	}
	return nil
}

// RejectMaterials marks lines rejected.
func RejectMaterials(ctx context.Context, db *pgxpool.Pool, eventID int, assetIDs []int, reason string) error {
	query := `UPDATE event_assets SET status = 'rejected', notes = COALESCE(NULLIF($2,''), notes) WHERE event_id = $1 AND status = 'pending_approval'`
	args := []interface{}{eventID, reason}
	if len(assetIDs) > 0 {
		query = `UPDATE event_assets SET status = 'rejected', notes = COALESCE(NULLIF($2,''), notes) WHERE event_id = $1 AND asset_id = ANY($3) AND status IN ('pending_approval','approved')`
		args = append(args, assetIDs)
	}
	_, err := db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	return SyncMaterialsStatus(ctx, db, eventID)
}

// PromoteToReservedOnConfirm upgrades approved lines to reserved when event is confirmed.
func PromoteToReservedOnConfirm(ctx context.Context, db *pgxpool.Pool, eventID int) error {
	_, err := db.Exec(ctx,
		`UPDATE event_assets SET status = 'reserved' WHERE event_id = $1 AND status = 'approved'`, eventID)
	return err
}
