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
		{"Chairs", "furniture", "Storage Room A", "available", 120, 120},
		{"Folding Tables", "furniture", "Storage Room A", "available", 40, 40},
		{"Round Tables", "furniture", "Storage Room B", "available", 20, 20},
		{"Wireless Microphones", "audio", "AV Cabinet", "available", 10, 2},
		{"Wired Microphones", "audio", "AV Cabinet", "available", 12, 12},
		{"Projectors", "visual", "AV Cabinet", "maintenance", 5, 0},
		{"LED Screens", "visual", "Storage Room B", "available", 8, 8},
		{"Whiteboards", "office", "Corridor", "available", 12, 12},
		{"Flip Charts", "office", "Corridor", "available", 10, 10},
		{"Extension Cables", "cables", "AV Cabinet", "available", 20, 20},
		{"Podiums", "furniture", "Storage Room A", "available", 6, 6},
		{"Laptops", "electronics", "IT Cabinet", "available", 8, 8},
		{"HDMI Cables", "cables", "AV Cabinet", "available", 25, 25},
		{"Stage Platforms", "furniture", "Storage Room A", "available", 8, 8},
		{"Coat Racks", "furniture", "Corridor", "available", 15, 15},
		{"Spotlights", "lighting", "AV Cabinet", "available", 10, 10},
		{"Vintage Projector", "visual", "Storage", "unavailable", 1, 0},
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
