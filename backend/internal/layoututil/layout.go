package layoututil

import (
	"context"
	"encoding/json"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5/pgxpool"
)

const CanvasW = 800
const CanvasH = 500

// LayoutItem matches the frontend floor-plan editor payload.
type LayoutItem struct {
	AssetID  int     `json:"assetId"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Notes    string  `json:"notes"`
	Quantity int     `json:"quantity"`
}

func clampCoord(v, max float64) float64 {
	if v < 0 {
		return 0
	}
	if v > max {
		return max
	}
	return v
}

// NormalizeAndValidate parses layout JSON, clamps coordinates, and verifies asset IDs exist.
func NormalizeAndValidate(ctx context.Context, db *pgxpool.Pool, raw json.RawMessage) (string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "[]", nil
	}

	var items []LayoutItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return "", fmt.Errorf("custom_layout_json must be a JSON array")
	}
	if len(items) == 0 {
		return "[]", nil
	}

	assetIDs := make(map[int]struct{})
	for i := range items {
		it := &items[i]
		if it.AssetID <= 0 {
			return "", fmt.Errorf("layout item %d: assetId required", i)
		}
		if it.Name == "" {
			return "", fmt.Errorf("layout item %d: name required", i)
		}
		if it.Category == "" {
			return "", fmt.Errorf("layout item %d: category required", i)
		}
		if it.Quantity <= 0 {
			it.Quantity = 1
		}
		it.X = clampCoord(it.X, CanvasW)
		it.Y = clampCoord(it.Y, CanvasH)
		assetIDs[it.AssetID] = struct{}{}
	}

	ids := make([]int, 0, len(assetIDs))
	for id := range assetIDs {
		ids = append(ids, id)
	}

	rows, err := db.Query(ctx,
		`SELECT id FROM assets WHERE id = ANY($1) AND status = 'available'`, ids)
	if err != nil {
		return "", fmt.Errorf("failed to validate assets: %w", err)
	}
	defer rows.Close()

	found := make(map[int]struct{})
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return "", err
		}
		found[id] = struct{}{}
	}
	for id := range assetIDs {
		if _, ok := found[id]; !ok {
			return "", fmt.Errorf("unknown or unavailable asset id %d", id)
		}
	}

	out, err := json.Marshal(items)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// AvailabilityWarning describes a stock shortfall for a layout on given dates.
type AvailabilityWarning struct {
	AssetID   int    `json:"asset_id"`
	Name      string `json:"name"`
	Requested int    `json:"requested"`
	Available int    `json:"available"`
}

// CheckAvailability returns warnings when requested quantities exceed stock for a date range.
func CheckAvailability(ctx context.Context, db *pgxpool.Pool, items []LayoutItem, fromDate, toDate string) ([]AvailabilityWarning, error) {
	if len(items) == 0 || fromDate == "" {
		return nil, nil
	}

	requested := make(map[int]int)
	names := make(map[int]string)
	for _, it := range items {
		qty := it.Quantity
		if qty <= 0 {
			qty = 1
		}
		requested[it.AssetID] += qty
		names[it.AssetID] = it.Name
	}

	ids := make([]int, 0, len(requested))
	for id := range requested {
		ids = append(ids, id)
	}

	rows, err := db.Query(ctx, `
		SELECT a.id, a.name, a.available, a.quantity,
		       COALESCE(SUM(ea.quantity), 0)::int AS reserved
		FROM assets a
		LEFT JOIN event_assets ea ON ea.asset_id = a.id
		LEFT JOIN events e ON e.id = ea.event_id
		  AND e.status IN ('confirmed','in_progress','pending','draft','review')
		  AND e.start_date::date <= $2::date
		  AND COALESCE(e.end_date, e.start_date)::date >= $1::date
		WHERE a.id = ANY($3)
		GROUP BY a.id, a.name, a.available, a.quantity`, fromDate, toDate, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var warnings []AvailabilityWarning
	for rows.Next() {
		var id, stockAvail, stockQty, reserved int
		var name string
		if err := rows.Scan(&id, &name, &stockAvail, &stockQty, &reserved); err != nil {
			return nil, err
		}
		free := stockQty - reserved
		if free < 0 {
			free = 0
		}
		req := requested[id]
		if req > free {
			warnings = append(warnings, AvailabilityWarning{
				AssetID:   id,
				Name:      names[id],
				Requested: req,
				Available: free,
			})
		}
	}
	return warnings, nil
}

// ParseItems unmarshals layout JSON into items.
func ParseItems(raw string) ([]LayoutItem, error) {
	if raw == "" || raw == "[]" || raw == "{}" {
		return nil, nil
	}
	var items []LayoutItem
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil, err
	}
	return items, nil
}

// MovedThreshold is the minimum pixel delta to count an item as moved.
const MovedThreshold = 15

// DiffSummary compares default and custom layouts for admin display.
type DiffSummary struct {
	Added   []string `json:"added"`
	Removed []string `json:"removed"`
	Moved   []string `json:"moved"`
}

func qtyByAsset(items []LayoutItem) map[int]int {
	m := make(map[int]int)
	for _, it := range items {
		q := it.Quantity
		if q <= 0 {
			q = 1
		}
		m[it.AssetID] += q
	}
	return m
}

func posByAsset(items []LayoutItem) map[int]struct{ x, y float64 } {
	m := make(map[int]struct{ x, y float64 })
	for _, it := range items {
		if _, ok := m[it.AssetID]; !ok {
			m[it.AssetID] = struct{ x, y float64 }{it.X, it.Y}
		}
	}
	return m
}

// DiffLayouts returns human-readable change lists.
func DiffLayouts(defaultJSON, customJSON string) DiffSummary {
	defItems, _ := ParseItems(defaultJSON)
	custItems, _ := ParseItems(customJSON)
	defQty := qtyByAsset(defItems)
	custQty := qtyByAsset(custItems)
	defPos := posByAsset(defItems)
	custPos := posByAsset(custItems)

	var summary DiffSummary
	nameFor := func(items []LayoutItem, id int) string {
		for _, it := range items {
			if it.AssetID == id {
				return it.Name
			}
		}
		return fmt.Sprintf("Asset %d", id)
	}

	for id, cq := range custQty {
		dq := defQty[id]
		if cq > dq {
			summary.Added = append(summary.Added, fmt.Sprintf("%s (+%d)", nameFor(custItems, id), cq-dq))
		}
	}
	for id, dq := range defQty {
		cq := custQty[id]
		if cq < dq {
			summary.Removed = append(summary.Removed, fmt.Sprintf("%s (-%d)", nameFor(defItems, id), dq-cq))
		}
		if cq > 0 && dq > 0 {
			dp, dok := defPos[id]
			cp, cok := custPos[id]
			if dok && cok {
				dx := math.Abs(dp.x - cp.x)
				dy := math.Abs(dp.y - cp.y)
				if dx >= MovedThreshold || dy >= MovedThreshold {
					summary.Moved = append(summary.Moved, nameFor(custItems, id))
				}
			}
		}
	}
	return summary
}
