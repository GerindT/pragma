package pricing

import (
	"fmt"

	"github.com/pyramid-backstage/backend/internal/models"
)

// LineItem is one row on a quote (PDF, UI, history).
type LineItem struct {
	Key    string  `json:"key"`
	Desc   string  `json:"desc"`
	Qty    string  `json:"qty"`
	Rate   string  `json:"rate"`
	Amount float64 `json:"amount"`
}

// QuoteResult is the output of Pyramid's standard quote formula.
type QuoteResult struct {
	Days      float64            `json:"days"`
	Subtotal  float64            `json:"subtotal"`
	StaffFee  float64            `json:"staff_fee"`
	Total     float64            `json:"total"`
	LineItems []LineItem         `json:"line_items"`
	Breakdown map[string]float64 `json:"breakdown"`
}

// CountDays returns distinct booked slot dates, or falls back to event date range.
func CountDays(e models.Event, slots []models.EventSlot) float64 {
	dates := map[string]struct{}{}
	for _, sl := range slots {
		if sl.Date != "" {
			dates[sl.Date] = struct{}{}
		}
	}
	if len(dates) > 0 {
		return float64(len(dates))
	}
	if e.StartDate != nil && e.EndDate != nil {
		d := e.EndDate.Sub(*e.StartDate).Hours() / 24
		if d < 1 {
			return 1
		}
		return d
	}
	return 1
}

// AssetRates maps quote line keys to daily EUR rates from inventory.
type AssetRates map[string]float64

// DefaultAssetRates returns standard daily rental rates per asset type.
func DefaultAssetRates() AssetRates {
	return AssetRates{
		"chairs": 2, "tables": 5, "microphones": 15,
		"screen": 30, "projector": 50, "laptop": 25,
	}
}

// CalculateQuote applies Pyramid's internal formula (attendees × days × rates + 15% staff fee).
func CalculateQuote(e models.Event, slots []models.EventSlot) QuoteResult {
	return CalculateQuoteWithRates(e, slots, DefaultAssetRates())
}

// CalculateQuoteWithRates uses inventory-linked daily rates where available.
func CalculateQuoteWithRates(e models.Event, slots []models.EventSlot, rates AssetRates) QuoteResult {
	days := CountDays(e, slots)

	attendees := e.AttendeeCount
	if attendees < 1 {
		attendees = 1
	}

	var items []LineItem

	spaceRental := float64(attendees) * 5.0 * days * 8
	if spaceRental < 200 {
		spaceRental = 200
	}
	items = append(items, LineItem{
		Key: "space_rental", Desc: "Space Rental",
		Qty: fmt.Sprintf("%d × %.0f days", attendees, days),
		Rate: "€5/person/hr (min €200)", Amount: spaceRental,
	})

	if e.CateringRequired {
		chairRate := rates["chairs"]
		if chairRate <= 0 {
			chairRate = 2
		}
		chairs := float64(attendees) * chairRate * days
		items = append(items, LineItem{
			Key: "chairs", Desc: "Chairs",
			Qty: fmt.Sprintf("%d × %.0f days", attendees, days),
			Rate: fmt.Sprintf("€%.0f/day", chairRate), Amount: chairs,
		})
		tableRate := rates["tables"]
		if tableRate <= 0 {
			tableRate = 5
		}
		tablesQty := (attendees + 5) / 6
		if tablesQty < 1 {
			tablesQty = 1
		}
		tables := float64(tablesQty) * tableRate * days
		items = append(items, LineItem{
			Key: "tables", Desc: "Tables",
			Qty: fmt.Sprintf("%d × %.0f days", tablesQty, days),
			Rate: fmt.Sprintf("€%.0f/day", tableRate), Amount: tables,
		})
	}

	if e.AVRequired {
		micRate := rates["microphones"]
		if micRate <= 0 {
			micRate = 15
		}
		screenRate := rates["screen"]
		if screenRate <= 0 {
			screenRate = 30
		}
		projRate := rates["projector"]
		if projRate <= 0 {
			projRate = 50
		}
		laptopRate := rates["laptop"]
		if laptopRate <= 0 {
			laptopRate = 25
		}
		items = append(items, LineItem{
			Key: "microphones", Desc: "Microphones",
			Qty: fmt.Sprintf("2 × %.0f days", days), Rate: fmt.Sprintf("€%.0f/day", micRate), Amount: 2 * micRate * days,
		})
		items = append(items, LineItem{
			Key: "screen", Desc: "Screen",
			Qty: fmt.Sprintf("1 × %.0f days", days), Rate: fmt.Sprintf("€%.0f/day", screenRate), Amount: 1 * screenRate * days,
		})
		items = append(items, LineItem{
			Key: "projector", Desc: "Projector",
			Qty: fmt.Sprintf("1 × %.0f days", days), Rate: fmt.Sprintf("€%.0f/day", projRate), Amount: 1 * projRate * days,
		})
		items = append(items, LineItem{
			Key: "laptop", Desc: "Laptop",
			Qty: fmt.Sprintf("1 × %.0f days", days), Rate: fmt.Sprintf("€%.0f/day", laptopRate), Amount: 1 * laptopRate * days,
		})
	}

	var subtotal float64
	breakdown := map[string]float64{}
	for _, it := range items {
		subtotal += it.Amount
		if it.Key != "" {
			breakdown[it.Key] = it.Amount
		}
	}

	staffFee := subtotal * 0.15
	breakdown["staff_fee"] = staffFee
	grandTotal := subtotal + staffFee

	return QuoteResult{
		Days: days, Subtotal: subtotal, StaffFee: staffFee, Total: grandTotal,
		LineItems: items, Breakdown: breakdown,
	}
}
