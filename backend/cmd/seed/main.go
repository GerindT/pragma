package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/pyramid-backstage/backend/internal/db"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	force := flag.Bool("force", false, "Wipe all data and reseed (required)")
	flag.Parse()
	if !*force {
		log.Fatal("Destructive reseed: pass -force to confirm")
	}

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file, using system env")
	}

	pool, err := db.Connect()
	if err != nil {
		log.Fatalf("DB connect failed: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(pool); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	ctx := context.Background()
	clearAll(ctx, pool)

	userIDByEmail := seedUsers(ctx, pool)
	floorIDByName := seedFloors(ctx, pool)
	assetIDByName := seedAssets(ctx, pool)
	spaceIDByName := seedSpaces(ctx, pool, floorIDByName, assetIDByName)
	eventIDs, eventMeta := seedEvents(ctx, pool, spaceIDByName, userIDByEmail, assetIDByName)
	slotCount := seedEventSlots(ctx, pool, eventIDs, eventMeta, spaceIDByName)
	taskCount := seedTasks(ctx, pool, eventIDs, eventMeta)
	eaCount := seedEventAssets(ctx, pool, eventIDs, eventMeta, assetIDByName)
	deployCount := seedDeployments(ctx, pool, eventIDs, eventMeta, spaceIDByName, assetIDByName)
	movCount := seedAssetMovements(ctx, pool, assetIDByName, eventIDs, eventMeta)
	auditCount := seedAuditLogs(ctx, pool, userIDByEmail)

	fmt.Println("\nSeed complete!")
	fmt.Printf("  %d floors, %d spaces, %d assets, %d events\n",
		len(floorIDByName), len(spaceIDByName), len(assetIDByName), len(eventMeta))
	fmt.Printf("  %d event slots, %d tasks, %d event_assets, %d deployments, %d asset_movements, %d audit_logs\n",
		slotCount, taskCount, eaCount, deployCount, movCount, auditCount)
	fmt.Println("\n  Staff logins:")
	fmt.Println("    admin@pyramid.al / admin123")
	fmt.Println("    manager@pyramid.al / manager123")
	fmt.Println("    staff@pyramid.al / staff123")
	fmt.Println("  Customer logins:")
	fmt.Println("    john@example.com / customer123")
	fmt.Println("    jane@example.com / customer123")
	fmt.Println("    bob@example.com / customer123")
}

func clearAll(ctx context.Context, pool *pgxpool.Pool) {
	fmt.Println("Clearing existing data...")
	tables := []string{
		"event_assets", "event_slots", "asset_movements", "tasks", "audit_logs",
		"active_sessions", "login_attempts", "events", "space_slots", "assets", "spaces", "floors", "users",
	}
	for _, t := range tables {
		if _, err := pool.Exec(ctx, "DELETE FROM "+t); err != nil {
			log.Printf("  WARN: DELETE FROM %s: %v", t, err)
		}
	}
	seqs := []string{
		"users_id_seq", "floors_id_seq", "spaces_id_seq", "space_slots_id_seq",
		"assets_id_seq", "events_id_seq", "event_slots_id_seq", "tasks_id_seq",
	}
	for _, s := range seqs {
		pool.Exec(ctx, "ALTER SEQUENCE IF EXISTS "+s+" RESTART WITH 1")
	}
	fmt.Println("  All data cleared, sequences reset")
}

func seedUsers(ctx context.Context, pool *pgxpool.Pool) map[string]int {
	fmt.Println("Seeding users...")
	users := []struct {
		email, password, name, role, phone, company, initials string
	}{
		{"admin@pyramid.al", "admin123", "Admin User", "admin", "", "", "AU"},
		{"manager@pyramid.al", "manager123", "Event Manager", "event_manager", "", "", "EM"},
		{"staff@pyramid.al", "staff123", "Inventory Staff", "inventory_staff", "", "", "IS"},
		{"john@example.com", "customer123", "John Doe", "customer", "+355 69 111 2222", "Doe Enterprises", "JD"},
		{"jane@example.com", "customer123", "Jane Smith", "customer", "+355 69 333 4444", "Smith & Co", "JS"},
		{"bob@example.com", "customer123", "Bob Wilson", "customer", "+355 69 555 6666", "Wilson Events", "BW"},
	}
	ids := map[string]int{}
	for _, u := range users {
		hash, _ := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		var id int
		pool.QueryRow(ctx,
			`INSERT INTO users (email, password, name, role, phone, company, avatar_initials) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
			u.email, string(hash), u.name, u.role, u.phone, u.company, u.initials).Scan(&id)
		ids[u.email] = id
	}
	fmt.Printf("  %d users\n", len(users))
	return ids
}
