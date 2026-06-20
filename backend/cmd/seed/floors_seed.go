package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func seedFloors(ctx context.Context, pool *pgxpool.Pool) map[string]int {
	fmt.Println("Seeding floors...")
	floors := []struct {
		name, imageURL, status string
		level, order           int
	}{
		{"Ground Floor", "/api/uploads/floors/ground.png", "active", 0, 0},
		{"Exterior Boxes", "/api/uploads/floors/exterior.png", "active", -1, 1},
	}
	ids := map[string]int{}
	for _, f := range floors {
		var id int
		pool.QueryRow(ctx,
			`INSERT INTO floors (name, level, image_url, display_order, status) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
			f.name, f.level, f.imageURL, f.order, f.status).Scan(&id)
		ids[f.name] = id
	}
	fmt.Printf("  %d floors\n", len(floors))
	return ids
}
