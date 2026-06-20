package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyramid-backstage/backend/internal/availability"
	"github.com/pyramid-backstage/backend/internal/eventsutil"
	"github.com/pyramid-backstage/backend/internal/inventory"
	"github.com/pyramid-backstage/backend/internal/layoututil"
	"github.com/pyramid-backstage/backend/internal/matching"
	"github.com/pyramid-backstage/backend/internal/models"
	ws2 "github.com/pyramid-backstage/backend/internal/ws"
)

type PublicHandler struct{ db *pgxpool.Pool }

func RegisterPublicRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &PublicHandler{db: db}
	spaces := r.Group("/public/spaces")
	{
		spaces.GET("", h.ListSpaces)
		spaces.GET("/available", h.AvailableSpaces)
		spaces.GET("/match", h.MatchSpaces)
		spaces.GET("/:id", h.SpaceDetail)
		spaces.GET("/:id/availability", h.SpaceAvailability)
		spaces.GET("/:id/slots", h.SpaceSlotAvailability)
		spaces.POST("/:id/check-slots", h.CheckSlots)
		spaces.GET("/:id/layout-assets", h.LayoutAssets)
		spaces.POST("/:id/check-layout", h.CheckLayout)
	}
	floors := r.Group("/public/floors")
	{
		floors.GET("", h.ListFloors)
		floors.GET("/:id", h.FloorDetail)
	}
	r.GET("/public/availability", h.DateAvailability)
	r.GET("/public/track/:ref", h.TrackRequest)
	r.POST("/public/requests", h.GuestSubmitRequest)
}

