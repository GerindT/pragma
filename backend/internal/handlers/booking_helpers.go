package handlers

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/availability"
	"github.com/pyramid-backstage/backend/internal/models"
	ws2 "github.com/pyramid-backstage/backend/internal/ws"
)

// validateBookingSlots returns false and conflicts if space/slots overlap existing bookings.
func validateBookingSlots(ctx context.Context, db *pgxpool.Pool, spaceID, excludeEventID int, slots []models.EventSlot) (bool, []availability.Conflict) {
	if spaceID == 0 || len(slots) == 0 {
		return true, nil
	}
	return availability.CheckSpaceFree(ctx, db, spaceID, excludeEventID, slots)
}

func broadcastConflictAlert(spaceID int, spaceName, date, message string, eventIDs []int) {
	data, _ := json.Marshal(map[string]interface{}{
		"space_id": spaceID, "space_name": spaceName, "date": date,
		"message": message, "event_ids": eventIDs,
	})
	ws2.Broadcast(ws2.Message{Type: "conflict_alert", Data: data})
}

func broadcastInventoryUpdate(assetID int, message string) {
	data, _ := json.Marshal(map[string]interface{}{
		"asset_id": assetID, "message": message,
	})
	ws2.Broadcast(ws2.Message{Type: "inventory_update", Data: data})
}

func checkAndBroadcastConflicts(ctx context.Context, db *pgxpool.Pool, spaceID, excludeEventID int, slots []models.EventSlot) {
	if spaceID == 0 {
		return
	}
	ok, conflicts := availability.CheckSpaceFree(ctx, db, spaceID, excludeEventID, slots)
	if ok || len(conflicts) == 0 {
		return
	}
	for _, c := range conflicts {
		msg := "Scheduling conflict detected"
		if len(c.EventNames) > 0 {
			msg = c.EventNames[0] + " overlaps on " + c.Date
		}
		broadcastConflictAlert(c.SpaceID, c.SpaceName, c.Date, msg, c.EventIDs)
	}
}
