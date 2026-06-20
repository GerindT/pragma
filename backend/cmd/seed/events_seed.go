package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/db"
	"github.com/pyramid-backstage/backend/internal/inventory"
)

func seedEvents(ctx context.Context, pool *pgxpool.Pool, spaceIDByName, userIDByEmail, assetIDByName map[string]int) ([]int, []eventSeed) {
	fmt.Println("Seeding events...")
	events := demoEvents()
	ids := make([]int, len(events))
	documents := `[{"name":"contract_draft.pdf","url":"#","uploaded_at":"2026-01-10T10:00:00Z"},{"name":"floor_plan_v1.png","url":"#","uploaded_at":"2026-01-12T14:00:00Z"}]`

	for i, e := range events {
		total, breakdown := quoteFor(e)
		var spaceID *int
		if e.spaceName != "" {
			if sid, ok := spaceIDByName[e.spaceName]; ok {
				spaceID = &sid
			}
		}
		var customerID *int
		if e.customerEmail != "" {
			if uid, ok := userIDByEmail[e.customerEmail]; ok {
				customerID = &uid
			}
		}

		specialReq := fmt.Sprintf("VIP section for %s. Parking reserved.", e.clientName)
		if e.rentalApp {
			specialReq = rentalApplicationJSON(e.spaceName, e.clientCompany, e.clientEmail, e.clientPhone)
		}

		customLayoutJSON := "[]"
		if e.customLayoutPreset != "" {
			customLayoutJSON = resolveLayoutWithAssets(layoutForPreset(e.customLayoutPreset), assetIDByName)
		}

		refNumber := fmt.Sprintf("PYR-%s-%05d", time.Now().Format("2006"), i+1)
		startTS := tsOff(e.startDay, e.startHour, 0)
		endTS := tsOff(e.endDay, e.endHour, 0)

		var id int
		err := pool.QueryRow(ctx,
			`INSERT INTO events (name, description, status, start_date, end_date,
			 client_name, client_email, client_phone, client_company,
			 event_type, attendee_count, catering_required, av_required,
			 special_requirements, internal_notes, quote_total, quote_breakdown, status_label,
			 change_log, document_urls, ref_number, space_id, submitted_by_customer_id, customer_visible,
			 custom_layout_json, custom_layout_notes)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,true,$24,$25)
			 RETURNING id`,
			e.name,
			fmt.Sprintf("%s — %d attendees", e.name, e.attendees),
			e.status, startTS, endTS,
			e.clientName, e.clientEmail, e.clientPhone, e.clientCompany,
			e.eventType, e.attendees, e.catering, e.avRequired,
			specialReq, e.internalNotes, total, breakdown, e.statusLabel,
			changeLogFor(e), documents, refNumber, spaceID, customerID,
			customLayoutJSON, e.customLayoutNotes,
		).Scan(&id)
		if err != nil {
			log.Printf("  WARN: event %q: %v", e.name, err)
		}
		ids[i] = id
	}
	fmt.Printf("  %d events\n", len(events))
	return ids, events
}

func seedEventSlots(ctx context.Context, pool *pgxpool.Pool, eventIDs []int, events []eventSeed, spaceIDByName map[string]int) int {
	fmt.Println("Seeding event slots...")
	count := 0
	for i, e := range events {
		evtID := eventIDs[i]
		if evtID == 0 || e.spaceName == "" {
			continue
		}
		spaceID, ok := spaceIDByName[e.spaceName]
		if !ok {
			continue
		}
		for _, sl := range e.slots {
			_, err := pool.Exec(ctx,
				`INSERT INTO event_slots (event_id, space_id, slot_date, start_time, end_time, label)
				 VALUES ($1,$2,$3::date,$4::time,$5::time,$6)`,
				evtID, spaceID, dayOff(sl.dayOffset), sl.start, sl.end, sl.label)
			if err == nil {
				count++
			}
		}
	}
	fmt.Printf("  %d event slots\n", count)
	return count
}