func (h *PublicHandler) ListSpaces(c *gin.Context) {
	rows, err := h.db.Query(c.Request.Context(),
		`SELECT id, name, capacity, floor, status, COALESCE(shape,'rect'), COALESCE(layout_json,'{}')
		 FROM spaces WHERE status='available' ORDER BY name`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type spaceItem struct {
		ID int `json:"id"`; Name string `json:"name"`; Capacity int `json:"capacity"`; Floor int `json:"floor"`; Status string `json:"status"`
		Shape string `json:"shape"`; LayoutJSON string `json:"layout_json"`
	}
	var spaces []spaceItem
	for rows.Next() {
		var s spaceItem
		if err := rows.Scan(&s.ID, &s.Name, &s.Capacity, &s.Floor, &s.Status, &s.Shape, &s.LayoutJSON); err != nil { continue }
		spaces = append(spaces, s)
	}
	if spaces == nil { spaces = []spaceItem{} }
	c.JSON(http.StatusOK, gin.H{"data": spaces, "total": len(spaces)})
}

func (h *PublicHandler) AvailableSpaces(c *gin.Context) {
	dateStr := c.DefaultQuery("date", "")
	attendeesStr := c.DefaultQuery("attendees", "0")
	attendees, _ := strconv.Atoi(attendeesStr)

	rows, err := h.db.Query(c.Request.Context(),
		`SELECT id, name, capacity, floor, status FROM spaces WHERE capacity >= $1 AND status='available' ORDER BY capacity ASC`, attendees)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type spaceItem struct {
		ID int `json:"id"`; Name string `json:"name"`; Capacity int `json:"capacity"`; Floor int `json:"floor"`; Status string `json:"status"`
		Available bool `json:"available"`
	}
	var spaces []spaceItem
	bookedSpaceIDs := map[int]bool{}

	if dateStr != "" {
		if ids, err := availability.FullyBookedSpaceIDsForDate(c.Request.Context(), h.db, dateStr); err == nil {
			for _, sid := range ids {
				bookedSpaceIDs[sid] = true
			}
		}
	}

	for rows.Next() {
		var s spaceItem
		if err := rows.Scan(&s.ID, &s.Name, &s.Capacity, &s.Floor, &s.Status); err != nil {
			continue
		}
		s.Available = !bookedSpaceIDs[s.ID]
		spaces = append(spaces, s)
	}
	if spaces == nil {
		spaces = []spaceItem{}
	}
	c.JSON(http.StatusOK, gin.H{"data": spaces, "total": len(spaces), "date": dateStr})
}

func (h *PublicHandler) MatchSpaces(c *gin.Context) {
	dateStr := c.DefaultQuery("date", "")
	attendeesStr := c.DefaultQuery("attendees", "0")
	attendees, _ := strconv.Atoi(attendeesStr)
	avRequired := c.Query("av") == "true" || c.Query("av") == "1"
	cateringRequired := c.Query("catering") == "true" || c.Query("catering") == "1"

	booked := map[int]bool{}
	if dateStr != "" {
		if ids, err := availability.FullyBookedSpaceIDsForDate(c.Request.Context(), h.db, dateStr); err == nil {
			for _, sid := range ids {
				booked[sid] = true
			}
		}
	}

	matches, err := matching.ScoreSpaces(c.Request.Context(), h.db, attendees, avRequired, cateringRequired, booked)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if matches == nil {
		matches = []matching.SpaceMatch{}
	}
	c.JSON(http.StatusOK, gin.H{"data": matches, "date": dateStr, "attendees": attendees})
}

// CheckSlots validates proposed slots against existing bookings (pre-submit).
func (h *PublicHandler) CheckSlots(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid space id"})
		return
	}
	var req struct {
		Slots []models.EventSlot `json:"slots"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ok, conflicts := validateBookingSlots(c.Request.Context(), h.db, id, 0, req.Slots)
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"free": ok, "conflicts": conflicts}})
}

func (h *PublicHandler) LayoutAssets(c *gin.Context) {
	_, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid space id"})
		return
	}

	rows, err := h.db.Query(c.Request.Context(),
		`SELECT id, name, category, quantity, available
		 FROM assets WHERE status = 'available'
		 ORDER BY category, name`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type assetRow struct {
		ID        int    `json:"id"`
		Name      string `json:"name"`
		Category  string `json:"category"`
		Quantity  int    `json:"quantity"`
		Available int    `json:"available"`
	}
	var assets []assetRow
	for rows.Next() {
		var a assetRow
		if err := rows.Scan(&a.ID, &a.Name, &a.Category, &a.Quantity, &a.Available); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		assets = append(assets, a)
	}
	if assets == nil {
		assets = []assetRow{}
	}
	c.JSON(http.StatusOK, gin.H{"data": assets})
}

func (h *PublicHandler) CheckLayout(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid space id"})
		return
	}
	_ = id

	var req struct {
		Slots       []models.EventSlot `json:"slots"`
		LayoutItems json.RawMessage    `json:"layout_items"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	normalized, err := layoututil.NormalizeAndValidate(c.Request.Context(), h.db, req.LayoutItems)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	items, _ := layoututil.ParseItems(normalized)
	fromDate, toDate := "", ""
	if len(req.Slots) > 0 {
		fromDate = req.Slots[0].Date
		toDate = req.Slots[0].Date
		for _, s := range req.Slots {
			if s.Date < fromDate {
				fromDate = s.Date
			}
			if s.Date > toDate {
				toDate = s.Date
			}
		}
	} else {
		today := time.Now().Format("2006-01-02")
		fromDate, toDate = today, today
	}

	warnings, err := layoututil.CheckAvailability(c.Request.Context(), h.db, items, fromDate, toDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"ok": len(warnings) == 0, "warnings": warnings}})
}

func (h *PublicHandler) SpaceAvailability(c *gin.Context) {
	spaceID, err := strconv.Atoi(c.Param("id"))
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":"invalid space id"}); return }

	monthStr := c.DefaultQuery("month", "")
	now := time.Now()
	if monthStr != "" {
		if m, err := strconv.Atoi(strings.TrimPrefix(monthStr, "0")); err == nil && m >= 1 && m <= 12 {
			now = time.Date(now.Year(), time.Month(m), 1, 0, 0, 0, 0, time.UTC)
		} else if t, err := time.Parse("2006-01-02", monthStr); err == nil {
			now = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
		} else if t, err := time.Parse("2006-01", monthStr); err == nil {
			now = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
		}
	}
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, -1)

	bookedDates, err := availability.FullyBookedDatesForSpace(c.Request.Context(), h.db, spaceID, monthStart, monthEnd)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if bookedDates == nil {
		bookedDates = []string{}
	}
	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"space_id":     spaceID,
			"booked_dates": bookedDates,
			"available":    len(bookedDates) == 0,
		},
	})
}

