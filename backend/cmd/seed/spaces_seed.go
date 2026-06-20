package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/db"
)

type slotPattern string

const (
	slotStandard  slotPattern = "standard"
	slotEvening   slotPattern = "evening"
	slotFullDay   slotPattern = "fullday"
	slotNone      slotPattern = "none"
)

type windowKind string

const (
	windowDefault windowKind = "default"
	windowLong    windowKind = "long"
	windowNarrow  windowKind = "narrow"
	windowExpired windowKind = "expired"
)

type spaceSeed struct {
	name, floorName, location, shape, layoutPreset, status string
	capacity                                               int
	cx, cy, rw, rh                                         float64
	amenities                                              string
	media                                                  bool
	slots                                                  slotPattern
	window                                                 windowKind
}

var (
	samplePhotos = `["/api/uploads/floors/ground.png","/api/uploads/floors/exterior.png","/api/uploads/floors/level1.png"]`
	sampleDocs   = `[{"name":"Space fact sheet.pdf","url":"/api/uploads/floors/ground.png"},{"name":"Setup guide.pdf","url":"/api/uploads/floors/exterior.png"}]`
)

func allAmenitiesJSON() string {
	return db.AmenitiesJSON(
		"electricity", "led_lighting", "ac", "wifi", "projector", "sound_system", "stage",
		"natural_light", "heating", "water", "restrooms", "wheelchair",
	)
}

func vipAmenitiesJSON() string {
	return `[{"key":"vip_lounge","label":"VIP Lounge","enabled":true,"custom":true},` +
		`{"key":"electricity","label":"Electricity","enabled":true,"custom":false},` +
		`{"key":"led_lighting","label":"LED Lighting","enabled":true,"custom":false},` +
		`{"key":"wifi","label":"WiFi","enabled":true,"custom":false}]`
}