func seedTasks(ctx context.Context, pool *pgxpool.Pool, eventIDs []int, events []eventSeed) int {
	fmt.Println("Seeding tasks...")
	count := 0
	for i, e := range events {
		evtID := eventIDs[i]
		if evtID == 0 {
			continue
		}

		if e.status == "pending" && (e.materialsWorkflow == "pending" || e.materialsWorkflow == "mixed") {
			pool.Exec(ctx,
				`INSERT INTO tasks (title, description, status, priority, event_id, assigned_to, due_date, created_by)
				 VALUES ($1,'Review materials request for client','pending','high',$2,'manager@pyramid.al',$3,'system')`,
				"Review materials — "+e.name, evtID, time.Now().AddDate(0, 0, 2))
			count++
		}

		switch e.status {
		case "confirmed", "in_progress":
			if e.taskTemplates {
				eventDate := time.Now().AddDate(0, 0, e.startDay)
				for _, tmpl := range db.GenerateEventTasks(e.eventType, eventDate, e.avRequired, e.catering) {
					due := db.CalculateTaskDueDate(eventDate, tmpl.DaysOffset, tmpl.HoursBefore)
					pool.Exec(ctx,
						`INSERT INTO tasks (title, description, status, priority, event_id, assigned_to, due_date, created_by)
						 VALUES ($1,'','pending','medium',$2,$3,$4,'system')`,
						tmpl.Title, evtID, tmpl.AssignedRole, due)
					count++
				}
			} else {
				tasks := []struct {
					title, assignee, status string
					dueOffset               int
				}{
					{"Setup chairs and tables — " + e.name, "staff@pyramid.al", "done", -2},
					{"Test AV equipment — " + e.name, "staff@pyramid.al", "in_progress", -1},
					{"Prepare welcome signage — " + e.name, "manager@pyramid.al", "pending", 0},
					{"Send confirmation to client — " + e.name, "manager@pyramid.al", "done", -5},
					{"Teardown and return assets — " + e.name, "staff@pyramid.al", "pending", 1},
				}
				if e.status == "in_progress" {
					tasks[1].status = "in_progress"
					tasks[2].status = "in_progress"
				}
				for _, t := range tasks {
					due := time.Now().AddDate(0, 0, t.dueOffset)
					pool.Exec(ctx,
						`INSERT INTO tasks (title, description, status, priority, event_id, assigned_to, due_date, created_by)
						 VALUES ($1,'',$2,'medium',$3,$4,$5,'system')`,
						t.title, t.status, evtID, t.assignee, due)
					count++
				}
			}
		case "done":
			pool.Exec(ctx,
				`INSERT INTO tasks (title, status, priority, event_id, assigned_to, due_date, created_by)
				 VALUES ($1,'done','medium',$2,'staff@pyramid.al',$3,'system')`,
				"Post-event cleanup — "+e.name, evtID, time.Now().AddDate(0, 0, e.endDay))
			count++
		}
	}
	fmt.Printf("  %d tasks\n", count)
	return count
}

func materialStatusFor(workflow string, idx int) string {
	switch workflow {
	case "pending":
		return "pending_approval"
	case "rejected":
		return "rejected"
	case "mixed":
		if idx%2 == 0 {
			return "pending_approval"
		}
		return "approved"
	default:
		return "approved"
	}
}

func seedEventAssets(ctx context.Context, pool *pgxpool.Pool, eventIDs []int, events []eventSeed, assetIDByName map[string]int) int {
	fmt.Println("Seeding event asset reservations...")
	count := 0

	for i, e := range events {
		if e.status != "confirmed" && e.status != "in_progress" && e.status != "done" && e.status != "pending" {
			continue
		}
		evtID := eventIDs[i]
		if evtID == 0 {
			continue
		}

		var items []struct{ asset string; qty int }
		if e.avRequired {
			items = append(items,
				struct{ asset string; qty int }{"LED Screens", 1},
				struct{ asset string; qty int }{"Wireless Microphones", 2},
			)
		}
		if e.attendees > 30 {
			items = append(items, struct{ asset string; qty int }{"Chairs", e.attendees})
		}
		if e.catering {
			items = append(items, struct{ asset string; qty int }{"Round Tables", 3})
		}
		if len(items) == 0 && e.materialsWorkflow == "pending" {
			items = append(items, struct{ asset string; qty int }{"Chairs", 20})
		}

		workflow := e.materialsWorkflow
		if workflow == "" && (e.status == "confirmed" || e.status == "in_progress" || e.status == "done") {
			workflow = "approved"
		}

		for j, item := range items {
			assetID, ok := assetIDByName[item.asset]
			if !ok {
				continue
			}
			status := materialStatusFor(workflow, j)
			_, err := pool.Exec(ctx,
				`INSERT INTO event_assets (event_id, asset_id, quantity, quantity_reserved, reserved_by, status)
				 VALUES ($1,$2,$3,$3,'staff@pyramid.al',$4)`,
				evtID, assetID, item.qty, status)
			if err == nil {
				count++
			}
		}

		_ = inventory.SyncMaterialsStatus(ctx, pool, evtID)
	}

	syncAssetAvailability(ctx, pool)
	fmt.Printf("  %d event_assets rows\n", count)
	return count
}

func syncAssetAvailability(ctx context.Context, pool *pgxpool.Pool) {
	_, err := pool.Exec(ctx, `
		UPDATE assets a SET available = GREATEST(0,
			a.quantity - COALESCE((
				SELECT SUM(COALESCE(ea.quantity_reserved, ea.quantity, 0))
				FROM event_assets ea
				JOIN events e ON e.id = ea.event_id
				WHERE ea.asset_id = a.id
				  AND ea.status IN ('approved','reserved','pending_approval')
				  AND e.status IN ('confirmed', 'in_progress', 'done', 'pending')
			), 0)
		)`)
	if err != nil {
		fmt.Printf("  WARN: sync asset availability: %v\n", err)
	}
}

