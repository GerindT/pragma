package handlers

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/audit"
	"github.com/pyramid-backstage/backend/internal/eventsutil"
	"github.com/pyramid-backstage/backend/internal/inventory"
	"github.com/pyramid-backstage/backend/internal/layoututil"
	"github.com/pyramid-backstage/backend/internal/models"
	"github.com/pyramid-backstage/backend/internal/ws"
)

type CustomerHandler struct{ db *pgxpool.Pool }

func RegisterCustomerRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &CustomerHandler{db: db}

	// All customer routes now use the unified AuthRequired middleware
	protected := r.Group("/customer")
	{
		protected.GET("/me", h.Me)
		protected.PUT("/me", h.UpdateMe)
		protected.POST("/requests", h.CreateRequest)
		protected.GET("/requests", h.ListRequests)
		protected.GET("/requests/:ref", h.GetRequest)
	}
}

// GET /customer/me (protected)
func (h *CustomerHandler) Me(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var user models.User
	err := h.db.QueryRow(c.Request.Context(),
		`SELECT id, name, email, role,
		        COALESCE(phone,''), COALESCE(company,''), COALESCE(is_verified, false),
		        COALESCE(is_active, true),
		        COALESCE(last_login_at, 'epoch'::timestamptz), COALESCE(login_count, 0),
		        created_at, COALESCE(updated_at, created_at)
		 FROM users WHERE id=$1 AND role='customer'`, userID,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Role,
		&user.Phone, &user.Company, &user.IsVerified,
		&user.IsActive,
		&user.LastLoginAt, &user.LoginCount,
		&user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "customer not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": user})
}