func spaceDefinitions() []spaceSeed {
	amen := db.AmenitiesJSON
	return []spaceSeed{
		// Ground Floor — layout showcase per preset
		{"A1", "Ground Floor", "North atrium", "rect", "theater", "available", 60, 0.30, 0.20, 0.085, 0.10, amen("electricity", "led_lighting", "ac", "wifi"), true, slotStandard, windowDefault},
		{"A2", "Ground Floor", "East wing", "trapezoid", "classroom", "available", 40, 0.41, 0.13, 0.085, 0.10, amen("electricity", "led_lighting", "natural_light", "wifi"), true, slotStandard, windowDefault},
		{"A3", "Ground Floor", "Central hall", "rect", "theater", "available", 80, 0.51, 0.11, 0.085, 0.10, amen("electricity", "led_lighting", "ac", "wifi", "projector", "sound_system"), true, slotStandard, windowLong},
		{"A4", "Ground Floor", "Board room west", "trapezoid", "boardroom", "available", 40, 0.61, 0.13, 0.085, 0.10, amen("electricity", "led_lighting", "natural_light"), true, slotStandard, windowDefault},
		{"A5", "Ground Floor", "Banquet hall", "rect", "banquet", "available", 60, 0.70, 0.20, 0.085, 0.10, amen("electricity", "led_lighting", "ac", "wifi"), true, slotStandard, windowDefault},
		{"A6", "Ground Floor", "L-shaped lounge", "l_shape", "classroom", "available", 50, 0.75, 0.30, 0.085, 0.10, amen("electricity", "led_lighting", "heating"), true, slotStandard, windowDefault},
		{"A7", "Ground Floor", "Quiet nook", "rect", "boardroom", "unavailable", 30, 0.27, 0.32, 0.085, 0.10, amen("electricity", "led_lighting", "natural_light"), false, slotStandard, windowDefault},
		{"A8", "Ground Floor", "Rotunda", "circle", "", "maintenance", 30, 0.25, 0.44, 0.085, 0.10, amen("electricity", "led_lighting", "water"), false, slotNone, windowDefault},
		{"A9", "Ground Floor", "Exhibition hall", "rect", "exhibition", "available", 70, 0.34, 0.56, 0.085, 0.10, amen("electricity", "led_lighting", "ac", "restrooms"), true, slotStandard, windowDefault},
		{"A10", "Ground Floor", "South gallery", "l_shape", "exhibition", "available", 70, 0.56, 0.56, 0.085, 0.10, allAmenitiesJSON(), true, slotStandard, windowDefault},
		{"Atrium Stage", "Ground Floor", "Main atrium", "circle", "theater", "available", 200, 0.50, 0.38, 0.12, 0.14, amen("electricity", "led_lighting", "ac", "wifi", "projector", "sound_system", "stage"), true, slotFullDay, windowDefault},

		// Level 1 Gallery
		{"G1", "Level 1 Gallery", "Gallery entrance", "rect", "exhibition", "available", 45, 0.20, 0.25, 0.10, 0.12, allAmenitiesJSON(), true, slotStandard, windowDefault},
		{"G2", "Level 1 Gallery", "Sky bridge", "rect", "classroom", "available", 35, 0.38, 0.22, 0.09, 0.10, vipAmenitiesJSON(), true, slotStandard, windowNarrow},
		{"G3", "Level 1 Gallery", "Rooftop terrace room", "trapezoid", "banquet", "available", 55, 0.55, 0.28, 0.10, 0.11, amen("electricity", "led_lighting", "natural_light", "wifi"), true, slotStandard, windowDefault},
		{"G4", "Level 1 Gallery", "Evening lounge", "circle", "boardroom", "available", 28, 0.72, 0.24, 0.08, 0.09, amen("electricity", "led_lighting", "wifi", "sound_system"), true, slotEvening, windowDefault},
		{"G5", "Level 1 Gallery", "Closed for renovation", "rect", "", "unavailable", 40, 0.48, 0.55, 0.09, 0.10, amen("electricity"), false, slotStandard, windowDefault},
		{"G6", "Level 1 Gallery", "Workshop studio", "l_shape", "classroom", "available", 32, 0.65, 0.58, 0.09, 0.10, amen("electricity", "led_lighting", "wifi", "projector"), true, slotStandard, windowDefault},
		{"G7", "Level 1 Gallery", "Pop-up exhibition", "rect", "exhibition", "available", 50, 0.82, 0.35, 0.08, 0.09, amen("electricity", "led_lighting", "wheelchair"), false, slotStandard, windowDefault},

		// Exterior Boxes
		{"BE1", "Exterior Boxes", "Box village north", "rect", "boardroom", "available", 20, 0.37, 0.88, 0.07, 0.08, amen("electricity", "led_lighting", "natural_light"), false, slotStandard, windowDefault},
		{"BE2", "Exterior Boxes", "Box village central", "rect", "classroom", "available", 25, 0.46, 0.82, 0.07, 0.08, amen("electricity", "led_lighting", "water"), true, slotStandard, windowDefault},
		{"BE3", "Exterior Boxes", "Box village west", "rect", "", "available", 20, 0.30, 0.43, 0.07, 0.08, amen("electricity", "led_lighting"), false, slotStandard, windowExpired},
		{"BE4", "Exterior Boxes", "Corner box", "trapezoid", "", "available", 20, 0.21, 0.30, 0.07, 0.08, amen("electricity", "natural_light"), false, slotStandard, windowDefault},
		{"BE5", "Exterior Boxes", "Compact box", "rect", "", "unavailable", 18, 0.31, 0.17, 0.06, 0.07, amen("electricity", "led_lighting"), false, slotStandard, windowDefault},
		{"BE6", "Exterior Boxes", "Meeting box", "rect", "boardroom", "available", 22, 0.42, 0.12, 0.07, 0.08, amen("electricity", "led_lighting", "wifi"), false, slotStandard, windowDefault},
		{"BE7", "Exterior Boxes", "Garden box", "circle", "", "available", 24, 0.66, 0.80, 0.07, 0.08, amen("electricity", "led_lighting", "water"), false, slotStandard, windowDefault},
		{"BE8", "Exterior Boxes", "Training box", "rect", "classroom", "available", 26, 0.52, 0.11, 0.07, 0.08, amen("electricity", "led_lighting", "wifi", "sound_system"), true, slotStandard, windowDefault},
		{"BE9", "Exterior Boxes", "Storage box", "rect", "", "available", 20, 0.63, 0.16, 0.06, 0.07, amen("electricity", "led_lighting"), false, slotStandard, windowDefault},
		{"BE10", "Exterior Boxes", "Angled box", "trapezoid", "", "available", 20, 0.71, 0.28, 0.06, 0.07, amen("electricity", "natural_light"), false, slotStandard, windowDefault},
		{"BE11", "Exterior Boxes", "Quiet box", "rect", "", "available", 18, 0.73, 0.15, 0.06, 0.07, amen("electricity", "led_lighting"), false, slotStandard, windowDefault},
		{"BE12", "Exterior Boxes", "Connected box", "rect", "", "available", 22, 0.76, 0.26, 0.06, 0.07, amen("electricity", "led_lighting", "wifi"), false, slotStandard, windowDefault},
		{"BE13", "Exterior Boxes", "Sunset box", "rect", "", "available", 20, 0.81, 0.20, 0.06, 0.07, amen("electricity", "led_lighting", "natural_light"), false, slotStandard, windowDefault},
		{"BE14", "Exterior Boxes", "Reserved box", "rect", "banquet", "unavailable", 22, 0.88, 0.12, 0.06, 0.07, amen("electricity", "led_lighting"), false, slotStandard, windowDefault},

		// Archive Wing (hidden floor — admin only on public floor list)
		{"AR1", "Archive Wing", "Archive reading room", "rect", "boardroom", "available", 15, 0.35, 0.45, 0.12, 0.14, amen("electricity", "led_lighting", "heating"), false, slotStandard, windowDefault},
		{"AR2", "Archive Wing", "Document vault", "rect", "", "available", 12, 0.60, 0.50, 0.10, 0.12, amen("electricity", "water"), false, slotNone, windowDefault},
		{"AR3", "Archive Wing", "Restoration lab", "rect", "", "maintenance", 10, 0.75, 0.42, 0.09, 0.10, amen("electricity"), false, slotNone, windowDefault},
	}
}