func seedDeployments(ctx context.Context, pool *pgxpool.Pool, eventIDs []int, events []eventSeed, spaceIDByName, assetIDByName map[string]int) int {
	fmt.Println("Seeding event asset deployments...")
	count := 0
	chairID := assetIDByName["Chairs"]
	micID := assetIDByName["Wireless Microphones"]
	screenID := assetIDByName["LED Screens"]

	for i, e := range events {
		evtID := eventIDs[i]
		if evtID == 0 || e.spaceName == "" {
			continue
		}
		spaceID, ok := spaceIDByName[e.spaceName]
		if !ok {
			continue
		}

		slotDate := dayOff(e.startDay)
		slotLabel := "Morning"
		if len(e.slots) > 0 {
			slotDate = dayOff(e.slots[0].dayOffset)
			slotLabel = e.slots[0].label
		}

		switch e.status {
		case "in_progress":
			// Live broadcast — chairs and mics deployed now
			for _, dep := range []struct {
				assetID, qty int
			}{{chairID, 40}, {micID, 2}, {screenID, 1}} {
				if dep.assetID == 0 {
					continue
				}
				_, err := pool.Exec(ctx,
					`INSERT INTO event_asset_deployments (event_id, asset_id, space_id, slot_date, slot_label, quantity, status, deployed_by)
					 VALUES ($1,$2,$3,$4::date,$5,$6,'deployed','staff@pyramid.al')`,
					evtID, dep.assetID, spaceID, slotDate, slotLabel, dep.qty)
				if err == nil {
					count++
				}
			}
		case "confirmed":
			if e.name == "UX Design Workshop" || e.name == "NGO Networking Evening" {
				_, err := pool.Exec(ctx,
					`INSERT INTO event_asset_deployments (event_id, asset_id, space_id, slot_date, slot_label, quantity, status, deployed_by)
					 VALUES ($1,$2,$3,$4::date,$5,$6,'deployed','staff@pyramid.al')`,
					evtID, chairID, spaceID, slotDate, slotLabel, 30)
				if err == nil {
					count++
				}
			}
		case "done":
			// Past event — fully returned
			_, err := pool.Exec(ctx,
				`INSERT INTO event_asset_deployments (event_id, asset_id, space_id, slot_date, slot_label, quantity, status, deployed_by, returned_at, returned_by, returned_quantity)
				 VALUES ($1,$2,$3,$4::date,$5,$6,'returned','staff@pyramid.al',NOW(),'staff@pyramid.al',$6)`,
				evtID, chairID, spaceID, slotDate, slotLabel, 50)
			if err == nil {
				count++
			}
		}
	}
	fmt.Printf("  %d deployments\n", count)
	return count
}

func seedAssetMovements(ctx context.Context, pool *pgxpool.Pool, assetIDByName map[string]int, eventIDs []int, events []eventSeed) int {
	fmt.Println("Seeding asset movements...")
	count := 0
	chairID := assetIDByName["Chairs"]
	micID := assetIDByName["Wireless Microphones"]

	for i, e := range events {
		if e.status != "done" && e.status != "in_progress" {
			continue
		}
		evtID := eventIDs[i]
		if evtID == 0 {
			continue
		}
		loc := e.spaceName
		if loc == "" {
			loc = "A13"
		}
		_, err := pool.Exec(ctx,
			`INSERT INTO asset_movements (asset_id, from_location, to_location, moved_by, reason, event_id)
			 VALUES ($1,'Storage Room A',$2,'staff@pyramid.al',$3,$4)`,
			chairID, loc, "Setup for "+e.name, evtID)
		if err == nil {
			count++
		}
		if e.avRequired && micID > 0 {
			_, err = pool.Exec(ctx,
				`INSERT INTO asset_movements (asset_id, from_location, to_location, moved_by, reason, event_id)
				 VALUES ($1,'AV Cabinet',$2,'staff@pyramid.al',$3,$4)`,
				micID, loc, "AV prep — "+e.name, evtID)
			if err == nil {
				count++
			}
		}
	}
	fmt.Printf("  %d asset movements\n", count)
	return count
}

func seedAuditLogs(ctx context.Context, pool *pgxpool.Pool, userIDByEmail map[string]int) int {
	fmt.Println("Seeding audit logs...")
	entries := []struct {
		email, role, action, entityType string
		entityID                          int
		details                           string
	}{
		{"admin@pyramid.al", "admin", "login", "user", userIDByEmail["admin@pyramid.al"], `{"method":"password"}`},
		{"manager@pyramid.al", "event_manager", "event_created", "event", 1, `{"source":"seed"}`},
		{"manager@pyramid.al", "event_manager", "quote_sent", "event", 12, `{"total":4200}`},
		{"staff@pyramid.al", "inventory_staff", "asset_moved", "asset", 1, `{"to":"A4"}`},
	}
	count := 0
	for _, e := range entries {
		uid := userIDByEmail[e.email]
		_, err := pool.Exec(ctx,
			`INSERT INTO audit_logs (user_id, user_email, user_role, action, entity_type, entity_id, details)
			 VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb)`,
			uid, e.email, e.role, e.action, e.entityType, e.entityID, e.details)
		if err == nil {
			count++
		}
	}
	fmt.Printf("  %d audit logs\n", count)
	return count
}
