package handlers

import (
	"bytes"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jung-kurt/gofpdf"
	"github.com/pyramid-backstage/backend/internal/audit"
	"github.com/pyramid-backstage/backend/internal/availability"
	"github.com/pyramid-backstage/backend/internal/eventsutil"
	"github.com/pyramid-backstage/backend/internal/layoututil"
	"github.com/pyramid-backstage/backend/internal/models"
	"github.com/pyramid-backstage/backend/internal/pdffonts"
	"github.com/pyramid-backstage/backend/internal/pricing"
	"github.com/xuri/excelize/v2"
)

// ────────────────────────────── Route Registration ──────────────────────────────

func RegisterExportRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &ExportHandler{db: db}

	// Event PDF exports
	r.GET("/events/:id/export/pdf", h.ExportEventPDF)
	r.GET("/events/:id/export/quote", h.ExportEventQuote)

	// Inventory export
	r.GET("/inventory/export/excel", h.ExportInventoryExcel)

	// All events export
	r.GET("/events/export/excel", h.ExportEventsExcel)

	// Calendar occupancy export
	r.GET("/availability/calendar/export/excel", h.ExportCalendarExcel)
	r.GET("/availability/calendar/export/pdf", h.ExportCalendarPDF)
}

// ────────────────────────────── Handler Struct ──────────────────────────────

type ExportHandler struct{ db *pgxpool.Pool }

// Brand palette — matches frontend public-design-system.css
const (
	exportBrandOrange = "FF5C00"
	exportBrandBlack  = "0A0A0A"
	exportBrandCream  = "FAF8F5"
	exportBrandDim    = "FFF0E8"
)

// ────────────────────────────── PDF Helpers ──────────────────────────────

// newLandscapePDF creates a gofpdf instance in landscape A4 with neo-brutalist Pyramid branding.
func newLandscapePDF(title string) *gofpdf.Fpdf {
	pdf := gofpdf.New("L", "mm", "A4", "")
	pdffonts.Register(pdf)
	pdf.AddPage()
	pdf.SetMargins(10, 10, 10)

	// Black header band with orange accent stripe
	y := pdf.GetY()
	pdf.SetFillColor(10, 10, 10)
	pdf.Rect(10, y, 277, 28, "F")
	pdf.SetFillColor(255, 92, 0)
	pdf.Rect(10, y, 277, 3, "F")

	pdf.SetY(y + 5)
	pdffonts.SetFont(pdf, "B", 20)
	pdf.SetTextColor(255, 255, 255)
	pdf.CellFormat(0, 10, "PYRAMID x PRAGMA", "", 1, "C", false, 0, "")
	pdffonts.SetFont(pdf, "", 9)
	pdf.SetTextColor(200, 200, 200)
	pdf.CellFormat(0, 5, "Managed by the Pragma team  |  Tirana, Albania  |  pyramid.pragma.ltd", "", 1, "C", false, 0, "")
	pdf.SetY(y + 30)

	// Title block
	pdf.SetFillColor(255, 240, 232)
	pdf.SetDrawColor(10, 10, 10)
	pdf.SetLineWidth(0.6)
	pdf.Rect(10, pdf.GetY(), 277, 12, "FD")
	pdffonts.SetFont(pdf, "B", 14)
	pdf.SetTextColor(10, 10, 10)
	pdf.CellFormat(0, 12, title, "", 1, "C", false, 0, "")
	pdf.Ln(4)

	return pdf
}

// drawSectionTitle renders a branded section heading in PDF exports.
func drawSectionTitle(pdf *gofpdf.Fpdf, title string) {
	pdf.Ln(4)
	pdffonts.SetFont(pdf, "B", 11)
	pdf.SetTextColor(255, 92, 0)
	pdf.Cell(0, 7, title)
	pdf.Ln(8)
}

// drawTableHeader draws a single header row with brand orange background.
func drawTableHeader(pdf *gofpdf.Fpdf, cols []string, widths []float64) {
	pdf.SetFillColor(255, 92, 0)
	pdf.SetDrawColor(10, 10, 10)
	pdf.SetLineWidth(0.4)
	pdf.SetTextColor(255, 255, 255)
	pdffonts.SetFont(pdf, "B", 9)
	for i, col := range cols {
		pdf.CellFormat(widths[i], 8, col, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)
}

// drawTableRow draws a single data row with alternating cream/white background.
func drawTableRow(pdf *gofpdf.Fpdf, cols []string, widths []float64, rowIdx int) {
	if rowIdx%2 == 0 {
		pdf.SetFillColor(250, 248, 245)
	} else {
		pdf.SetFillColor(255, 255, 255)
	}
	pdf.SetDrawColor(10, 10, 10)
	pdf.SetLineWidth(0.3)
	pdf.SetTextColor(10, 10, 10)
	pdffonts.SetFont(pdf, "", 8)
	for i, col := range cols {
		pdf.CellFormat(widths[i], 7, col, "1", 0, "L", true, 0, "")
	}
	pdf.Ln(-1)
}

// addFooterTimestamp adds a branded timestamp footer.
func addFooterTimestamp(pdf *gofpdf.Fpdf) {
	pdf.Ln(6)
	pdf.SetDrawColor(255, 92, 0)
	pdf.SetLineWidth(0.5)
	pdf.Line(10, pdf.GetY(), 287, pdf.GetY())
	pdf.Ln(3)
	pdffonts.SetFont(pdf, "I", 8)
	pdf.SetTextColor(136, 136, 136)
	pdf.CellFormat(0, 6, fmt.Sprintf("Generated on %s  |  Pyramid x Pragma", time.Now().Format("02 Jan 2006 15:04")), "", 1, "R", false, 0, "")
}

// writePDFResponse writes a PDF to the response without corrupting binary output on error.
func writePDFResponse(c *gin.Context, pdf *gofpdf.Fpdf, filename string) {
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate PDF"})
		return
	}
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Header("Content-Length", strconv.Itoa(buf.Len()))
	c.Data(http.StatusOK, "application/pdf", buf.Bytes())
}

