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
	slotStandard slotPattern = "standard"
	slotEvening  slotPattern = "evening"
	slotFullDay  slotPattern = "fullday"
	slotNone     slotPattern = "none"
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
	amenities                                              string
	media                                                  bool
	slots                                                  slotPattern
	window                                                 windowKind
}

var (
	samplePhotos = `["/api/uploads/floors/ground.png","/api/uploads/floors/exterior.png"]`
	sampleDocs   = `[{"name":"Space fact sheet.pdf","url":"/api/uploads/floors/ground.png"},{"name":"Setup guide.pdf","url":"/api/uploads/floors/exterior.png"}]`
)

func allAmenitiesJSON() string {
	return db.AmenitiesJSON(
		"electricity", "led_lighting", "ac", "wifi", "projector", "sound_system", "stage",
		"natural_light", "heating", "water", "restrooms", "wheelchair",
	)
}

func spaceDefinitions() []spaceSeed {
	amen := db.AmenitiesJSON
	return []spaceSeed{
		// Ground Floor — A1–A20 from floor plan (capacities derived from m² labels)
		{"A1", "Ground Floor", "South-west inner ring", "trapezoid", "classroom", "available", 50, amen("electricity", "led_lighting", "wifi"), true, slotStandard, windowDefault},
		{"A2", "Ground Floor", "South-west outer ring", "rect", "theater", "available", 55, amen("electricity", "led_lighting", "ac", "wifi", "sound_system"), true, slotStandard, windowDefault},
		{"A3", "Ground Floor", "West inner ring", "rect", "boardroom", "available", 45, amen("electricity", "led_lighting", "natural_light"), true, slotStandard, windowDefault},
		{"A4", "Ground Floor", "North-west inner ring", "trapezoid", "exhibition", "available", 80, amen("electricity", "led_lighting", "ac", "wifi", "projector"), true, slotStandard, windowLong},
		{"A5", "Ground Floor", "West inner ring", "rect", "banquet", "available", 50, amen("electricity", "led_lighting", "ac", "wifi"), true, slotStandard, windowDefault},
		{"A6", "Ground Floor", "East inner ring", "l_shape", "classroom", "available", 40, amen("electricity", "led_lighting", "heating"), true, slotStandard, windowDefault},
		{"A7", "Ground Floor", "North-west outer — Bunks", "rect", "boardroom", "unavailable", 35, amen("electricity", "led_lighting", "natural_light"), false, slotStandard, windowDefault},
		{"A8", "Ground Floor", "West outer ring", "circle", "exhibition", "maintenance", 65, amen("electricity", "led_lighting", "water"), false, slotNone, windowDefault},
		{"A9", "Ground Floor", "North gallery hall", "rect", "theater", "available", 85, amen("electricity", "led_lighting", "ac", "wifi", "projector", "sound_system", "stage"), true, slotStandard, windowDefault},
		{"A10", "Ground Floor", "North-east outer ring", "rect", "classroom", "available", 25, amen("electricity", "led_lighting", "wifi"), true, slotStandard, windowDefault},
		{"A11", "Ground Floor", "South-east outer ring", "rect", "boardroom", "available", 20, amen("electricity", "led_lighting", "natural_light"), true, slotStandard, windowDefault},
		{"A12", "Ground Floor", "South outer ring", "rect", "classroom", "available", 20, amen("electricity", "led_lighting", "wifi"), true, slotStandard, windowDefault},
		{"A13", "Ground Floor", "East gallery hall", "rect", "theater", "available", 120, allAmenitiesJSON(), true, slotFullDay, windowLong},
		{"A14", "Ground Floor", "South inner ring", "rect", "boardroom", "available", 18, amen("electricity", "led_lighting"), true, slotStandard, windowDefault},
		{"A15", "Ground Floor", "South inner ring", "rect", "classroom", "available", 18, amen("electricity", "led_lighting", "wifi"), true, slotStandard, windowDefault},
		{"A16", "Ground Floor", "South-east outer ring", "rect", "boardroom", "available", 30, amen("electricity", "led_lighting", "natural_light"), true, slotStandard, windowDefault},
		{"A17", "Ground Floor", "North-east outer ring", "rect", "exhibition", "available", 30, amen("electricity", "led_lighting", "ac"), true, slotStandard, windowDefault},
		{"A18", "Ground Floor", "East outer ring", "rect", "exhibition", "available", 30, amen("electricity", "led_lighting", "restrooms"), true, slotStandard, windowDefault},
		{"A19", "Ground Floor", "South-east outer ring", "rect", "classroom", "available", 25, amen("electricity", "led_lighting", "wifi"), true, slotStandard, windowDefault},
		{"A20", "Ground Floor", "South-west outer ring", "l_shape", "banquet", "available", 20, amen("electricity", "led_lighting", "heating"), true, slotStandard, windowDefault},

		// Exterior Boxes — BE1–BE16 from site plan
		{"BE1", "Exterior Boxes", "South-west box village", "rect", "compact_boardroom", "available", 80, amen("electricity", "led_lighting", "natural_light"), false, slotStandard, windowDefault},
		{"BE2", "Exterior Boxes", "Technology electronics", "rect", "compact_classroom", "available", 80, amen("electricity", "led_lighting", "wifi", "sound_system"), true, slotStandard, windowDefault},
		{"BE3", "Exterior Boxes", "Food and beverage", "rect", "banquet", "available", 80, amen("electricity", "led_lighting", "water"), false, slotStandard, windowExpired},
		{"BE4", "Exterior Boxes", "West corner box", "trapezoid", "compact_boardroom", "available", 55, amen("electricity", "natural_light"), false, slotStandard, windowDefault},
		{"BE5", "Exterior Boxes", "North-west large box", "rect", "exhibition", "unavailable", 120, amen("electricity", "led_lighting"), false, slotStandard, windowDefault},
		{"BE6", "Exterior Boxes", "North-west meeting box", "rect", "compact_boardroom", "available", 60, amen("electricity", "led_lighting", "wifi"), false, slotStandard, windowDefault},
		{"BE7", "Exterior Boxes", "Food and beverage", "rect", "banquet", "available", 80, amen("electricity", "led_lighting", "water"), false, slotStandard, windowDefault},
		{"BE8", "Exterior Boxes", "North central training box", "rect", "classroom", "available", 130, amen("electricity", "led_lighting", "wifi", "sound_system", "projector"), true, slotStandard, windowDefault},
		{"BE9", "Exterior Boxes", "North-east box", "rect", "compact_classroom", "available", 60, amen("electricity", "led_lighting"), false, slotStandard, windowDefault},
		{"BE10", "Exterior Boxes", "North-east large box", "rect", "theater", "available", 130, amen("electricity", "natural_light", "sound_system"), false, slotStandard, windowDefault},
		{"BE11", "Exterior Boxes", "North-east corner box", "rect", "compact_boardroom", "available", 80, amen("electricity", "led_lighting"), false, slotStandard, windowDefault},
		{"BE12", "Exterior Boxes", "East side box", "rect", "compact_classroom", "available", 60, amen("electricity", "led_lighting", "wifi"), false, slotStandard, windowDefault},
		{"BE13", "Exterior Boxes", "East lower box", "rect", "boardroom", "available", 80, amen("electricity", "led_lighting", "natural_light"), false, slotStandard, windowDefault},
		{"BE14", "Exterior Boxes", "South-east box", "rect", "compact_boardroom", "available", 60, amen("electricity", "led_lighting"), false, slotStandard, windowDefault},
		{"BE15", "Exterior Boxes", "South-east corner box", "rect", "compact_classroom", "available", 60, amen("electricity", "led_lighting", "wifi"), false, slotStandard, windowDefault},
		{"BE16", "Exterior Boxes", "Fashion retail box", "rect", "exhibition", "available", 80, amen("electricity", "led_lighting", "natural_light", "wheelchair"), true, slotStandard, windowDefault},
	}
}

func legacyFloorNum(floorName string) int {
	if floorName == "Exterior Boxes" {
		return -1
	}
	return 0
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
		region := regionFor(s.name)

		var id int
		err := pool.QueryRow(ctx,
			`INSERT INTO spaces (name, capacity, location, floor, floor_id, status, region_json, amenities,
			 shape, layout_json, images, documents, available_from, available_to)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13::date,$14::date) RETURNING id`,
			s.name, s.capacity, s.location, legacyFloorNum(s.floorName), floorID, s.status,
			region, s.amenities,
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