// PUT /customer/me (protected)
func (h *CustomerHandler) UpdateMe(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req struct {
		Name    string `json:"name"`
		Phone   string `json:"phone"`
		Company string `json:"company"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	err := h.db.QueryRow(c.Request.Context(),
		`UPDATE users
		 SET name=COALESCE(NULLIF($1,''), name),
		     phone=COALESCE(NULLIF($2,''), phone),
		     company=COALESCE(NULLIF($3,''), company),
		     updated_at=NOW()
		 WHERE id=$4 AND role='customer'
		 RETURNING id, name, email, role,
		           COALESCE(phone,''), COALESCE(company,''), COALESCE(is_verified, false),
		           COALESCE(is_active, true),
		           COALESCE(last_login_at, 'epoch'::timestamptz), COALESCE(login_count, 0),
		           created_at, COALESCE(updated_at, created_at)`,
		req.Name, req.Phone, req.Company, userID,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Role,
		&user.Phone, &user.Company, &user.IsVerified,
		&user.IsActive,
		&user.LastLoginAt, &user.LoginCount,
		&user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": user})
}

// POST /customer/requests (protected)
func (h *CustomerHandler) CreateRequest(c *gin.Context) {
	userID, _ := c.Get("user_id")
	userEmail, _ := c.Get("user_email")

	var req models.CustomerRequestInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date format, use YYYY-MM-DD"})
		return
	}
	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_date format, use YYYY-MM-DD"})
		return
	}

	// Generate unique ref_number
	refNumber := fmt.Sprintf("PYR-%s-%05d", time.Now().Format("2006"), rand.Intn(99999))

	spaceID := 0
	if req.SpaceID != nil {
		spaceID = *req.SpaceID
	}
	ctx := c.Request.Context()
	if spaceID > 0 && len(req.Slots) > 0 {
		ok, conflicts := validateBookingSlots(ctx, h.db, spaceID, 0, req.Slots)
		if !ok {
			c.JSON(http.StatusConflict, gin.H{"error": "selected slots conflict with an existing booking", "conflicts": conflicts})
			return
		}
	}

	customLayoutJSON := "[]"
	if len(req.CustomLayoutJSON) > 0 && string(req.CustomLayoutJSON) != "null" {
		normalized, err := layoututil.NormalizeAndValidate(ctx, h.db, req.CustomLayoutJSON)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		customLayoutJSON = normalized
	}

	var eventID int
	err = h.db.QueryRow(c.Request.Context(),
		`INSERT INTO events (
			name, description, event_type, start_date, end_date, attendee_count,
			av_required, catering_required, special_requirements,
			custom_layout_json, custom_layout_notes,
			status_label, status, customer_visible, submitted_by_customer_id,
			ref_number, client_email, space_id, client_name, client_phone, client_company
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)
		RETURNING id`,
		req.Name, req.SpecialRequirements, req.EventType, startDate, endDate, req.AttendeeCount,
		req.AVRequired, req.CateringRequired, req.SpecialRequirements,
		customLayoutJSON, req.CustomLayoutNotes,
		"Inquiry", "draft", true, userID,
		refNumber, userEmail, req.SpaceID, req.ContactName, req.Phone, req.Company,
	).Scan(&eventID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create request: " + err.Error()})
		return
	}

	// Persist per-day slot reservations and tighten the event window to the booked dates.
	if minD, maxD := eventsutil.InsertEventSlots(ctx, h.db, eventID, spaceID, req.Slots); minD != nil && maxD != nil {
		_, _ = h.db.Exec(ctx, `UPDATE events SET start_date=$1, end_date=$2 WHERE id=$3`, *minD, *maxD, eventID)
	}

	_ = inventory.ProposeEventMaterials(ctx, h.db, eventID, req.AttendeeCount, req.CateringRequired, req.AVRequired, userEmail.(string))
	msgData2, _ := json.Marshal(map[string]interface{}{"event_id": eventID, "message": "materials proposed"})
	ws.Broadcast(ws.Message{Type: "materials_pending", Data: msgData2})

	checkAndBroadcastConflicts(ctx, h.db, spaceID, eventID, req.Slots)

	// Audit
	audit.LogAudit(h.db, c, 0, userEmail.(string), "customer", "event_created", "event", eventID,
		fmt.Sprintf(`{"name":"%s","ref_number":"%s"}`, req.Name, refNumber),
		c.ClientIP(), c.GetHeader("User-Agent"))

	// WebSocket broadcast
	eventData, _ := json.Marshal(map[string]interface{}{
		"id":          eventID,
		"ref_number":  refNumber,
		"name":        req.Name,
		"status_label": "Inquiry",
		"user_id":     userID,
	})
	ws.Broadcast(ws.Message{
		Type: "new_event_request",
		Data: json.RawMessage(eventData),
	})

	c.JSON(http.StatusCreated, gin.H{
		"data": gin.H{
			"id":         eventID,
			"ref_number": refNumber,
			"message":    "Event request submitted successfully",
		},
	})
}

// GET /customer/requests (protected)
func (h *CustomerHandler) ListRequests(c *gin.Context) {
	userID, _ := c.Get("user_id")

	rows, err := h.db.Query(c.Request.Context(),
		`SELECT e.id, e.name, COALESCE(e.event_type,'') AS event_type,
		        e.start_date, e.end_date,
		        COALESCE(e.attendee_count,0) AS attendee_count,
		        COALESCE(e.status_label,'') AS status_label, e.status,
		        COALESCE(e.ref_number,'') AS ref_number,
		        COALESCE(e.customer_visible,true) AS customer_visible,
		        COALESCE(s.name,'') AS space_name,
		        COALESCE(e.quote_total,0) AS quote_total,
		        e.created_at, e.updated_at
		 FROM events e
		 LEFT JOIN spaces s ON s.id = e.space_id
		 WHERE e.submitted_by_customer_id=$1
		 ORDER BY e.created_at DESC`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type requestItem struct {
		ID              int        `json:"id"`
		Name            string     `json:"name"`
		EventType       string     `json:"event_type"`
		StartDate       *time.Time `json:"start_date"`
		EndDate         *time.Time `json:"end_date"`
		AttendeeCount   int        `json:"attendee_count"`
		StatusLabel     string     `json:"status_label"`
		Status          string     `json:"status"`
		RefNumber       string     `json:"ref_number"`
		CustomerVisible bool       `json:"customer_visible"`
		SpaceName       string     `json:"space_name"`
		QuoteTotal      float64    `json:"quote_total"`
		CreatedAt       time.Time  `json:"created_at"`
		UpdatedAt       time.Time  `json:"updated_at"`
	}

	var requests []requestItem
	for rows.Next() {
		var item requestItem
		if err := rows.Scan(&item.ID, &item.Name, &item.EventType,
			&item.StartDate, &item.EndDate, &item.AttendeeCount,
			&item.StatusLabel, &item.Status, &item.RefNumber,
			&item.CustomerVisible, &item.SpaceName, &item.QuoteTotal,
			&item.CreatedAt, &item.UpdatedAt); err != nil {
			continue
		}
		requests = append(requests, item)
	}

	if requests == nil {
		requests = []requestItem{}
	}

	c.JSON(http.StatusOK, gin.H{"data": requests, "total": len(requests)})
}

// GET /customer/requests/:ref (protected)
func (h *CustomerHandler) GetRequest(c *gin.Context) {
	userID, _ := c.Get("user_id")
	ref := c.Param("ref")

	var item struct {
		ID                 int        `json:"id"`
		Name               string     `json:"name"`
		Description        *string    `json:"description"`
		EventType          string     `json:"event_type"`
		StartDate          *time.Time `json:"start_date"`
		EndDate            *time.Time `json:"end_date"`
		AttendeeCount      int        `json:"attendee_count"`
		AVRequired         bool       `json:"av_required"`
		CateringRequired   bool       `json:"catering_required"`
		SpecialRequirements string   `json:"special_requirements"`
		StatusLabel        string     `json:"status_label"`
		Status             string     `json:"status"`
		RefNumber          string     `json:"ref_number"`
		CustomerVisible    bool       `json:"customer_visible"`
		SpaceName          string     `json:"space_name"`
		QuoteTotal         float64    `json:"quote_total"`
		CreatedAt          time.Time  `json:"created_at"`
		UpdatedAt          time.Time  `json:"updated_at"`
	}

	err := h.db.QueryRow(c.Request.Context(),
		`SELECT e.id, e.name, e.description,
		        COALESCE(e.event_type,'') AS event_type,
		        e.start_date, e.end_date,
		        COALESCE(e.attendee_count,0) AS attendee_count,
		        COALESCE(e.av_required,false) AS av_required,
		        COALESCE(e.catering_required,false) AS catering_required,
		        COALESCE(e.special_requirements,'') AS special_requirements,
		        COALESCE(e.status_label,'') AS status_label, e.status,
		        COALESCE(e.ref_number,'') AS ref_number,
		        COALESCE(e.customer_visible,true) AS customer_visible,
		        COALESCE(s.name,'') AS space_name,
		        COALESCE(e.quote_total,0) AS quote_total,
		        e.created_at, e.updated_at
		 FROM events e
		 LEFT JOIN spaces s ON s.id = e.space_id
		 WHERE e.ref_number=$1 AND e.submitted_by_customer_id=$2`,
		ref, userID,
	).Scan(&item.ID, &item.Name, &item.Description, &item.EventType,
		&item.StartDate, &item.EndDate, &item.AttendeeCount,
		&item.AVRequired, &item.CateringRequired, &item.SpecialRequirements,
		&item.StatusLabel, &item.Status, &item.RefNumber,
		&item.CustomerVisible, &item.SpaceName, &item.QuoteTotal,
		&item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "request not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": item})
}