// wrapText breaks long text into lines fitting a given width (approximate).
func wrapText(s string, maxLen int) []string {
	if s == "" {
		return []string{""}
	}
	var lines []string
	for len(s) > maxLen {
		cut := maxLen
		for cut > 0 && s[cut] != ' ' {
			cut--
		}
		if cut == 0 {
			cut = maxLen
		}
		lines = append(lines, s[:cut])
		s = s[cut:]
		if len(s) > 0 && s[0] == ' ' {
			s = s[1:]
		}
	}
	if len(s) > 0 {
		lines = append(lines, s)
	}
	return lines
}

// ────────────────────────── 1. Event Brief PDF ──────────────────────────

func (h *ExportHandler) ExportEventPDF(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event id"})
		return
	}
	ctx := c.Request.Context()

	// Fetch event with space info via a join on the space's assets or a separate query.
	// We'll fetch the event and its assigned space name if available.
	sql := eventSelectCols + eventFromClause + ` WHERE e.id = $1`
	e, err := scanEvent(h.db.QueryRow(ctx, sql, id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}

	pdf := newLandscapePDF(fmt.Sprintf("EVENT PACK — %s", e.Name))

	cols := []string{"Field", "Value"}
	widths := []float64{60, 207}

	// ── Section 1: General Information ──
	drawSectionTitle(pdf, "General Information")
	drawTableHeader(pdf, cols, widths)

	fields := [][2]string{
		{"Reference", e.RefNumber},
		{"Event Name", e.Name},
		{"Event Type", e.EventType},
		{"Status", fmt.Sprintf("%s (%s)", e.Status, e.StatusLabel)},
		{"Assigned Space", e.SpaceName},
		{"Description", e.Description},
		{"Start Date", formatTime(e.StartDate)},
		{"End Date", formatTime(e.EndDate)},
		{"Setup Date", formatTime(e.SetupDate)},
		{"Teardown Date", formatTime(e.TeardownDate)},
		{"Attendee Count", strconv.Itoa(e.AttendeeCount)},
		{"Catering Required", boolToYesNo(e.CateringRequired)},
		{"AV Required", boolToYesNo(e.AVRequired)},
		{"Materials Status", e.MaterialsStatus},
	}

	for i, f := range fields {
		drawTableRow(pdf, []string{f[0], f[1]}, widths, i)
	}

	// ── Section 2: Client Information ──
	drawSectionTitle(pdf, "Client Information")
	drawTableHeader(pdf, cols, widths)

	clientFields := [][2]string{
		{"Client Name", e.ClientName},
		{"Client Company", e.ClientCompany},
		{"Client Email", e.ClientEmail},
		{"Client Phone", e.ClientPhone},
	}

	for i, f := range clientFields {
		drawTableRow(pdf, []string{f[0], f[1]}, widths, i)
	}

	// ── Schedule ──
	slots, _ := eventsutil.LoadEventSlots(ctx, h.db, id)
	if len(slots) > 0 {
		drawSectionTitle(pdf, "Schedule")
		slotCols := []string{"Date", "Slot", "Start", "End"}
		slotWidths := []float64{50, 80, 68, 69}
		drawTableHeader(pdf, slotCols, slotWidths)
		for i, sl := range slots {
			drawTableRow(pdf, []string{sl.Date, sl.Label, sl.StartTime, sl.EndTime}, slotWidths, i)
		}
	}

	// ── Quote breakdown ──
	drawSectionTitle(pdf, "Quote Breakdown")
	q := pricing.CalculateQuote(e, slots)
	quoteCols := []string{"Item", "Quantity", "Rate", "Amount"}
	quoteWidths := []float64{80, 60, 65, 62}
	drawTableHeader(pdf, quoteCols, quoteWidths)
	for i, it := range q.LineItems {
		drawTableRow(pdf, []string{it.Desc, it.Qty, it.Rate, fmt.Sprintf("€%.2f", it.Amount)}, quoteWidths, i)
	}
	pdf.SetFillColor(250, 248, 245)
	pdffonts.SetFont(pdf, "B", 9)
	pdf.CellFormat(quoteWidths[0]+quoteWidths[1]+quoteWidths[2], 7, "Subtotal", "1", 0, "R", true, 0, "")
	pdf.CellFormat(quoteWidths[3], 7, fmt.Sprintf("€%.2f", q.Subtotal), "1", 1, "R", true, 0, "")
	pdffonts.SetFont(pdf, "", 9)
	pdf.CellFormat(quoteWidths[0]+quoteWidths[1]+quoteWidths[2], 7, "Staff Fee (15%)", "1", 0, "R", true, 0, "")
	pdf.CellFormat(quoteWidths[3], 7, fmt.Sprintf("€%.2f", q.StaffFee), "1", 1, "R", true, 0, "")
	pdffonts.SetFont(pdf, "B", 10)
	pdf.CellFormat(quoteWidths[0]+quoteWidths[1]+quoteWidths[2], 8, "TOTAL", "1", 0, "R", true, 0, "")
	pdf.CellFormat(quoteWidths[3], 8, fmt.Sprintf("€%.2f", q.Total), "1", 1, "R", true, 0, "")

	if e.InternalNotes != "" {
		drawSectionTitle(pdf, "Internal Notes")
		drawTableHeader(pdf, cols, widths)
		drawTableRow(pdf, []string{"Notes", e.InternalNotes}, widths, 0)
	}

	// ── Materials ──
	matRows, err := h.db.Query(ctx,
		`SELECT COALESCE(a.name,''), COALESCE(ea.quantity_reserved, ea.quantity, 1), COALESCE(ea.status,'')
		 FROM event_assets ea JOIN assets a ON a.id = ea.asset_id WHERE ea.event_id = $1 ORDER BY a.name`, id)
	if err == nil {
		defer matRows.Close()
		var materials [][3]string
		for matRows.Next() {
			var name, status string
			var qty int
			if matRows.Scan(&name, &qty, &status) == nil {
				materials = append(materials, [3]string{name, strconv.Itoa(qty), status})
			}
		}
		if len(materials) > 0 {
			drawSectionTitle(pdf, "Materials")
			matCols := []string{"Asset", "Quantity", "Status"}
			matWidths := []float64{120, 60, 87}
			drawTableHeader(pdf, matCols, matWidths)
			for i, m := range materials {
				drawTableRow(pdf, []string{m[0], m[1], m[2]}, matWidths, i)
			}
		}
	}

	// ── Deployments ──
	depRows, err := h.db.Query(ctx,
		`SELECT COALESCE(a.name,''), COALESCE(s.name,''), ea_ad.slot_date::text, ea_ad.slot_label,
		        ea_ad.quantity, ea_ad.status, COALESCE(ea_ad.returned_quantity, 0), COALESCE(ea_ad.return_note,'')
		 FROM event_asset_deployments ea_ad
		 JOIN assets a ON a.id = ea_ad.asset_id
		 JOIN spaces s ON s.id = ea_ad.space_id
		 WHERE ea_ad.event_id = $1
		 ORDER BY ea_ad.slot_date, a.name`, id)
	if err == nil {
		defer depRows.Close()
		var deps [][8]string
		for depRows.Next() {
			var asset, space, date, label, status, note string
			var qty, returnedQty int
			if depRows.Scan(&asset, &space, &date, &label, &qty, &status, &returnedQty, &note) == nil {
				qtyLabel := strconv.Itoa(qty)
				if status != "deployed" && returnedQty > 0 {
					qtyLabel = fmt.Sprintf("%d / %d", returnedQty, qty)
				}
				deps = append(deps, [8]string{asset, space, date, label, qtyLabel, status, note, ""})
			}
		}
		if len(deps) > 0 {
			drawSectionTitle(pdf, "Deployment History")
			depCols := []string{"Asset", "Space", "Date", "Slot", "Qty", "Status", "Notes"}
			depWidths := []float64{55, 45, 38, 42, 28, 32, 47}
			drawTableHeader(pdf, depCols, depWidths)
			for i, d := range deps {
				drawTableRow(pdf, []string{d[0], d[1], d[2], d[3], d[4], d[5], d[6]}, depWidths, i)
			}
		}
	}

	// ── Floor plan / layout ──
	var spaceLayout string
	_ = h.db.QueryRow(ctx, `SELECT COALESCE(s.layout_json, '[]') FROM events e LEFT JOIN spaces s ON s.id = e.space_id WHERE e.id = $1`, id).Scan(&spaceLayout)
	customLayout := e.CustomLayoutJSON
	if customLayout == "" {
		customLayout = "[]"
	}
	layoutItems, _ := layoututil.ParseItems(customLayout)
	if len(layoutItems) > 0 || e.CustomLayoutNotes != "" {
		drawSectionTitle(pdf, "Custom Floor Plan")
		if len(layoutItems) > 0 {
			layCols := []string{"Item", "Category", "Qty", "Position"}
			layWidths := []float64{90, 60, 30, 87}
			drawTableHeader(pdf, layCols, layWidths)
			for i, it := range layoutItems {
				pos := fmt.Sprintf("%.0f, %.0f", it.X, it.Y)
				drawTableRow(pdf, []string{it.Name, it.Category, strconv.Itoa(it.Quantity), pos}, layWidths, i)
			}
		}
		diff := layoututil.DiffLayouts(spaceLayout, customLayout)
		if len(diff.Added)+len(diff.Removed)+len(diff.Moved) > 0 {
			drawTableHeader(pdf, cols, widths)
			row := 0
			for _, item := range diff.Added {
				drawTableRow(pdf, []string{"Added", item}, widths, row)
				row++
			}
			for _, item := range diff.Removed {
				drawTableRow(pdf, []string{"Removed", item}, widths, row)
				row++
			}
			for _, item := range diff.Moved {
				drawTableRow(pdf, []string{"Moved", item}, widths, row)
				row++
			}
		}
		if e.CustomLayoutNotes != "" {
			drawTableHeader(pdf, cols, widths)
			drawTableRow(pdf, []string{"Layout Notes", e.CustomLayoutNotes}, widths, 0)
		}
	}

	// ── Tasks ──
	taskRows, err := h.db.Query(ctx,
		`SELECT title, COALESCE(status,''), COALESCE(assigned_to,''), COALESCE(due_date::text,'')
		 FROM tasks WHERE event_id = $1 ORDER BY due_date NULLS LAST, title`, id)
	if err == nil {
		defer taskRows.Close()
		var eventTasks [][4]string
		for taskRows.Next() {
			var title, status, assigned, due string
			if taskRows.Scan(&title, &status, &assigned, &due) == nil {
				if len(due) >= 10 {
					due = due[:10]
				}
				eventTasks = append(eventTasks, [4]string{title, status, assigned, due})
			}
		}
		if len(eventTasks) > 0 {
			drawSectionTitle(pdf, "Operational Checklist")
			taskCols := []string{"Task", "Status", "Assigned To", "Due"}
			taskWidths := []float64{100, 45, 70, 52}
			drawTableHeader(pdf, taskCols, taskWidths)
			for i, tk := range eventTasks {
				drawTableRow(pdf, []string{tk[0], tk[1], tk[2], tk[3]}, taskWidths, i)
			}
		}
	}

	// Application sections or plain special requirements
	if sections, ok := eventsutil.FormatApplicationForExport(e.SpecialRequirements); ok {
		for _, sec := range sections.Sections {
			drawSectionTitle(pdf, sec.Title)
			drawTableHeader(pdf, cols, widths)
			for i, f := range sec.Fields {
				drawTableRow(pdf, []string{f.Label, f.Value}, widths, i)
			}
		}
	} else if e.SpecialRequirements != "" {
		drawSectionTitle(pdf, "Special Requirements")
		drawTableHeader(pdf, cols, widths)
		drawTableRow(pdf, []string{"Notes", e.SpecialRequirements}, widths, 0)
	}

	addFooterTimestamp(pdf)

	audit.LogAudit(h.db, c, 0, "", "", "pdf_exported", "export", e.ID, fmt.Sprintf("exported full event PDF for event %d", e.ID), "", "")

	writePDFResponse(c, pdf, fmt.Sprintf("event_%d_full.pdf", e.ID))
}