func legacyFloorNum(floorName string) int {
	switch floorName {
	case "Exterior Boxes":
		return -1
	case "Level 1 Gallery":
		return 1
	case "Archive Wing":
		return 2
	default:
		return 0
	}
}

func bookingWindow(kind windowKind) (from, to string) {
	now := time.Now()
	switch kind {
	case windowLong:
		return now.Format("2006-01-02"), now.AddDate(0, 0, 180).Format("2006-01-02")
	case windowNarrow:
		return now.AddDate(0, 0, 14).Format("2006-01-02"), now.AddDate(0, 0, 45).Format("2006-01-02")
	case windowExpired:
		return now.AddDate(0, 0, -90).Format("2006-01-02"), now.AddDate(0, 0, -1).Format("2006-01-02")
	default:
		return now.Format("2006-01-02"), now.AddDate(0, 0, 120).Format("2006-01-02")
	}
}

func slotsForPattern(pattern slotPattern) []struct{ label, start, end string } {
	switch pattern {
	case slotEvening:
		return []struct{ label, start, end string }{{"Evening", "19:00", "23:00"}}
	case slotFullDay:
		return []struct{ label, start, end string }{{"Full Day", "09:00", "23:00"}}
	case slotNone:
		return nil
	default:
		return []struct{ label, start, end string }{
			{"Morning", "09:00", "13:00"},
			{"Afternoon", "14:00", "18:00"},
			{"Evening", "19:00", "23:00"},
			{"Full Day", "09:00", "23:00"},
		}
	}
}

func seedSpaces(ctx context.Context, pool *pgxpool.Pool, floorIDByName map[string]int, assetIDByName map[string]int) map[string]int {
	fmt.Println("Seeding spaces...")
	spaces := spaceDefinitions()
	ids := map[string]int{}

	for _, s := range spaces {
		floorID := floorIDByName[s.floorName]
		layout := resolveLayoutWithAssets(layoutForPreset(s.layoutPreset), assetIDByName)
		images, docs := "[]", "[]"
		if s.media {
			images, docs = samplePhotos, sampleDocs
		}
		availFrom, availTo := bookingWindow(s.window)

		var id int
		err := pool.QueryRow(ctx,
			`INSERT INTO spaces (name, capacity, location, floor, floor_id, status, region_json, amenities,
			 shape, layout_json, images, documents, available_from, available_to)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13::date,$14::date) RETURNING id`,
			s.name, s.capacity, s.location, legacyFloorNum(s.floorName), floorID, s.status,
			db.RegionRect(s.cx, s.cy, s.rw, s.rh), s.amenities,
			s.shape, layout, images, docs, availFrom, availTo).Scan(&id)
		if err != nil {
			fmt.Printf("  WARN: space %q: %v\n", s.name, err)
			continue
		}
		ids[s.name] = id

		for i, sl := range slotsForPattern(s.slots) {
			pool.Exec(ctx,
				`INSERT INTO space_slots (space_id, label, start_time, end_time, display_order) VALUES ($1,$2,$3::time,$4::time,$5)`,
				id, sl.label, sl.start, sl.end, i)
		}
	}
	fmt.Printf("  %d spaces (with slots)\n", len(spaces))
	return ids
}
