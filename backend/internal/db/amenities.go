package db

import (
	"fmt"
	"strings"
)

// AmenityLabels is the predefined catalog of space amenities. Managers toggle
// these per space (and may add custom entries on top). Keep keys stable; the
// frontend renders the same catalog as checkboxes.
var AmenityLabels = map[string]string{
	"electricity":   "Electricity",
	"led_lighting":  "LED Lighting",
	"ac":            "Air Conditioning",
	"wifi":          "WiFi",
	"projector":     "Projector",
	"sound_system":  "Sound System",
	"stage":         "Stage",
	"natural_light": "Natural Light",
	"heating":       "Heating",
	"water":         "Water Supply",
	"restrooms":     "Restrooms",
	"wheelchair":    "Wheelchair Access",
}

// AmenitiesJSON builds the JSONB array stored on a space for the given catalog keys.
func AmenitiesJSON(keys ...string) string {
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf(`{"key":%q,"label":%q,"enabled":true,"custom":false}`, k, AmenityLabels[k]))
	}
	return "[" + strings.Join(parts, ",") + "]"
}

// RegionRect builds a normalized rectangle hotspot centered on (cx, cy).
func RegionRect(cx, cy, w, h float64) string {
	return fmt.Sprintf(`{"shape":"rect","x":%.4f,"y":%.4f,"w":%.4f,"h":%.4f}`, cx-w/2, cy-h/2, w, h)
}

// RegionPolygon builds a normalized polygon hotspot from corner points.
func RegionPolygon(points [][2]float64) string {
	parts := make([]string, len(points))
	for i, p := range points {
		parts[i] = fmt.Sprintf("[%.4f,%.4f]", p[0], p[1])
	}
	return fmt.Sprintf(`{"shape":"polygon","points":[%s]}`, strings.Join(parts, ","))
}