// ─────────────────────────── 2. Quote PDF ───────────────────────────

func (h *ExportHandler) ExportEventQuote(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event id"})
		return
	}
	ctx := c.Request.Context()

	sql := eventSelectCols + eventFromClause + ` WHERE e.id = $1`
	e, err := scanEvent(h.db.QueryRow(ctx, sql, id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}

	pdf := newLandscapePDF(fmt.Sprintf("QUOTE — %s", e.Name))

	// ── Client info ──
	pdffonts.SetFont(pdf, "", 10)
	pdf.SetTextColor(10, 10, 10)
	pdf.CellFormat(0, 7, fmt.Sprintf("Prepared for: %s", e.ClientName), "", 1, "L", false, 0, "")
	if e.ClientCompany != "" {
		pdf.CellFormat(0, 7, fmt.Sprintf("Company: %s", e.ClientCompany), "", 1, "L", false, 0, "")
	}
	pdf.CellFormat(0, 7, fmt.Sprintf("Event Date: %s – %s", formatTime(e.StartDate), formatTime(e.EndDate)), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 7, fmt.Sprintf("Attendees: %d", e.AttendeeCount), "", 1, "L", false, 0, "")
	pdf.Ln(5)

	slots, _ := eventsutil.LoadEventSlots(ctx, h.db, id)
	q := pricing.CalculateQuote(e, slots)
	items := q.LineItems
	subtotal := q.Subtotal
	staffFee := q.StaffFee
	grandTotal := q.Total

	// ── Draw line items table ──
	quoteCols := []string{"Item", "Quantity", "Rate", "Amount"}
	quoteWidths := []float64{80, 60, 65, 62}
	drawTableHeader(pdf, quoteCols, quoteWidths)

	for i, it := range items {
		drawTableRow(pdf, []string{it.Desc, it.Qty, it.Rate, fmt.Sprintf("€%.2f", it.Amount)}, quoteWidths, i)
	}

	// Subtotal
	pdf.SetFillColor(250, 248, 245)
	pdf.SetDrawColor(10, 10, 10)
	pdf.SetTextColor(10, 10, 10)
	pdffonts.SetFont(pdf, "B", 9)
	pdf.CellFormat(quoteWidths[0]+quoteWidths[1]+quoteWidths[2], 7, "Subtotal", "1", 0, "R", true, 0, "")
	pdf.CellFormat(quoteWidths[3], 7, fmt.Sprintf("€%.2f", subtotal), "1", 1, "R", true, 0, "")

	// Staff fee
	pdffonts.SetFont(pdf, "", 9)
	pdf.CellFormat(quoteWidths[0]+quoteWidths[1]+quoteWidths[2], 7, "Staff Fee (15%)", "1", 0, "R", true, 0, "")
	pdf.CellFormat(quoteWidths[3], 7, fmt.Sprintf("€%.2f", staffFee), "1", 1, "R", true, 0, "")

	// Grand total
	pdffonts.SetFont(pdf, "B", 11)
	pdf.SetFillColor(255, 92, 0)
	pdf.SetTextColor(255, 255, 255)
	pdf.CellFormat(quoteWidths[0]+quoteWidths[1]+quoteWidths[2], 9, "TOTAL", "1", 0, "R", true, 0, "")
	pdf.CellFormat(quoteWidths[3], 9, fmt.Sprintf("€%.2f", grandTotal), "1", 1, "R", true, 0, "")

	addFooterTimestamp(pdf)

	audit.LogAudit(h.db, c, 0, "", "", "pdf_exported", "export", e.ID, fmt.Sprintf("exported quote PDF for event %d", e.ID), "", "")

	writePDFResponse(c, pdf, fmt.Sprintf("event_%d_quote.pdf", e.ID))
}

