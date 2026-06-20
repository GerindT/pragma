package inventory

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/availability"
)

// CalendarEventRef is a contributing event in a material cell.
type CalendarEventRef struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	RefNumber string `json:"ref_number"`
	Quantity  int    `json:"quantity"`
	Status    string `json:"status"`
}

// MaterialCell is demand for one asset in one space/slot/date.
type MaterialCell struct {
	SpaceID   int                `json:"space_id"`
	Date      string             `json:"date"`
	Label     string             `json:"label"`
	AssetID   int                `json:"asset_id"`
	AssetName string             `json:"asset_name"`
	Demand    int                `json:"demand"`
	Stock     int                `json:"stock_total"`
	Remaining int                `json:"remaining"`
	Events    []CalendarEventRef `json:"events"`
}

// ColumnTotal is aggregated demand for a date/slot/asset column.
type ColumnTotal struct {
	Date    string `json:"date"`
	Label   string `json:"label"`
	AssetID int    `json:"asset_id"`
	Total   int    `json:"total_demand"`
}

// AssetMeta is catalog row for calendar rows.
type AssetMeta struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Quantity int    `json:"total_quantity"`
}

// InventoryCalendarPayload is the full grid response.
type InventoryCalendarPayload struct {
	Floors       []availability.CalendarFloor `json:"floors"`
	Assets       []AssetMeta                  `json:"assets"`
	Cells        []MaterialCell               `json:"cells"`
	ColumnTotals []ColumnTotal                `json:"column_totals"`
	Unassigned   []MaterialCell               `json:"unassigned"`
}

