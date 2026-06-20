package inventory

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/availability"
)

func normalizeSlotLabel(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "full day", "all day", "all-day":
		return "Full Day"
	default:
		if s == "" {
			return "Full Day"
		}
		return strings.TrimSpace(s)
	}
}

func eachDayInRange(from, to time.Time) []string {
	days := []string{}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		days = append(days, d.Format("2006-01-02"))
	}
	return days
}

const (
	DeploymentDeployed        = "deployed"
	DeploymentReturned        = "returned"
	DeploymentReturnedPartial = "returned_partial"
)

// ReturnRequest is one deployment return line.
type ReturnRequest struct {
	DeploymentID int
	Quantity     int // 0 = return full deployed quantity
	Note         string
}

// Deployment is a material checkout to a space/slot.
type Deployment struct {
	ID          int     `json:"id"`
	EventID     int     `json:"event_id"`
	AssetID     int     `json:"asset_id"`
	AssetName   string  `json:"asset_name"`
	SpaceID     int     `json:"space_id"`
	SpaceName   string  `json:"space_name"`
	SlotDate    string  `json:"slot_date"`
	SlotLabel   string  `json:"slot_label"`
	Quantity    int     `json:"quantity"`
	Status      string  `json:"status"`
	DeployedAt  string  `json:"deployed_at"`
	DeployedBy  string  `json:"deployed_by"`
	ReturnedAt       *string `json:"returned_at,omitempty"`
	ReturnedBy       string  `json:"returned_by,omitempty"`
	ReturnedQuantity *int    `json:"returned_quantity,omitempty"`
	ReturnNote       string  `json:"return_note,omitempty"`
	MissingQuantity  int     `json:"missing_quantity,omitempty"`
	EventName   string  `json:"event_name,omitempty"`
	RefNumber   string  `json:"ref_number,omitempty"`
	EventStatus string  `json:"event_status,omitempty"`
}

// DeployRequest is input for creating a deployment.
type DeployRequest struct {
	AssetID   int
	SpaceID   int
	SlotDate  string
	SlotLabel string
	Quantity  int
}

func spaceLocation(spaceID int, spaceName, date, label string) string {
	if spaceName != "" {
		return fmt.Sprintf("Space:%s/%s/%s", spaceName, date, label)
	}
	return fmt.Sprintf("Space:%d/%s/%s", spaceID, date, label)
}

// deployedQtyForEventAsset returns total currently deployed (not returned) for an event+asset.
func deployedQtyForEventAsset(ctx context.Context, db *pgxpool.Pool, eventID, assetID int) (int, error) {
	var total int
	err := db.QueryRow(ctx,
		`SELECT COALESCE(SUM(quantity),0)::int FROM event_asset_deployments
		 WHERE event_id=$1 AND asset_id=$2 AND status='deployed'`, eventID, assetID).Scan(&total)
	return total, err
}

// approvedQtyForEventAsset returns approved/reserved quantity budget for the line.
func approvedQtyForEventAsset(ctx context.Context, db *pgxpool.Pool, eventID, assetID int) (int, error) {
	var qty int
	err := db.QueryRow(ctx,
		`SELECT COALESCE(quantity_reserved, quantity, 0) FROM event_assets
		 WHERE event_id=$1 AND asset_id=$2 AND status IN ('approved','reserved')`, eventID, assetID).Scan(&qty)
	return qty, err
}