// ──────────────────────── 3. Inventory Excel ────────────────────────

func (h *ExportHandler) ExportInventoryExcel(c *gin.Context) {
	ctx := c.Request.Context()

	rows, err := h.db.Query(ctx,
		`SELECT a.id, a.name, a.category, a.quantity, a.available, a.status,
		        COALESCE(s.name, 'N/A') AS space_name,
		        a.created_at, a.updated_at
		 FROM assets a
		 LEFT JOIN spaces s ON a.space_id = s.id
		 ORDER BY a.category, a.name`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	f := excelize.NewFile()
	sheet := "Inventory"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{"ID", "Name", "Category", "Quantity", "Available", "Status", "Assigned Space", "Created At", "Updated At"}
	headerStyle := excelHeaderStyle(f)

	for i, hdr := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, hdr)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	availableStyle := excelFillStyle(f, "E8F5E9")
	unavailableStyle := excelFillStyle(f, "FFEBEE")
	warningStyle := excelFillStyle(f, exportBrandDim)

	rowIdx := 2
	for rows.Next() {
		var (
			a         models.Asset
			spaceName string
		)
		if err := rows.Scan(&a.ID, &a.Name, &a.Category, &a.Quantity, &a.Available, &a.Status,
			&spaceName, &a.CreatedAt, &a.UpdatedAt); err != nil {
			continue
		}

		f.SetCellValue(sheet, cellName(1, rowIdx), a.ID)
		f.SetCellValue(sheet, cellName(2, rowIdx), a.Name)
		f.SetCellValue(sheet, cellName(3, rowIdx), a.Category)
		f.SetCellValue(sheet, cellName(4, rowIdx), a.Quantity)
		f.SetCellValue(sheet, cellName(5, rowIdx), a.Available)
		f.SetCellValue(sheet, cellName(6, rowIdx), a.Status)
		f.SetCellValue(sheet, cellName(7, rowIdx), spaceName)
		f.SetCellValue(sheet, cellName(8, rowIdx), a.CreatedAt.Format("2006-01-02 15:04"))
		f.SetCellValue(sheet, cellName(9, rowIdx), a.UpdatedAt.Format("2006-01-02 15:04"))

		style := availableStyle
		switch a.Status {
		case "available":
			style = availableStyle
		case "unavailable", "maintenance":
			style = unavailableStyle
		default:
			style = warningStyle
		}
		for col := 1; col <= 9; col++ {
			cell, _ := excelize.CoordinatesToCellName(col, rowIdx)
			f.SetCellStyle(sheet, cell, cell, style)
		}

		rowIdx++
	}

	lastRow := rowIdx - 1
	if lastRow < 1 {
		lastRow = 1
	}
	finalizeExcelSheet(f, sheet, 9, lastRow)

	f.SetColWidth(sheet, "A", "A", 6)
	f.SetColWidth(sheet, "B", "B", 24)
	f.SetColWidth(sheet, "C", "C", 16)
	f.SetColWidth(sheet, "D", "D", 10)
	f.SetColWidth(sheet, "E", "E", 10)
	f.SetColWidth(sheet, "F", "F", 14)
	f.SetColWidth(sheet, "G", "G", 20)
	f.SetColWidth(sheet, "H", "H", 18)
	f.SetColWidth(sheet, "I", "I", 18)

	audit.LogAudit(h.db, c, 0, "", "", "excel_exported", "export", 0, "exported inventory Excel", "", "")

	writeExcelResponse(c, f, "inventory.xlsx")
}