// InventoryCalendar builds floor×space×time material demand grid.
func InventoryCalendar(ctx context.Context, db *pgxpool.Pool, from, to time.Time, includePending bool) (*InventoryCalendarPayload, error) {
	cal, err := availability.CalendarData(ctx, db, from, to)
	if err != nil {
		return nil, err
	}

	statusFilter := `'approved','reserved'`
	if includePending {
		statusFilter = `'pending_approval','approved','reserved'`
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
	cells := map[cellKey]*MaterialCell{}
	unassigned := map[cellKey]*MaterialCell{}
	colTotals := map[string]int{}

	addDemand := func(spaceID int, date, label string, assetID int, assetName string, qty int, ev CalendarEventRef, isUnassigned bool) {
		if assetID == 0 || qty <= 0 {
			return
		}
		k := cellKey{spaceID, date, label, assetID}
		target := cells
		if isUnassigned {
			target = unassigned
		}
		if target[k] == nil {
			stock := stockByID[assetID]
			target[k] = &MaterialCell{
				SpaceID: spaceID, Date: date, Label: label, AssetID: assetID, AssetName: assetName,
				Stock: stock, Remaining: stock,
			}
		}
		target[k].Demand += qty
		target[k].Events = append(target[k].Events, ev)
		colKey := fmt.Sprintf("%s|%s|%d", date, label, assetID)
		colTotals[colKey] += qty
	}

	rows, err := db.Query(ctx, fmt.Sprintf(`
		SELECT es.space_id, es.slot_date::text, COALESCE(es.label,'All day'),
		       ea.asset_id, COALESCE(a.name,''), COALESCE(ea.quantity_reserved, ea.quantity, 0),
		       e.id, e.name, COALESCE(e.ref_number,''), COALESCE(ea.status,'')
		FROM event_assets ea
		JOIN events e ON e.id = ea.event_id
		JOIN event_slots es ON es.event_id = e.id AND es.space_id IS NOT NULL
		JOIN assets a ON a.id = ea.asset_id
		WHERE es.slot_date >= $1::date AND es.slot_date <= $2::date
		  AND e.status IN ('draft','pending','review','confirmed','in_progress')
		  AND ea.status IN (%s)`, statusFilter), fromStr, toStr)
	if err == nil {
		for rows.Next() {
			var spaceID, assetID, qty, eventID int
			var date, label, assetName, eventName, ref, status string
			if rows.Scan(&spaceID, &date, &label, &assetID, &assetName, &qty, &eventID, &eventName, &ref, &status) == nil {
				addDemand(spaceID, date, label, assetID, assetName, qty, CalendarEventRef{eventID, eventName, ref, qty, status}, false)
			}
		}
		rows.Close()
	}

	legacyRows, err := db.Query(ctx, fmt.Sprintf(`
		SELECT e.space_id, d::text, 'All day', ea.asset_id, COALESCE(a.name,''),
		       COALESCE(ea.quantity_reserved, ea.quantity, 0),
		       e.id, e.name, COALESCE(e.ref_number,''), COALESCE(ea.status,'')
		FROM event_assets ea
		JOIN events e ON e.id = ea.event_id
		JOIN assets a ON a.id = ea.asset_id
		JOIN generate_series(GREATEST(e.start_date::date, $1::date), LEAST(COALESCE(e.end_date, e.start_date)::date, $2::date), '1 day') d ON true
		WHERE e.space_id IS NOT NULL
		  AND NOT EXISTS (SELECT 1 FROM event_slots es WHERE es.event_id = e.id)
		  AND e.status IN ('draft','pending','review','confirmed','in_progress')
		  AND ea.status IN (%s)`, statusFilter), fromStr, toStr)
	if err == nil {
		for legacyRows.Next() {
			var spaceID, assetID, qty, eventID int
			var date, slotLabel, assetName, eventName, ref, status string
			if legacyRows.Scan(&spaceID, &date, &slotLabel, &assetID, &assetName, &qty, &eventID, &eventName, &ref, &status) == nil {
				addDemand(spaceID, date, slotLabel, assetID, assetName, qty, CalendarEventRef{eventID, eventName, ref, qty, status}, false)
			}
		}
		legacyRows.Close()
	}

	unasRows, err := db.Query(ctx, fmt.Sprintf(`
		SELECT COALESCE(e.start_date::text, ''), ea.asset_id, COALESCE(a.name,''),
		       COALESCE(ea.quantity_reserved, ea.quantity, 0),
		       e.id, e.name, COALESCE(e.ref_number,''), COALESCE(ea.status,'')
		FROM event_assets ea
		JOIN events e ON e.id = ea.event_id
		JOIN assets a ON a.id = ea.asset_id
		WHERE e.space_id IS NULL
		  AND e.start_date::date <= $2::date AND COALESCE(e.end_date, e.start_date)::date >= $1::date
		  AND e.status IN ('draft','pending','review','confirmed','in_progress')
		  AND ea.status IN (%s)`, statusFilter), fromStr, toStr)
	if err == nil {
		for unasRows.Next() {
			var assetID, qty, eventID int
			var date, assetName, eventName, ref, status string
			if unasRows.Scan(&date, &assetID, &assetName, &qty, &eventID, &eventName, &ref, &status) == nil {
				if len(date) >= 10 {
					date = date[:10]
				}
				addDemand(0, date, "Unassigned", assetID, assetName, qty, CalendarEventRef{eventID, eventName, ref, qty, status}, true)
			}
		}
		unasRows.Close()
	}

	// Date-aware remaining per cell (stock minus total demand that date for asset)
	dateAssetDemand := map[string]int{}
	for k, c := range cells {
		dk := fmt.Sprintf("%s|%d", k.date, k.assetID)
		dateAssetDemand[dk] += c.Demand
	}
	for k, c := range cells {
		dk := fmt.Sprintf("%s|%d", k.date, k.assetID)
		c.Remaining = c.Stock - dateAssetDemand[dk]
		if c.Remaining < 0 {
			c.Remaining = 0
		}
	}

	outCells := make([]MaterialCell, 0, len(cells))
	for _, c := range cells {
		outCells = append(outCells, *c)
	}
	outUnassigned := make([]MaterialCell, 0, len(unassigned))
	for _, c := range unassigned {
		outUnassigned = append(outUnassigned, *c)
	}
	outTotals := []ColumnTotal{}
	for key, total := range colTotals {
		date, label, assetID := parseColKey(key)
		if date != "" {
			outTotals = append(outTotals, ColumnTotal{Date: date, Label: label, AssetID: assetID, Total: total})
		}
	}

	return &InventoryCalendarPayload{
		Floors:       cal.Floors,
		Assets:       assets,
		Cells:        outCells,
		ColumnTotals: outTotals,
		Unassigned:   outUnassigned,
	}, nil
}

func parseColKey(key string) (date, label string, assetID int) {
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
	if len(parts) != 3 {
		return "", "", 0
	}
	fmt.Sscanf(parts[2], "%d", &assetID)
	return parts[0], parts[1], assetID
}

// CellDetail returns events contributing to a material cell.
func CellDetail(ctx context.Context, db *pgxpool.Pool, spaceID int, date, label string, assetID int) ([]CalendarEventRef, error) {
	var refs []CalendarEventRef
	if spaceID > 0 && label != "" && label != "Unassigned" {
		rows, err := db.Query(ctx, `
			SELECT e.id, e.name, COALESCE(e.ref_number,''), COALESCE(ea.quantity_reserved, ea.quantity, 0), COALESCE(ea.status,'')
			FROM event_assets ea
			JOIN events e ON e.id = ea.event_id
			JOIN event_slots es ON es.event_id = e.id AND es.space_id = $1
			WHERE es.slot_date = $2::date AND COALESCE(es.label,'All day') = $3
			  AND ea.asset_id = $4
			  AND ea.status IN ('pending_approval','approved','reserved')`, spaceID, date, label, assetID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var r CalendarEventRef
			if rows.Scan(&r.ID, &r.Name, &r.RefNumber, &r.Quantity, &r.Status) == nil {
				refs = append(refs, r)
			}
		}
		return refs, nil
	}
	return refs, nil
}