// CreateDeployment checks out materials to a space/slot.
func CreateDeployment(ctx context.Context, db *pgxpool.Pool, eventID int, req DeployRequest, deployedBy string) (*Deployment, error) {
	if req.Quantity <= 0 {
		return nil, fmt.Errorf("quantity must be positive")
	}
	if req.SpaceID == 0 {
		return nil, fmt.Errorf("space_id required")
	}
	if req.SlotDate == "" {
		return nil, fmt.Errorf("slot_date required")
	}
	if req.SlotLabel == "" {
		req.SlotLabel = "Full Day"
	}
	req.SlotLabel = normalizeSlotLabel(req.SlotLabel)

	budget, err := approvedQtyForEventAsset(ctx, db, eventID, req.AssetID)
	if err != nil || budget == 0 {
		return nil, fmt.Errorf("asset not approved for this event")
	}
	already, err := deployedQtyForEventAsset(ctx, db, eventID, req.AssetID)
	if err != nil {
		return nil, err
	}
	if already+req.Quantity > budget {
		return nil, fmt.Errorf("deployment exceeds approved quantity (%d deployed, %d approved)", already, budget)
	}

	var spaceName string
	_ = db.QueryRow(ctx, `SELECT COALESCE(name,'') FROM spaces WHERE id=$1`, req.SpaceID).Scan(&spaceName)

	var id int
	err = db.QueryRow(ctx,
		`INSERT INTO event_asset_deployments
		 (event_id, asset_id, space_id, slot_date, slot_label, quantity, deployed_by)
		 VALUES ($1,$2,$3,$4::date,$5,$6,$7) RETURNING id`,
		eventID, req.AssetID, req.SpaceID, req.SlotDate, req.SlotLabel, req.Quantity, deployedBy).Scan(&id)
	if err != nil {
		return nil, err
	}

	eid := eventID
	loc := spaceLocation(req.SpaceID, spaceName, req.SlotDate, req.SlotLabel)
	_ = RecordMovement(ctx, db, req.AssetID, "Storage", loc, deployedBy,
		fmt.Sprintf("Deployed for event %d", eventID), &eid)

	d, err := GetDeployment(ctx, db, id)
	return d, err
}

// GetDeployment loads one deployment row.
func GetDeployment(ctx context.Context, db *pgxpool.Pool, id int) (*Deployment, error) {
	var d Deployment
	var depAt time.Time
	var retAt *time.Time
	err := db.QueryRow(ctx, `
		SELECT d.id, d.event_id, d.asset_id, COALESCE(a.name,''), d.space_id, COALESCE(s.name,''),
		       d.slot_date::text, d.slot_label, d.quantity, d.status,
		       d.deployed_at, COALESCE(d.deployed_by,''),
		       d.returned_at, COALESCE(d.returned_by,''),
		       d.returned_quantity, COALESCE(d.return_note,''),
		       COALESCE(e.name,''), COALESCE(e.ref_number,''), COALESCE(e.status,'')
		FROM event_asset_deployments d
		JOIN assets a ON a.id = d.asset_id
		JOIN spaces s ON s.id = d.space_id
		JOIN events e ON e.id = d.event_id
		WHERE d.id=$1`, id).Scan(
		&d.ID, &d.EventID, &d.AssetID, &d.AssetName, &d.SpaceID, &d.SpaceName,
		&d.SlotDate, &d.SlotLabel, &d.Quantity, &d.Status,
		&depAt, &d.DeployedBy, &retAt, &d.ReturnedBy,
		&d.ReturnedQuantity, &d.ReturnNote,
		&d.EventName, &d.RefNumber, &d.EventStatus,
	)
	if err != nil {
		return nil, err
	}
	d.DeployedAt = depAt.Format(time.RFC3339)
	if retAt != nil {
		s := retAt.Format(time.RFC3339)
		d.ReturnedAt = &s
	}
	finalizeDeployment(&d)
	return &d, nil
}