// ──────────────────────── 6. All Events Excel ────────────────────────

func (h *ExportHandler) ExportEventsExcel(c *gin.Context) {
	ctx := c.Request.Context()

	rows, err := h.db.Query(ctx,
		eventSelectCols + eventFromClause + ` ORDER BY e.start_date DESC NULLS LAST`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			continue
		}
		events = append(events, e)
	}

	f := excelize.NewFile()
	sheet := "Events"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{
		"ID", "Name", "Description", "Status", "Status Label",
		"Start Date", "End Date", "Setup Date", "Teardown Date",
		"Attendee Count", "Event Type", "Catering", "AV",
		"Client Name", "Client Company", "Client Email", "Client Phone",
		"Quote Total (€)", "Special Requirements", "Internal Notes",
		"Created At", "Updated At",
	}

	headerStyle := excelHeaderStyle(f)

	for i, hdr := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, hdr)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	statusStyles := map[string]int{
		"confirmed": excelFillStyle(f, "E8F5E9"),
		"draft":     excelFillStyle(f, exportBrandDim),
		"cancelled": excelFillStyle(f, "FFEBEE"),
		"completed": excelFillStyle(f, "E3F2FD"),
	}

	for i, e := range events {
		rowIdx := i + 2

		f.SetCellValue(sheet, cellName(1, rowIdx), e.ID)
		f.SetCellValue(sheet, cellName(2, rowIdx), e.Name)
		f.SetCellValue(sheet, cellName(3, rowIdx), e.Description)
		f.SetCellValue(sheet, cellName(4, rowIdx), e.Status)
		f.SetCellValue(sheet, cellName(5, rowIdx), e.StatusLabel)
		f.SetCellValue(sheet, cellName(6, rowIdx), formatTime(e.StartDate))
		f.SetCellValue(sheet, cellName(7, rowIdx), formatTime(e.EndDate))
		f.SetCellValue(sheet, cellName(8, rowIdx), formatTime(e.SetupDate))
		f.SetCellValue(sheet, cellName(9, rowIdx), formatTime(e.TeardownDate))
		f.SetCellValue(sheet, cellName(10, rowIdx), e.AttendeeCount)
		f.SetCellValue(sheet, cellName(11, rowIdx), e.EventType)
		f.SetCellValue(sheet, cellName(12, rowIdx), boolToYesNo(e.CateringRequired))
		f.SetCellValue(sheet, cellName(13, rowIdx), boolToYesNo(e.AVRequired))
		f.SetCellValue(sheet, cellName(14, rowIdx), e.ClientName)
		f.SetCellValue(sheet, cellName(15, rowIdx), e.ClientCompany)
		f.SetCellValue(sheet, cellName(16, rowIdx), e.ClientEmail)
		f.SetCellValue(sheet, cellName(17, rowIdx), e.ClientPhone)
		f.SetCellValue(sheet, cellName(18, rowIdx), e.QuoteTotal)
		f.SetCellValue(sheet, cellName(19, rowIdx), e.SpecialRequirements)
		f.SetCellValue(sheet, cellName(20, rowIdx), e.InternalNotes)
		f.SetCellValue(sheet, cellName(21, rowIdx), e.CreatedAt.Format("2006-01-02 15:04"))
		f.SetCellValue(sheet, cellName(22, rowIdx), e.UpdatedAt.Format("2006-01-02 15:04"))

		if rowStyle, ok := statusStyles[e.Status]; ok {
			for col := 1; col <= 22; col++ {
				cell, _ := excelize.CoordinatesToCellName(col, rowIdx)
				f.SetCellStyle(sheet, cell, cell, rowStyle)
			}
		}
	}

	lastRow := len(events) + 1
	if lastRow < 1 {
		lastRow = 1
	}
	finalizeExcelSheet(f, sheet, 22, lastRow)

	f.SetColWidth(sheet, "A", "A", 6)
	f.SetColWidth(sheet, "B", "B", 24)
	f.SetColWidth(sheet, "C", "C", 30)
	f.SetColWidth(sheet, "D", "D", 14)
	f.SetColWidth(sheet, "E", "E", 16)
	f.SetColWidth(sheet, "F", "F", 14)
	f.SetColWidth(sheet, "G", "G", 14)
	f.SetColWidth(sheet, "H", "H", 14)
	f.SetColWidth(sheet, "I", "I", 14)
	f.SetColWidth(sheet, "J", "J", 12)
	f.SetColWidth(sheet, "K", "K", 14)
	f.SetColWidth(sheet, "L", "L", 10)
	f.SetColWidth(sheet, "M", "M", 8)
	f.SetColWidth(sheet, "N", "N", 20)
	f.SetColWidth(sheet, "O", "O", 22)
	f.SetColWidth(sheet, "P", "P", 26)
	f.SetColWidth(sheet, "Q", "Q", 18)
	f.SetColWidth(sheet, "R", "R", 14)
	f.SetColWidth(sheet, "S", "S", 30)
	f.SetColWidth(sheet, "T", "T", 30)
	f.SetColWidth(sheet, "U", "U", 18)
	f.SetColWidth(sheet, "V", "V", 18)

	audit.LogAudit(h.db, c, 0, "", "", "excel_exported", "export", 0, "exported all events Excel", "", "")

	writeExcelResponse(c, f, "events.xlsx")
}

