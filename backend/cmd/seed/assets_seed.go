package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type assetSeed struct {
	name, category, location, status string
	quantity, available              int
}

func seedAssets(ctx context.Context, pool *pgxpool.Pool) map[string]int {
	fmt.Println("Seeding assets...")
	assets := []assetSeed{
		{"Chairs", "furniture", "Storage Room A", "available", 50, 50},
		{"Folding Tables", "furniture", "Storage Room A", "available", 20, 20},
		{"Round Tables", "furniture", "Storage Room B", "available", 10, 10},
		{"Wireless Microphones", "audio", "AV Cabinet", "available", 10, 2},
		{"Wired Microphones", "audio", "AV Cabinet", "available", 8, 8},
		{"Projectors", "visual", "AV Cabinet", "maintenance", 3, 0},
		{"LED Screens", "visual", "Storage Room B", "available", 5, 5},
		{"Whiteboards", "office", "Corridor", "available", 6, 6},
		{"Flip Charts", "office", "Corridor", "available", 8, 8},
		{"Extension Cables", "cables", "AV Cabinet", "available", 15, 15},
		{"Podiums", "furniture", "Storage Room A", "available", 4, 4},
		{"Laptops", "electronics", "IT Cabinet", "available", 5, 5},
		{"HDMI Cables", "cables", "AV Cabinet", "available", 20, 20},
		{"Stage Platforms", "furniture", "Storage Room A", "available", 6, 6},
		{"Coat Racks", "furniture", "Corridor", "available", 12, 12},
		{"Spotlights", "lighting", "AV Cabinet", "available", 8, 8},
		{"Vintage Projector", "visual", "Archive", "unavailable", 1, 0},
	}
	ids := map[string]int{}
	for _, a := range assets {
		var id int
		pool.QueryRow(ctx,
			`INSERT INTO assets (name, category, quantity, available, status) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
			a.name, a.category, a.quantity, a.available, a.status).Scan(&id)
		ids[a.name] = id
	}
	fmt.Printf("  %d assets\n", len(assets))
	return ids
}
