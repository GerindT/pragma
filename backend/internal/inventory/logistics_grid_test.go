package inventory

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestLogisticsGridIncludesReservedMaterials(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://pyramid:pyramid_secret@localhost:5433/pyramid_backstage?sslmode=disable"
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Skip("database not available:", err)
	}
	defer pool.Close()

	from, _ := time.Parse("2006-01-02", "2026-06-15")
	to, _ := time.Parse("2006-01-02", "2026-06-28")
	payload, err := LogisticsGrid(ctx, pool, from, to, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(payload.Cells) == 0 {
		t.Fatal("expected reserved chair cells in range, got none")
	}
	foundA1 := false
	for _, c := range payload.Cells {
		if c.SpaceID == 1 && c.Date == "2026-06-25" && c.Planned > 0 {
			foundA1 = true
		}
	}
	if !foundA1 {
		t.Fatal("expected planned chairs for A1 on 2026-06-25")
	}
}