// ──────────────────────── 7. Calendar Excel / PDF ────────────────────────

type calendarSpaceMeta struct {
	FloorName string
	SpaceName string
}

func parseCalendarExportRange(c *gin.Context) (time.Time, time.Time, bool) {
	fromStr := c.Query("from")
	toStr := c.Query("to")
	if fromStr == "" || toStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "from and to are required (YYYY-MM-DD)"})
		return time.Time{}, time.Time{}, false
	}
	from, err1 := time.Parse("2006-01-02", fromStr)
	to, err2 := time.Parse("2006-01-02", toStr)
	if err1 != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid from/to date, use YYYY-MM-DD"})
		return time.Time{}, time.Time{}, false
	}
	if to.Before(from) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "to must be on or after from"})
		return time.Time{}, time.Time{}, false
	}
	days := int(to.Sub(from).Hours()/24) + 1
	if days > 93 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date range cannot exceed 93 days"})
		return time.Time{}, time.Time{}, false
	}
	return from, to, true
}

func calendarSpaceLookup(payload availability.CalendarPayload) map[int]calendarSpaceMeta {
	lookup := map[int]calendarSpaceMeta{}
	for _, fl := range payload.Floors {
		for _, sp := range fl.Spaces {
			lookup[sp.SpaceID] = calendarSpaceMeta{FloorName: fl.FloorName, SpaceName: sp.SpaceName}
		}
	}
	for _, sp := range payload.Spaces {
		if _, ok := lookup[sp.SpaceID]; !ok {
			lookup[sp.SpaceID] = calendarSpaceMeta{FloorName: sp.FloorName, SpaceName: sp.SpaceName}
		}
	}
	return lookup
}