type publicFloor struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Level        int    `json:"level"`
	ImageURL     string `json:"image_url"`
	DisplayOrder int    `json:"display_order"`
}

type publicSpace struct {
	ID            int                `json:"id"`
	Name          string             `json:"name"`
	Capacity      int                `json:"capacity"`
	Floor         int                `json:"floor"`
	FloorID       *int               `json:"floor_id"`
	Status        string             `json:"status"`
	RegionJSON    string             `json:"region_json"`
	Amenities     json.RawMessage    `json:"amenities"`
	Shape         string             `json:"shape"`
	Images        json.RawMessage    `json:"images"`
	Documents     json.RawMessage    `json:"documents"`
	AvailableFrom *string            `json:"available_from"`
	AvailableTo   *string            `json:"available_to"`
	LayoutJSON    string             `json:"layout_json"`
	Slots         []models.SpaceSlot `json:"slots"`
}

func (h *PublicHandler) ListFloors(c *gin.Context) {
	rows, err := h.db.Query(c.Request.Context(),
		`SELECT id, name, level, COALESCE(image_url,''), display_order
		 FROM floors WHERE status='active' ORDER BY display_order ASC, id ASC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	floors := []publicFloor{}
	for rows.Next() {
		var f publicFloor
		if err := rows.Scan(&f.ID, &f.Name, &f.Level, &f.ImageURL, &f.DisplayOrder); err != nil {
			continue
		}
		floors = append(floors, f)
	}
	c.JSON(http.StatusOK, gin.H{"data": floors, "total": len(floors)})
}

func (h *PublicHandler) FloorDetail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid floor id"})
		return
	}

	var f publicFloor
	err = h.db.QueryRow(c.Request.Context(),
		`SELECT id, name, level, COALESCE(image_url,''), display_order
		 FROM floors WHERE id=$1`, id).
		Scan(&f.ID, &f.Name, &f.Level, &f.ImageURL, &f.DisplayOrder)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "floor not found"})
		return
	}

	rows, err := h.db.Query(c.Request.Context(),
		`SELECT id, name, capacity, floor, floor_id, status, COALESCE(region_json,''), COALESCE(amenities,'[]'), COALESCE(shape,'rect'), COALESCE(layout_json,'{}')
		 FROM spaces WHERE floor_id=$1 ORDER BY name`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	spaces := []publicSpace{}
	for rows.Next() {
		var s publicSpace
		if err := rows.Scan(&s.ID, &s.Name, &s.Capacity, &s.Floor, &s.FloorID, &s.Status, &s.RegionJSON, &s.Amenities, &s.Shape, &s.LayoutJSON); err != nil {
			continue
		}
		spaces = append(spaces, s)
	}

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"floor": f, "spaces": spaces}})
}

func (h *PublicHandler) SpaceDetail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid space id"})
		return
	}
	var s publicSpace
	err = h.db.QueryRow(c.Request.Context(),
		`SELECT id, name, capacity, floor, floor_id, status, COALESCE(region_json,''), COALESCE(amenities,'[]'),
		        COALESCE(shape,'rect'), COALESCE(images,'[]'), COALESCE(documents,'[]'),
		        TO_CHAR(available_from,'YYYY-MM-DD'), TO_CHAR(available_to,'YYYY-MM-DD'), COALESCE(layout_json,'{}')
		 FROM spaces WHERE id=$1`, id).
		Scan(&s.ID, &s.Name, &s.Capacity, &s.Floor, &s.FloorID, &s.Status, &s.RegionJSON, &s.Amenities,
			&s.Shape, &s.Images, &s.Documents, &s.AvailableFrom, &s.AvailableTo, &s.LayoutJSON)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "space not found"})
		return
	}
	s.Slots = h.loadSpaceSlots(c, id)
	c.JSON(http.StatusOK, gin.H{"data": s})
}

// loadSpaceSlots returns a space's manager-defined timetables (public view).
func (h *PublicHandler) loadSpaceSlots(c *gin.Context, spaceID int) []models.SpaceSlot {
	slots := []models.SpaceSlot{}
	rows, err := h.db.Query(c.Request.Context(),
		`SELECT id, space_id, label, TO_CHAR(start_time,'HH24:MI'), TO_CHAR(end_time,'HH24:MI'), display_order
		 FROM space_slots WHERE space_id=$1 ORDER BY display_order, start_time`, spaceID)
	if err != nil {
		return slots
	}
	defer rows.Close()
	for rows.Next() {
		var sl models.SpaceSlot
		if err := rows.Scan(&sl.ID, &sl.SpaceID, &sl.Label, &sl.StartTime, &sl.EndTime, &sl.DisplayOrder); err == nil {
			slots = append(slots, sl)
		}
	}
	return slots
}

// SpaceSlotAvailability returns a space's slots plus the (date, label) pairs already taken in a range.
func (h *PublicHandler) SpaceSlotAvailability(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid space id"})
		return
	}
	from, err1 := time.Parse("2006-01-02", c.Query("from"))
	to, err2 := time.Parse("2006-01-02", c.Query("to"))
	if err1 != nil {
		from = time.Now()
	}
	if err2 != nil {
		to = from.AddDate(0, 3, 0)
	}

	slots := h.loadSpaceSlots(c, id)

	rows, err := h.db.Query(c.Request.Context(),
		`SELECT TO_CHAR(es.slot_date,'YYYY-MM-DD'), es.label, TO_CHAR(es.start_time,'HH24:MI')
		 FROM event_slots es JOIN events e ON e.id = es.event_id
		 WHERE es.space_id=$1 AND e.status IN ('draft','pending','review','confirmed','in_progress')
		 AND es.slot_date BETWEEN $2 AND $3`, id, from, to)
	taken := []gin.H{}
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var d, label, start string
			if rows.Scan(&d, &label, &start) == nil {
				taken = append(taken, gin.H{"date": d, "label": label, "start_time": start})
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"slots": slots, "taken": taken}})
}

// DateAvailability returns the ids of spaces fully booked on a given date.
func (h *PublicHandler) DateAvailability(c *gin.Context) {
	dateStr := c.Query("date")
	if dateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date required, use YYYY-MM-DD"})
		return
	}
	booked, err := availability.FullyBookedSpaceIDsForDate(c.Request.Context(), h.db, dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date, use YYYY-MM-DD"})
		return
	}
	if booked == nil {
		booked = []int{}
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"date": dateStr, "booked_space_ids": booked}})
}

func normalizeTrackRef(ref string) string {
	return strings.ToUpper(strings.TrimSpace(ref))
}

func (h *PublicHandler) TrackRequest(c *gin.Context) {
	ref := normalizeTrackRef(c.Param("ref"))
	if ref == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reference number required"})
		return
	}

	var id int
	var refNumber, name, eventType, status, statusLabel, desc, spaceName string
	var startDate, endDate, createdAt, updatedAt *time.Time
	var attendeeCount int
	var avRequired, cateringRequired bool
	var quoteTotal *float64

	scan := func(row interface{ Scan(...any) error }) error {
		return row.Scan(&id, &refNumber, &name, &eventType, &status, &statusLabel, &desc, &startDate, &endDate, &attendeeCount, &avRequired, &cateringRequired, &quoteTotal, &createdAt, &updatedAt, &spaceName)
	}

	baseQuery := `SELECT e.id, e.ref_number, e.name, COALESCE(e.event_type,''), e.status, COALESCE(e.status_label,''),
	                     COALESCE(e.description,''), e.start_date, e.end_date, COALESCE(e.attendee_count,0),
	                     COALESCE(e.av_required,false), COALESCE(e.catering_required,false), COALESCE(e.quote_total,0),
	                     e.created_at, e.updated_at, COALESCE(s.name,'')
	              FROM events e
	              LEFT JOIN spaces s ON s.id = e.space_id`

	err := scan(h.db.QueryRow(c.Request.Context(), baseQuery+` WHERE e.ref_number = $1`, ref))

	// Allow numeric-only codes (e.g. "12345") like a postal tracking number.
	if err != nil {
		if n, convErr := strconv.Atoi(ref); convErr == nil {
			err = scan(h.db.QueryRow(c.Request.Context(), baseQuery+` WHERE e.ref_number LIKE 'PYR-%-' || $1`, fmt.Sprintf("%05d", n)))
		}
	}

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Request not found"})
		return
	}

	stageMap := map[string]string{"draft":"Inquiry","pending":"Review","review":"Review","confirmed":"Confirmed","in_progress":"In Progress","done":"Done","cancelled":"Cancelled"}
	stage := stageMap[status]
	if stage == "" {
		stage = statusLabel
	}
	if statusLabel == "Quote Sent" {
		stage = "Quote Sent"
	}
	messages := map[string]string{
		"Inquiry":"We've received your request and will be in touch shortly.",
		"Review":"Your request is being reviewed by our team. A quote is being prepared.",
		"Quote Sent":"Your quote is ready! See the total below. Contact us to confirm.",
		"Confirmed":"Great news — your event is confirmed! Check your email for the full quote.",
		"In Progress":"Setup is underway. Your event is happening soon!",
		"Done":"Your event has been completed. Thank you for choosing the Pyramid!",
		"Cancelled":"This request has been cancelled. Contact us at events@pyramid.al for help.",
	}
	publicMessage := messages[stage]; if publicMessage == "" { publicMessage = messages["Inquiry"] }

	resp := gin.H{"ref_number": refNumber, "event_name": name, "event_type": eventType, "event_date": startDate, "event_end_date": endDate, "attendee_count": attendeeCount, "av_required": avRequired, "catering_required": cateringRequired, "space_name": spaceName, "status": status, "stage": stage, "status_label": statusLabel, "public_message": publicMessage, "created_at": createdAt, "stage_updated_at": updatedAt}
	showQuote := stage == "Quote Sent" || stage == "Confirmed" || stage == "In Progress" || stage == "Done"
	if showQuote && quoteTotal != nil {
		resp["quote_total"] = quoteTotal
	}
	c.JSON(http.StatusOK, gin.H{"data": resp})
}

type GuestRequest struct {
	Name                string             `json:"name"`
	EventType           string             `json:"event_type"`
	StartDate           string             `json:"start_date"`
	EndDate             string             `json:"end_date"`
	AttendeeCount       int                `json:"attendee_count"`
	AVRequired          bool               `json:"av_required"`
	CateringRequired    bool               `json:"catering_required"`
	SpecialRequirements string             `json:"special_requirements"`
	ApplicationData     json.RawMessage    `json:"application_data"`
	SpaceID             int                `json:"space_id"`
	ContactName         string             `json:"contact_name"`
	ContactEmail        string             `json:"contact_email"`
	ContactPhone        string             `json:"contact_phone"`
	Slots               []models.EventSlot `json:"slots"`
	CustomLayoutJSON    json.RawMessage    `json:"custom_layout_json"`
	CustomLayoutNotes   string             `json:"custom_layout_notes"`
}

func (h *PublicHandler) GuestSubmitRequest(c *gin.Context) {
	var req GuestRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()}); return }

	sd, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":"invalid start_date, use YYYY-MM-DD"}); return }
	ed, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil { ed = sd }

	refNumber := eventsutil.GenerateRefNumber()

	specialReq := req.SpecialRequirements
	if len(req.ApplicationData) > 0 {
		specialReq = string(req.ApplicationData)
	}
	eventName := req.Name
	if eventName == "" {
		eventName = req.ContactName
	}
	if eventName == "" {
		eventName = "Aplikim i ri"
	}

	ctx := c.Request.Context()
	if req.SpaceID > 0 && len(req.Slots) > 0 {
		ok, conflicts := validateBookingSlots(ctx, h.db, req.SpaceID, 0, req.Slots)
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
		`INSERT INTO events (name, description, event_type, start_date, end_date, attendee_count, av_required, catering_required, special_requirements, custom_layout_json, custom_layout_notes, status, status_label, ref_number, client_name, client_email, client_phone, space_id, customer_visible)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'draft','Inquiry',$12,$13,$14,$15,$16,true)
		 RETURNING id`,
		eventName, specialReq, req.EventType, sd, ed, req.AttendeeCount, req.AVRequired, req.CateringRequired,
		specialReq, customLayoutJSON, req.CustomLayoutNotes, refNumber, req.ContactName, req.ContactEmail, req.ContactPhone, eventsutil.NullableSpaceID(req.SpaceID)).Scan(&eventID)

	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error":"failed to create request"}); return }

	// Persist per-day slot reservations and tighten the event window to the booked dates.
	var slots []models.EventSlot
	if minD, maxD := eventsutil.InsertEventSlots(c.Request.Context(), h.db, eventID, req.SpaceID, req.Slots); minD != nil && maxD != nil {
		_, _ = h.db.Exec(c.Request.Context(), `UPDATE events SET start_date=$1, end_date=$2 WHERE id=$3`, *minD, *maxD, eventID)
		slots = req.Slots
	}

	// Auto-calculate initial quote
	sql := `SELECT id, name, COALESCE(description, '') AS description, status, start_date, end_date,
		COALESCE(client_name, '') AS client_name,
		COALESCE(client_email, '') AS client_email,
		COALESCE(client_phone, '') AS client_phone,
		COALESCE(client_company, '') AS client_company,
		COALESCE(event_type, '') AS event_type,
		setup_date, teardown_date,
		COALESCE(attendee_count, 0) AS attendee_count,
		COALESCE(catering_required, false) AS catering_required,
		COALESCE(av_required, false) AS av_required,
		COALESCE(special_requirements, '') AS special_requirements,
		COALESCE(internal_notes, '') AS internal_notes,
		COALESCE(quote_total, 0) AS quote_total,
		COALESCE(quote_breakdown, '{}'::jsonb) AS quote_breakdown,
		COALESCE(quote_history, '[]'::jsonb) AS quote_history,
		COALESCE(status_label, '') AS status_label,
		COALESCE(change_log, '[]'::jsonb) AS change_log,
		COALESCE(document_urls, '[]'::jsonb) AS document_urls,
		space_id, COALESCE(ref_number, '') AS ref_number,
		created_at, updated_at FROM events WHERE id = $1`
	var ev models.Event
	_ = h.db.QueryRow(ctx, sql, eventID).Scan(
		&ev.ID, &ev.Name, &ev.Description, &ev.Status, &ev.StartDate, &ev.EndDate,
		&ev.ClientName, &ev.ClientEmail, &ev.ClientPhone, &ev.ClientCompany, &ev.EventType,
		&ev.SetupDate, &ev.TeardownDate, &ev.AttendeeCount, &ev.CateringRequired, &ev.AVRequired,
		&ev.SpecialRequirements, &ev.InternalNotes, &ev.QuoteTotal, &ev.QuoteBreakdown, &ev.QuoteHistory,
		&ev.StatusLabel, &ev.ChangeLog, &ev.DocumentURLs, &ev.SpaceID, &ev.RefNumber,
		&ev.CreatedAt, &ev.UpdatedAt,
	)
	if len(slots) == 0 {
		slots, _ = eventsutil.LoadEventSlots(ctx, h.db, eventID)
	}
	_, _ = eventsutil.RecalculateAndPersist(ctx, h.db, ev, slots, "system", "auto_on_submit")

	_ = inventory.ProposeEventMaterials(ctx, h.db, eventID, req.AttendeeCount, req.CateringRequired, req.AVRequired, "system")
	msgData2, _ := json.Marshal(map[string]interface{}{"event_id": eventID, "message": "materials proposed"})
	ws2.Broadcast(ws2.Message{Type: "materials_pending", Data: msgData2})

	checkAndBroadcastConflicts(ctx, h.db, req.SpaceID, eventID, req.Slots)

	// Broadcast via WebSocket
	msgData, _ := json.Marshal(map[string]interface{}{
		"event_id": eventID, "event_name": req.Name, "ref_number": refNumber, "client_name": req.ContactName,
	})
	ws2.Broadcast(ws2.Message{Type: "new_event_request", Data: msgData})

	c.JSON(http.StatusCreated, gin.H{"data": gin.H{"ref_number": refNumber, "event_id": eventID, "message": "Request submitted successfully"}})
}