// ListDeploymentsForEvent returns all deployments for an event.
func ListDeploymentsForEvent(ctx context.Context, db *pgxpool.Pool, eventID int) ([]Deployment, error) {
	rows, err := db.Query(ctx, `
		SELECT d.id, d.event_id, d.asset_id, COALESCE(a.name,''), d.space_id, COALESCE(s.name,''),
		       d.slot_date::text, d.slot_label, d.quantity, d.status,
		       d.deployed_at, COALESCE(d.deployed_by,''),
		       d.returned_at, COALESCE(d.returned_by,''),
		       d.returned_quantity, COALESCE(d.return_note,''),
		       COALESCE(e.name,''), COALESCE(e.ref_number,''), COALESCE(e.status,'')
		FROM event_asset_deployments d
		JOIN assets a ON a.id = d.asset_id
		JOIN spaces s ON s.id = d.space_id
		JOIN events e ON e.id = d.event_id
		WHERE d.event_id=$1
		ORDER BY d.slot_date, d.slot_label, a.name`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDeploymentRows(rows)
}

func finalizeDeployment(d *Deployment) {
	if d.ReturnedQuantity == nil {
		return
	}
	missing := d.Quantity - *d.ReturnedQuantity
	if missing < 0 {
		missing = 0
	}
	d.MissingQuantity = missing
}

func scanDeploymentRows(rows interface {
	Next() bool
	Scan(dest ...interface{}) error
}) ([]Deployment, error) {
	out := []Deployment{}
	for rows.Next() {
		var d Deployment
		var depAt time.Time
		var retAt *time.Time
		if rows.Scan(
			&d.ID, &d.EventID, &d.AssetID, &d.AssetName, &d.SpaceID, &d.SpaceName,
			&d.SlotDate, &d.SlotLabel, &d.Quantity, &d.Status,
			&depAt, &d.DeployedBy, &retAt, &d.ReturnedBy,
			&d.ReturnedQuantity, &d.ReturnNote,
			&d.EventName, &d.RefNumber, &d.EventStatus,
		) != nil {
			continue
		}
		d.DeployedAt = depAt.Format(time.RFC3339)
		if retAt != nil {
			s := retAt.Format(time.RFC3339)
			d.ReturnedAt = &s
		}
		finalizeDeployment(&d)
		out = append(out, d)
	}
	return out, nil
}

// ReturnDeployments marks deployments returned (full or partial) and records movements.
func ReturnDeployments(ctx context.Context, db *pgxpool.Pool, eventID int, items []ReturnRequest, returnedBy, defaultReason string) (int, error) {
	type row struct {
		id, assetID, spaceID, qty int
		spaceName, date, label    string
	}

	var toProcess []struct {
		row
		returnQty int
		note      string
	}

	if len(items) == 0 {
		query := `SELECT d.id, d.asset_id, d.space_id, COALESCE(s.name,''), d.slot_date::text, d.slot_label, d.quantity
			FROM event_asset_deployments d
			JOIN spaces s ON s.id = d.space_id
			WHERE d.event_id=$1 AND d.status='deployed'`
		rows, err := db.Query(ctx, query, eventID)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {
			var r row
			if rows.Scan(&r.id, &r.assetID, &r.spaceID, &r.spaceName, &r.date, &r.label, &r.qty) == nil {
				toProcess = append(toProcess, struct {
					row
					returnQty int
					note      string
				}{row: r, returnQty: r.qty, note: defaultReason})
			}
		}
	} else {
		for _, item := range items {
			var r row
			err := db.QueryRow(ctx, `
				SELECT d.id, d.asset_id, d.space_id, COALESCE(s.name,''), d.slot_date::text, d.slot_label, d.quantity
				FROM event_asset_deployments d
				JOIN spaces s ON s.id = d.space_id
				WHERE d.id=$1 AND d.event_id=$2 AND d.status='deployed'`, item.DeploymentID, eventID).
				Scan(&r.id, &r.assetID, &r.spaceID, &r.spaceName, &r.date, &r.label, &r.qty)
			if err != nil {
				continue
			}
			returnQty := item.Quantity
			if returnQty <= 0 {
				returnQty = r.qty
			}
			if returnQty > r.qty {
				return 0, fmt.Errorf("return quantity exceeds deployed amount for deployment %d", r.id)
			}
			note := item.Note
			if note == "" {
				note = defaultReason
			}
			toProcess = append(toProcess, struct {
				row
				returnQty int
				note      string
			}{row: r, returnQty: returnQty, note: note})
		}
	}

	if len(toProcess) == 0 {
		return 0, nil
	}

	count := 0
	eid := eventID
	assetSet := map[int]struct{}{}
	for _, p := range toProcess {
		status := DeploymentReturned
		if p.returnQty < p.qty {
			status = DeploymentReturnedPartial
		}
		rsn := p.note
		if rsn == "" {
			if status == DeploymentReturnedPartial {
				rsn = fmt.Sprintf("Partial return from event %d (%d of %d)", eventID, p.returnQty, p.qty)
			} else {
				rsn = fmt.Sprintf("Returned from event %d", eventID)
			}
		}

		tag, err := db.Exec(ctx,
			`UPDATE event_asset_deployments
			 SET status=$1, returned_at=NOW(), returned_by=$2, returned_quantity=$3, return_note=$4
			 WHERE id=$5 AND status='deployed'`,
			status, returnedBy, p.returnQty, rsn, p.id)
		if err != nil || tag.RowsAffected() == 0 {
			continue
		}
		count++
		fromLoc := spaceLocation(p.spaceID, p.spaceName, p.date, p.label)
		_ = RecordMovement(ctx, db, p.assetID, fromLoc, "Storage", returnedBy, rsn, &eid)
		assetSet[p.assetID] = struct{}{}
	}

	for aid := range assetSet {
		_, _ = RecalculateAvailable(ctx, db, aid)
	}
	return count, nil
}

// AutoReturnEventDeployments returns all deployed materials when event completes.
func AutoReturnEventDeployments(ctx context.Context, db *pgxpool.Pool, eventID int, reason string) (int, error) {
	n, err := ReturnDeployments(ctx, db, eventID, nil, "system", reason)
	if err != nil {
		return n, err
	}
	// Mark event_assets as returned (keep history)
	_, _ = db.Exec(ctx,
		`UPDATE event_assets SET status='returned' WHERE event_id=$1 AND status IN ('approved','reserved')`, eventID)
	return n, nil
}

// OverdueReturnCount returns deployments still out for finished events.
func OverdueReturnCount(ctx context.Context, db *pgxpool.Pool) (int, error) {
	var n int
	err := db.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM event_asset_deployments d
		JOIN events e ON e.id = d.event_id
		WHERE d.status='deployed' AND e.status IN ('done','cancelled')`).Scan(&n)
	return n, err
}

// LogisticsEventRef is an event contributing to a logistics cell.
type LogisticsEventRef struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	RefNumber string `json:"ref_number"`
	Quantity  int    `json:"quantity"`
	Status    string `json:"status"`
	Overdue   bool   `json:"overdue"`
}

// LogisticsCell is deployed quantity at space/date/slot/asset.
type LogisticsCell struct {
	SpaceID   int                 `json:"space_id"`
	Date      string              `json:"date"`
	Label     string              `json:"label"`
	AssetID   int                 `json:"asset_id"`
	AssetName string              `json:"asset_name"`
	Quantity  int                 `json:"quantity"`
	Planned   int                 `json:"planned"`
	Stock     int                 `json:"stock_total"`
	Remaining int                 `json:"remaining"`
	Overdue   bool                `json:"overdue"`
	Events    []LogisticsEventRef `json:"events"`
}

// PoolRemainingByDate is global pool minus deployed for an asset on a date.
type PoolRemainingByDate struct {
	Date      string `json:"date"`
	AssetID   int    `json:"asset_id"`
	Remaining int    `json:"remaining"`
	Stock     int    `json:"stock"`
	Deployed  int    `json:"deployed"`
}

// OverdueReturn is a deployment that should have been returned.
type OverdueReturn struct {
	EventID   int    `json:"event_id"`
	EventName string `json:"event_name"`
	AssetID   int    `json:"asset_id"`
	AssetName string `json:"asset_name"`
	Quantity  int    `json:"quantity"`
	SpaceID   int    `json:"space_id"`
	SpaceName string `json:"space_name"`
	SlotDate  string `json:"slot_date"`
	SlotLabel string `json:"slot_label"`
}

// UnassignedMaterial is approved material not yet deployed.
type UnassignedMaterial struct {
	EventID     int    `json:"event_id"`
	EventName   string `json:"event_name"`
	RefNumber   string `json:"ref_number"`
	AssetID     int    `json:"asset_id"`
	AssetName   string `json:"asset_name"`
	ApprovedQty int    `json:"approved_qty"`
	DeployedQty int    `json:"deployed_qty"`
	Remaining   int    `json:"remaining"`
}

// LogisticsPayload is the logistics grid API response.
type LogisticsPayload struct {
	Floors             []availability.CalendarFloor `json:"floors"`
	Assets             []AssetMeta                  `json:"assets"`
	Cells              []LogisticsCell              `json:"cells"`
	PoolRemainingByDate []PoolRemainingByDate       `json:"pool_remaining_by_date"`
	Unassigned         []UnassignedMaterial         `json:"unassigned"`
	OverdueReturns     []OverdueReturn              `json:"overdue_returns"`
}

// LogisticsGrid builds deployment-based logistics view.
func LogisticsGrid(ctx context.Context, db *pgxpool.Pool, from, to time.Time, assetID int, includePending bool) (*LogisticsPayload, error) {
	cal, err := availability.CalendarData(ctx, db, from, to)
	if err != nil {
		return nil, err
	}

	fromStr := from.Format("2006-01-02")
	toStr := to.Format("2006-01-02")

	assetRows, err := db.Query(ctx, `SELECT id, name, COALESCE(category,''), quantity FROM assets ORDER BY category, name`)
	if err != nil {
		return nil, err
	}
	defer assetRows.Close()

	assets := []AssetMeta{}
	stockByID := map[int]int{}
	for assetRows.Next() {
		var a AssetMeta
		if assetRows.Scan(&a.ID, &a.Name, &a.Category, &a.Quantity) == nil {
			assets = append(assets, a)
			stockByID[a.ID] = a.Quantity
		}
	}

	type cellKey struct {
		spaceID int
		date    string
		label   string
		assetID int
	}
	cells := map[cellKey]*LogisticsCell{}
	dateAssetDeployed := map[string]int{}

	depQuery := `
		SELECT d.space_id, d.slot_date::text, d.slot_label, d.asset_id, COALESCE(a.name,''),
		       d.quantity, d.status, e.id, e.name, COALESCE(e.ref_number,''), COALESCE(e.status,'')
		FROM event_asset_deployments d
		JOIN assets a ON a.id = d.asset_id
		JOIN events e ON e.id = d.event_id
		WHERE d.slot_date >= $1::date AND d.slot_date <= $2::date`
	depArgs := []interface{}{fromStr, toStr}
	if assetID > 0 {
		depQuery += ` AND d.asset_id = $3`
		depArgs = append(depArgs, assetID)
	}

	depRows, err := db.Query(ctx, depQuery, depArgs...)
	if err == nil {
		for depRows.Next() {
			var spaceID, aid, qty, eventID int
			var date, label, assetName, depStatus, eventName, ref, eventStatus string
			if depRows.Scan(&spaceID, &date, &label, &aid, &assetName, &qty, &depStatus, &eventID, &eventName, &ref, &eventStatus) != nil {
				continue
			}
			if depStatus != DeploymentDeployed {
				continue
			}
			label = normalizeSlotLabel(label)
			k := cellKey{spaceID, date, label, aid}
			if cells[k] == nil {
				cells[k] = &LogisticsCell{
					SpaceID: spaceID, Date: date, Label: label, AssetID: aid, AssetName: assetName,
					Stock: stockByID[aid],
				}
			}
			overdue := eventStatus == "done" || eventStatus == "cancelled"
			cells[k].Quantity += qty
			if overdue {
				cells[k].Overdue = true
			}
			cells[k].Events = append(cells[k].Events, LogisticsEventRef{
				ID: eventID, Name: eventName, RefNumber: ref, Quantity: qty, Status: eventStatus, Overdue: overdue,
			})
			dk := fmt.Sprintf("%s|%d", date, aid)
			dateAssetDeployed[dk] += qty
		}
		depRows.Close()
	}

	plannedStatuses := `'approved','reserved'`
	if includePending {
		plannedStatuses = `'pending_approval','approved','reserved'`
	}
	plannedQuery := fmt.Sprintf(`
		SELECT es.space_id, es.slot_date::text, COALESCE(es.label,'Full Day'),
		       ea.asset_id, COALESCE(a.name,''), COALESCE(ea.quantity_reserved, ea.quantity, 0),
		       e.id, e.name, COALESCE(e.ref_number,''), COALESCE(e.status,'')
		FROM event_assets ea
		JOIN events e ON e.id = ea.event_id
		JOIN event_slots es ON es.event_id = e.id AND es.space_id IS NOT NULL
		JOIN assets a ON a.id = ea.asset_id
		WHERE es.slot_date >= $1::date AND es.slot_date <= $2::date
		  AND ea.status IN (%s)
		  AND e.status IN ('draft','pending','review','confirmed','in_progress')`, plannedStatuses)
	plannedArgs := []interface{}{fromStr, toStr}
	if assetID > 0 {
		plannedQuery += ` AND ea.asset_id = $3`
		plannedArgs = append(plannedArgs, assetID)
	}
	plannedRows, err := db.Query(ctx, plannedQuery, plannedArgs...)
	if err == nil {
		for plannedRows.Next() {
			var spaceID, aid, qty, eventID int
			var date, label, assetName, eventName, ref, eventStatus string
			if plannedRows.Scan(&spaceID, &date, &label, &aid, &assetName, &qty, &eventID, &eventName, &ref, &eventStatus) != nil {
				continue
			}
			label = normalizeSlotLabel(label)
			k := cellKey{spaceID, date, label, aid}
			if cells[k] == nil {
				cells[k] = &LogisticsCell{
					SpaceID: spaceID, Date: date, Label: label, AssetID: aid, AssetName: assetName,
					Stock: stockByID[aid],
				}
			}
			if cells[k].Quantity == 0 {
				cells[k].Planned += qty
				cells[k].Events = append(cells[k].Events, LogisticsEventRef{
					ID: eventID, Name: eventName, RefNumber: ref, Quantity: qty, Status: eventStatus,
				})
			}
		}
		plannedRows.Close()
	}

	dateAssetDemand := map[string]int{}
	for k, c := range cells {
		dk := fmt.Sprintf("%s|%d", k.date, k.assetID)
		dateAssetDemand[dk] += c.Quantity + c.Planned
	}

	outCells := make([]LogisticsCell, 0, len(cells))
	for k, c := range cells {
		dk := fmt.Sprintf("%s|%d", k.date, k.assetID)
		c.Remaining = c.Stock - dateAssetDemand[dk]
		outCells = append(outCells, *c)
	}

	poolRemaining := []PoolRemainingByDate{}
	for _, dateStr := range eachDayInRange(from, to) {
		for _, a := range assets {
			dk := fmt.Sprintf("%s|%d", dateStr, a.ID)
			deployed := dateAssetDeployed[dk]
			demand := dateAssetDemand[dk]
			stock := stockByID[a.ID]
			poolRemaining = append(poolRemaining, PoolRemainingByDate{
				Date: dateStr, AssetID: a.ID, Stock: stock, Deployed: deployed, Remaining: stock - demand,
			})
		}
	}

	overdue := []OverdueReturn{}
	odRows, _ := db.Query(ctx, `
		SELECT d.event_id, COALESCE(e.name,''), d.asset_id, COALESCE(a.name,''), d.quantity,
		       d.space_id, COALESCE(s.name,''), d.slot_date::text, d.slot_label
		FROM event_asset_deployments d
		JOIN events e ON e.id = d.event_id
		JOIN assets a ON a.id = d.asset_id
		JOIN spaces s ON s.id = d.space_id
		WHERE d.status='deployed' AND e.status IN ('done','cancelled')`)
	if odRows != nil {
		for odRows.Next() {
			var o OverdueReturn
			if odRows.Scan(&o.EventID, &o.EventName, &o.AssetID, &o.AssetName, &o.Quantity,
				&o.SpaceID, &o.SpaceName, &o.SlotDate, &o.SlotLabel) == nil {
				overdue = append(overdue, o)
			}
		}
		odRows.Close()
	}

	unassigned := []UnassignedMaterial{}
	if includePending {
		unRows, _ := db.Query(ctx, `
			SELECT ea.event_id, COALESCE(e.name,''), COALESCE(e.ref_number,''),
			       ea.asset_id, COALESCE(a.name,''),
			       COALESCE(ea.quantity_reserved, ea.quantity, 0),
			       COALESCE((SELECT SUM(d.quantity) FROM event_asset_deployments d
			                 WHERE d.event_id=ea.event_id AND d.asset_id=ea.asset_id AND d.status='deployed'), 0)
			FROM event_assets ea
			JOIN events e ON e.id = ea.event_id
			JOIN assets a ON a.id = ea.asset_id
			WHERE ea.status IN ('approved','reserved')
			  AND e.status IN ('draft','pending','review','confirmed','in_progress')
			  AND e.start_date::date <= $2::date
			  AND COALESCE(e.end_date, e.start_date)::date >= $1::date`, fromStr, toStr)
		if unRows != nil {
			for unRows.Next() {
				var u UnassignedMaterial
				if unRows.Scan(&u.EventID, &u.EventName, &u.RefNumber, &u.AssetID, &u.AssetName,
					&u.ApprovedQty, &u.DeployedQty) == nil {
					u.Remaining = u.ApprovedQty - u.DeployedQty
					if u.Remaining > 0 {
						unassigned = append(unassigned, u)
					}
				}
			}
			unRows.Close()
		}
	}

	return &LogisticsPayload{
		Floors:              cal.Floors,
		Assets:              assets,
		Cells:               outCells,
		PoolRemainingByDate: poolRemaining,
		Unassigned:          unassigned,
		OverdueReturns:      overdue,
	}, nil
}

// CellDeployments returns events contributing to a logistics cell (deployed + reserved).
func CellDeployments(ctx context.Context, db *pgxpool.Pool, spaceID int, date, label string, assetID int) ([]LogisticsEventRef, error) {
	if label == "" {
		label = "Full Day"
	}
	label = normalizeSlotLabel(label)
	out := []LogisticsEventRef{}
	seen := map[int]bool{}

	depRows, err := db.Query(ctx, `
		SELECT e.id, e.name, COALESCE(e.ref_number,''), d.quantity, COALESCE(e.status,''),
		       (e.status IN ('done','cancelled')) AS overdue
		FROM event_asset_deployments d
		JOIN events e ON e.id = d.event_id
		WHERE d.space_id=$1 AND d.slot_date=$2::date AND d.slot_label=$3 AND d.asset_id=$4
		  AND d.status='deployed'`, spaceID, date, label, assetID)
	if err != nil {
		return nil, err
	}
	for depRows.Next() {
		var r LogisticsEventRef
		if depRows.Scan(&r.ID, &r.Name, &r.RefNumber, &r.Quantity, &r.Status, &r.Overdue) == nil {
			out = append(out, r)
			seen[r.ID] = true
		}
	}
	depRows.Close()

	resRows, err := db.Query(ctx, `
		SELECT e.id, e.name, COALESCE(e.ref_number,''),
		       COALESCE(ea.quantity_reserved, ea.quantity, 0), COALESCE(e.status,'')
		FROM event_assets ea
		JOIN events e ON e.id = ea.event_id
		JOIN event_slots es ON es.event_id = e.id AND es.space_id = $1
		WHERE es.slot_date = $2::date
		  AND ea.asset_id = $4
		  AND (
		    TRIM(COALESCE(es.label, 'Full Day')) = $3
		    OR (LOWER(TRIM(COALESCE(es.label, ''))) IN ('full day', 'all day', 'all-day') AND $3 = 'Full Day')
		  )
		  AND ea.status IN ('pending_approval','approved','reserved')
		  AND e.status IN ('draft','pending','review','confirmed','in_progress')`, spaceID, date, label, assetID)
	if err == nil {
		for resRows.Next() {
			var r LogisticsEventRef
			if resRows.Scan(&r.ID, &r.Name, &r.RefNumber, &r.Quantity, &r.Status) == nil && !seen[r.ID] {
				out = append(out, r)
			}
		}
		resRows.Close()
	}
	return out, nil
}

func splitPipeKey(key string) []string {
	parts := []string{}
	cur := ""
	for _, ch := range key {
		if ch == '|' {
			parts = append(parts, cur)
			cur = ""
			continue
		}
		cur += string(ch)
	}
	parts = append(parts, cur)
	return parts
}