func (h *ExportHandler) ExportCalendarExcel(c *gin.Context) {
	from, to, ok := parseCalendarExportRange(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	payload, err := availability.CalendarData(ctx, h.db, from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	lookup := calendarSpaceLookup(*payload)

	f := excelize.NewFile()
	sheet := "Calendar"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{"Date", "Floor", "Space", "Slot", "Time", "Event", "Ref", "Client", "Status", "Attendees"}
	headerStyle := excelHeaderStyle(f)
	for i, hdr := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, hdr)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	rowIdx := 2
	writeRow := func(date, floor, space, slot, timeRange, event, ref, client, status string, attendees int) {
		f.SetCellValue(sheet, cellName(1, rowIdx), date)
		f.SetCellValue(sheet, cellName(2, rowIdx), floor)
		f.SetCellValue(sheet, cellName(3, rowIdx), space)
		f.SetCellValue(sheet, cellName(4, rowIdx), slot)
		f.SetCellValue(sheet, cellName(5, rowIdx), timeRange)
		f.SetCellValue(sheet, cellName(6, rowIdx), event)
		f.SetCellValue(sheet, cellName(7, rowIdx), ref)
		f.SetCellValue(sheet, cellName(8, rowIdx), client)
		f.SetCellValue(sheet, cellName(9, rowIdx), status)
		f.SetCellValue(sheet, cellName(10, rowIdx), attendees)
		rowIdx++
	}

	for _, b := range payload.Blocks {
		meta := lookup[b.SpaceID]
		status := b.StatusLabel
		if status == "" {
			status = b.Status
		}
		writeRow(b.Date, meta.FloorName, meta.SpaceName, b.Label,
			fmt.Sprintf("%s - %s", b.StartTime, b.EndTime),
			b.EventName, b.RefNumber, b.ClientName, status, b.AttendeeCount)
	}
	for _, u := range payload.Unassigned {
		status := u.StatusLabel
		if status == "" {
			status = u.Status
		}
		writeRow(u.Date, "", "", u.Label,
			fmt.Sprintf("%s - %s", u.StartTime, u.EndTime),
			u.EventName, u.RefNumber, u.ClientName, status, u.AttendeeCount)
	}

	if rowIdx == 2 {
		f.SetCellValue(sheet, cellName(1, rowIdx), "No bookings in this range")
		rowIdx++
	}

	lastRow := rowIdx - 1
	if lastRow < 1 {
		lastRow = 1
	}
	finalizeExcelSheet(f, sheet, 10, lastRow)
	for i, w := range []float64{12, 16, 20, 14, 14, 28, 14, 20, 14, 10} {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth(sheet, col, col, w)
	}

	audit.LogAudit(h.db, c, 0, "", "", "excel_exported", "export", 0,
		fmt.Sprintf("exported calendar Excel %s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")), "", "")

	writeExcelResponse(c, f, fmt.Sprintf("calendar_%s_%s.xlsx", from.Format("20060102"), to.Format("20060102")))
}

