package main

import (
	"encoding/json"
	"strings"
)

type layoutItem struct {
	AssetID  int    `json:"assetId,omitempty"`
	Name     string `json:"name"`
	Category string `json:"category"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Quantity int    `json:"quantity"`
	Notes    string `json:"notes,omitempty"`
}

func layoutJSON(items []layoutItem) string {
	b, _ := json.Marshal(items)
	return string(b)
}

func theaterLayout() string {
	items := []layoutItem{{Name: "Podiums", Category: "furniture", X: 370, Y: 40, Quantity: 1}}
	for r := 0; r < 5; r++ {
		for c := 0; c < 8; c++ {
			items = append(items, layoutItem{Name: "Chairs", Category: "furniture", X: 120 + c*70, Y: 140 + r*60, Quantity: 1})
		}
	}
	return layoutJSON(items)
}

func banquetLayout() string {
	items := []layoutItem{}
	for tr := 0; tr < 2; tr++ {
		for tc := 0; tc < 3; tc++ {
			cx, cy := 180+tc*240, 150+tr*180
			items = append(items, layoutItem{Name: "Round Tables", Category: "furniture", X: cx, Y: cy, Quantity: 1})
			items = append(items, layoutItem{Name: "Chairs", Category: "furniture", X: cx - 55, Y: cy, Quantity: 4})
			items = append(items, layoutItem{Name: "Chairs", Category: "furniture", X: cx + 55, Y: cy, Quantity: 4})
		}
	}
	return layoutJSON(items)
}

func classroomLayout() string {
	items := []layoutItem{{Name: "Whiteboards", Category: "office", X: 380, Y: 30, Quantity: 1}}
	for r := 0; r < 4; r++ {
		for c := 0; c < 3; c++ {
			cx, cy := 160+c*180, 130+r*80
			items = append(items, layoutItem{Name: "Folding Tables", Category: "furniture", X: cx, Y: cy, Quantity: 1})
			items = append(items, layoutItem{Name: "Chairs", Category: "furniture", X: cx, Y: cy + 36, Quantity: 2})
		}
	}
	return layoutJSON(items)
}

func boardroomLayout() string {
	items := []layoutItem{
		{Name: "Folding Tables", Category: "furniture", X: 300, Y: 210, Quantity: 4},
		{Name: "LED Screens", Category: "visual", X: 370, Y: 40, Quantity: 1},
	}
	for c := 0; c < 6; c++ {
		items = append(items, layoutItem{Name: "Chairs", Category: "furniture", X: 230 + c*60, Y: 150, Quantity: 1})
		items = append(items, layoutItem{Name: "Chairs", Category: "furniture", X: 230 + c*60, Y: 300, Quantity: 1})
	}
	return layoutJSON(items)
}

func exhibitionLayout() string {
	items := []layoutItem{}
	for i := 0; i < 6; i++ {
		items = append(items, layoutItem{Name: "Whiteboards", Category: "office", X: 120 + (i%3)*220, Y: 120 + (i/3)*180, Quantity: 1})
	}
	items = append(items, layoutItem{Name: "Podiums", Category: "furniture", X: 380, Y: 380, Quantity: 1})
	return layoutJSON(items)
}

func compactBoardroomLayout() string {
	items := []layoutItem{
		{Name: "Folding Tables", Category: "furniture", X: 300, Y: 220, Quantity: 2},
		{Name: "LED Screens", Category: "visual", X: 370, Y: 50, Quantity: 1},
	}
	for c := 0; c < 4; c++ {
		items = append(items, layoutItem{Name: "Chairs", Category: "furniture", X: 250 + c*70, Y: 170, Quantity: 1})
		items = append(items, layoutItem{Name: "Chairs", Category: "furniture", X: 250 + c*70, Y: 300, Quantity: 1})
	}
	return layoutJSON(items)
}

func compactClassroomLayout() string {
	items := []layoutItem{{Name: "Whiteboards", Category: "office", X: 380, Y: 40, Quantity: 1}}
	for r := 0; r < 2; r++ {
		for c := 0; c < 2; c++ {
			cx, cy := 200+c*200, 160+r*120
			items = append(items, layoutItem{Name: "Folding Tables", Category: "furniture", X: cx, Y: cy, Quantity: 1})
			items = append(items, layoutItem{Name: "Chairs", Category: "furniture", X: cx, Y: cy + 40, Quantity: 2})
		}
	}
	return layoutJSON(items)
}

func layoutForPreset(preset string) string {
	switch preset {
	case "theater":
		return theaterLayout()
	case "banquet":
		return banquetLayout()
	case "classroom":
		return classroomLayout()
	case "boardroom":
		return boardroomLayout()
	case "exhibition":
		return exhibitionLayout()
	case "compact_boardroom":
		return compactBoardroomLayout()
	case "compact_classroom":
		return compactClassroomLayout()
	default:
		return "[]"
	}
}

func findAssetID(assetIDByName map[string]int, name string) int {
	if id, ok := assetIDByName[name]; ok {
		return id
	}
	lower := strings.ToLower(name)
	for n, id := range assetIDByName {
		if strings.ToLower(n) == lower {
			return id
		}
	}
	if strings.HasSuffix(lower, "s") {
		singular := lower[:len(lower)-1]
		for n, id := range assetIDByName {
			if strings.ToLower(n) == singular {
				return id
			}
		}
	}
	return 0
}

func resolveLayoutWithAssets(rawLayout string, assetIDByName map[string]int) string {
	if rawLayout == "" || rawLayout == "{}" {
		return "[]"
	}
	var items []layoutItem
	if err := json.Unmarshal([]byte(rawLayout), &items); err != nil {
		return "[]"
	}
	for i := range items {
		if items[i].AssetID == 0 {
			items[i].AssetID = findAssetID(assetIDByName, items[i].Name)
		}
		if items[i].Quantity <= 0 {
			items[i].Quantity = 1
		}
	}
	return layoutJSON(items)
}
