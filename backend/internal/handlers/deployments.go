package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pyramid-backstage/backend/internal/eventsutil"
	"github.com/pyramid-backstage/backend/internal/inventory"
	ws2 "github.com/pyramid-backstage/backend/internal/ws"
)

func (h *EventHandler) ListDeployments(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	list, err := inventory.ListDeploymentsForEvent(c.Request.Context(), h.db, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if list == nil {
		list = []inventory.Deployment{}
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (h *EventHandler) CreateDeployment(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		AssetID   int    `json:"asset_id"`
		SpaceID   int    `json:"space_id"`
		SlotDate  string `json:"slot_date"`
		SlotLabel string `json:"slot_label"`
		Quantity  int    `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.AssetID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "asset_id required"})
		return
	}
	if req.SpaceID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "space_id required — assign a space before deploying"})
		return
	}
	email := userEmailFromContext(c)
	ctx := c.Request.Context()
	d, err := inventory.CreateDeployment(ctx, h.db, id, inventory.DeployRequest{
		AssetID: req.AssetID, SpaceID: req.SpaceID,
		SlotDate: req.SlotDate, SlotLabel: req.SlotLabel, Quantity: req.Quantity,
	}, email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = eventsutil.AppendChangeLogEntry(ctx, h.db, id, map[string]interface{}{
		"action": "material_deployed", "timestamp": time.Now().UTC().Format(time.RFC3339),
		"user": email, "asset_id": req.AssetID, "quantity": req.Quantity,
	})
	msgData, _ := json.Marshal(map[string]interface{}{"event_id": id, "asset_id": req.AssetID})
	ws2.Broadcast(ws2.Message{Type: "materials_deployed", Data: msgData})
	c.JSON(http.StatusCreated, gin.H{"data": d})
}

func (h *EventHandler) ReturnDeployments(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		DeploymentIDs []int  `json:"deployment_ids"`
		Returns       []struct {
			DeploymentID int    `json:"deployment_id"`
			Quantity     int    `json:"quantity"`
			Note         string `json:"note"`
		} `json:"returns"`
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	ctx := c.Request.Context()
	email := userEmailFromContext(c)

	var items []inventory.ReturnRequest
	if len(req.Returns) > 0 {
		for _, r := range req.Returns {
			items = append(items, inventory.ReturnRequest{
				DeploymentID: r.DeploymentID,
				Quantity:     r.Quantity,
				Note:         r.Note,
			})
		}
	} else if len(req.DeploymentIDs) > 0 {
		for _, depID := range req.DeploymentIDs {
			items = append(items, inventory.ReturnRequest{DeploymentID: depID})
		}
	}

	n, err := inventory.ReturnDeployments(ctx, h.db, id, items, email, req.Reason)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if n > 0 {
		_ = eventsutil.AppendChangeLogEntry(ctx, h.db, id, map[string]interface{}{
			"action": "material_returned", "timestamp": time.Now().UTC().Format(time.RFC3339),
			"user": email, "count": n,
		})
		msgData, _ := json.Marshal(map[string]interface{}{"event_id": id, "count": n})
		ws2.Broadcast(ws2.Message{Type: "materials_returned", Data: msgData})
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"returned": n}})
}