func (h *ExportHandler) ExportCalendarPDF(c *gin.Context) {
	from, to, ok := parseCalendarExportRange(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	payload, err := availability.CalendarData(ctx, h.db, from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	lookup := calendarSpaceLookup(*payload)
	title := fmt.Sprintf("CALENDAR — %s to %s", from.Format("02 Jan 2006"), to.Format("02 Jan 2006"))
	pdf := newLandscapePDF(title)

	pdffonts.SetFont(pdf, "", 10)
	pdf.SetTextColor(10, 10, 10)
	pdf.CellFormat(0, 7, fmt.Sprintf("Bookings: %d  |  Unassigned: %d", len(payload.Blocks), len(payload.Unassigned)), "", 1, "L", false, 0, "")
	pdf.Ln(2)

	cols := []string{"Date", "Floor", "Space", "Slot", "Time", "Event", "Ref", "Client", "Status"}
	widths := []float64{22, 22, 28, 18, 22, 38, 22, 28, 22}
	drawTableHeader(pdf, cols, widths)

	rowIdx := 0
	writePDFRow := func(date, floor, space, slot, timeRange, event, ref, client, status string) {
		if pdf.GetY() > 185 {
			pdf.AddPage()
			drawTableHeader(pdf, cols, widths)
			rowIdx = 0
		}
		drawTableRow(pdf, []string{date, floor, space, slot, timeRange, event, ref, client, status}, widths, rowIdx)
		rowIdx++
	}

	for _, b := range payload.Blocks {
		meta := lookup[b.SpaceID]
		status := b.StatusLabel
		if status == "" {
			status = b.Status
		}
		writePDFRow(b.Date, meta.FloorName, meta.SpaceName, b.Label,
			fmt.Sprintf("%s-%s", b.StartTime, b.EndTime),
			b.EventName, b.RefNumber, b.ClientName, status)
	}
	for _, u := range payload.Unassigned {
		status := u.StatusLabel
		if status == "" {
			status = u.Status
		}
		writePDFRow(u.Date, "—", "—", u.Label,
			fmt.Sprintf("%s-%s", u.StartTime, u.EndTime),
			u.EventName, u.RefNumber, u.ClientName, status)
	}

	if len(payload.Blocks) == 0 && len(payload.Unassigned) == 0 {
		drawTableRow(pdf, []string{"—", "—", "—", "—", "—", "No bookings in this range", "—", "—", "—"}, widths, 0)
	}

	addFooterTimestamp(pdf)

	audit.LogAudit(h.db, c, 0, "", "", "pdf_exported", "export", 0,
		fmt.Sprintf("exported calendar PDF %s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")), "", "")

	writePDFResponse(c, pdf, fmt.Sprintf("calendar_%s_%s.pdf", from.Format("20060102"), to.Format("20060102")))
}

// ────────────────────────────── Utility Helpers ──────────────────────────────

func formatTime(t *time.Time) string {
	if t == nil {
		return "N/A"
	}
	return t.Format("02 Jan 2006 15:04")
}

func boolToYesNo(b bool) string {
	if b {
		return "Yes"
	}
	return "No"
}

func cellName(col, row int) string {
	name, _ := excelize.CoordinatesToCellName(col, row)
	return name
}

func colLetter(col int) string {
	name, _ := excelize.ColumnNumberToName(col)
	return name
}

func excelHeaderStyle(f *excelize.File) int {
	return mustStyle(f, &excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 10},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{exportBrandOrange}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border: []excelize.Border{
			{Type: "bottom", Color: exportBrandBlack, Style: 2},
		},
	})
}

func excelFillStyle(f *excelize.File, color string) int {
	return mustStyle(f, &excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Color: []string{color}, Pattern: 1},
	})
}

// finalizeExcelSheet sets the used range for compatibility with Excel and OnlyOffice.
// AutoFilter and SetPanes are intentionally omitted — excelize emits metadata that
// breaks Microsoft Excel (mobile/desktop) and OnlyOffice/Collabora.
func finalizeExcelSheet(f *excelize.File, sheet string, lastCol, lastRow int) {
	if lastRow < 1 {
		lastRow = 1
	}
	_ = f.SetSheetDimension(sheet, fmt.Sprintf("A1:%s%d", colLetter(lastCol), lastRow))
}

func writeExcelResponse(c *gin.Context, f *excelize.File, filename string) {
	defer f.Close()
	buf, err := f.WriteToBuffer()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate Excel"})
		return
	}
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Header("Content-Length", strconv.Itoa(buf.Len()))
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}

func mustStyle(f *excelize.File, style *excelize.Style) int {
	id, err := f.NewStyle(style)
	if err != nil {
		return 0
	}
	return id
}
