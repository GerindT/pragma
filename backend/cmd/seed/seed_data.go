package main

import (
	"encoding/json"
	"fmt"
	"time"
)

func dayOff(n int) string {
	return time.Now().AddDate(0, 0, n).Format("2006-01-02")
}

func tsOff(days, hour, min int) string {
	t := time.Now().AddDate(0, 0, days)
	return time.Date(t.Year(), t.Month(), t.Day(), hour, min, 0, 0, time.UTC).Format(time.RFC3339)
}

func tsDaysAgo(days int) string {
	return time.Now().AddDate(0, 0, -days).UTC().Format(time.RFC3339)
}

type slotBooking struct {
	dayOffset       int
	label, start, end string
}

type eventSeed struct {
	name, spaceName, status, statusLabel, eventType string
	startDay, endDay, startHour, endHour, attendees int
	clientName, clientEmail, clientPhone, clientCompany string
	slots                                             []slotBooking
	customerEmail                                     string
	rentalApp                                         bool
	catering, avRequired                              bool
	internalNotes                                     string
	customLayoutPreset                                string
	customLayoutNotes                                 string
	materialsWorkflow                                 string // approved, pending, rejected, mixed
	taskTemplates                                     bool
}

func rentalApplicationJSON(space, company, email, phone string) string {
	app := map[string]interface{}{
		"aplikim_per": map[string]string{
			"emertimi_i_ambjentit":  space,
			"pozicionimi":           "Plaza periferike, kati i parë",
			"kategoria_e_sherbimit": "office",
			"siperfaqja":            "42",
			"planimetria":           "Open plan me dritare të mëdha",
		},
		"informacioni_i_aplikantit": map[string]string{
			"subjekti":             company,
			"nipt":                 "L12345678A",
			"adresa":               "Rruga e Kavajës 45, Tirana",
			"qyteti":               "Tiranë",
			"lloji_i_entitetit":    "shpk",
			"viti_i_themelimit":    "2018",
			"xhiro_vjetore":        "180000",
			"numri_i_punonjesve":   "8",
			"email":                email,
			"telefon":              phone,
		},
		"oferta_juaj": map[string]string{
			"oferta_juaj_per_m2_eur":      "12",
			"qira_mujore_sipas_ofertes":   "504",
			"kategoria_e_sherbimit":       "office",
		},
		"dokumentet_e_duhura": map[string]string{
			"profili_i_kompanise": "Ngarkuar",
			"nipt_certifikata":    "Ngarkuar",
		},
	}
	b, _ := json.Marshal(app)
	return string(b)
}

func demoEvents() []eventSeed {
	return []eventSeed{
		// Past / terminal
		{
			name: "Albanian Innovation Forum 2025", spaceName: "A10", status: "done", statusLabel: "Done",
			startDay: -21, endDay: -21, startHour: 9, endHour: 18, attendees: 150,
			clientName: "Arben Hoxha", clientEmail: "arben@albaniainnovation.al", clientPhone: "+355 69 201 1234", clientCompany: "Albania Innovation Hub",
			eventType: "conference", avRequired: true,
			slots: []slotBooking{{-21, "Full Day", "09:00", "23:00"}},
		},
		{
			name: "Spring Product Launch", spaceName: "A3", status: "done", statusLabel: "Done",
			startDay: -14, endDay: -14, startHour: 10, endHour: 16, attendees: 80,
			clientName: "Besnik Leka", clientEmail: "besnik@digitalsolutions.al", clientPhone: "+355 69 777 8899", clientCompany: "Digital Solutions sh.p.k.",
			eventType: "conference", avRequired: true,
			slots: []slotBooking{{-14, "Morning", "09:00", "13:00"}, {-14, "Afternoon", "14:00", "18:00"}},
		},
		{
			name: "Charity Gala (Cancelled)", spaceName: "A20", status: "cancelled", statusLabel: "Cancelled",
			startDay: -7, endDay: -7, startHour: 18, endHour: 23, attendees: 120,
			clientName: "Diana Prifti", clientEmail: "diana@foundation.org.al", clientPhone: "+355 68 111 2233", clientCompany: "Pyramid Foundation",
			eventType: "performance", catering: true,
			internalNotes: "Client cancelled due to sponsor withdrawal.",
			slots: []slotBooking{{-7, "Evening", "19:00", "23:00"}},
		},

		// Today & this week
		{
			name: "Live TV Broadcast — Morning Show", spaceName: "A4", status: "in_progress", statusLabel: "In Progress",
			startDay: 0, endDay: 0, startHour: 8, endHour: 14, attendees: 60,
			clientName: "RTSH Production", clientEmail: "prod@rtsh.al", clientPhone: "+355 68 200 3000", clientCompany: "RTSH",
			eventType: "performance", avRequired: true, catering: true,
			internalNotes: "Crew on site since 07:00. Extra power strip in AV rack.",
			materialsWorkflow: "approved",
			slots: []slotBooking{{0, "Morning", "09:00", "13:00"}, {0, "Afternoon", "14:00", "18:00"}},
		},
		{
			name: "UX Design Workshop", spaceName: "A2", status: "confirmed", statusLabel: "Confirmed",
			startDay: 1, endDay: 1, startHour: 9, endHour: 17, attendees: 35,
			clientName: "Elena Schmidt", clientEmail: "elena@euprojects.eu", clientPhone: "+355 68 310 5566", clientCompany: "EU Delegation Tirana",
			eventType: "workshop", avRequired: true, taskTemplates: true,
			customLayoutPreset: "classroom",
			customLayoutNotes: "Wheelchair aisle on left; flip chart near entrance.",
			materialsWorkflow: "approved",
			slots: []slotBooking{{1, "Full Day", "09:00", "23:00"}},
		},
		{
			name: "NGO Networking Evening", spaceName: "A5", status: "confirmed", statusLabel: "Confirmed",
			startDay: 2, endDay: 2, startHour: 17, endHour: 22, attendees: 45,
			clientName: "Mirela Kodra", clientEmail: "mirela@artfoundation.al", clientPhone: "+355 69 881 2345", clientCompany: "Albanian Art Foundation",
			eventType: "community", catering: true,
			customLayoutPreset: "banquet",
			customLayoutNotes: "Round tables for 6; vegetarian station near entrance.",
			slots: []slotBooking{{2, "Evening", "19:00", "23:00"}},
		},
		{
			name: "Startup Pitch Night", spaceName: "A3", status: "confirmed", statusLabel: "Confirmed",
			startDay: 3, endDay: 3, startHour: 18, endHour: 22, attendees: 100,
			clientName: "Klodian Gjika", clientEmail: "klodian@startupgrind.al", clientPhone: "+355 67 450 7890", clientCompany: "Startup Grind Tirana",
			eventType: "conference", avRequired: true,
			slots: []slotBooking{{3, "Evening", "19:00", "23:00"}},
		},

		// Scheduling conflict — same space, date, slot (A1 Evening on day +5)
		{
			name: "Corporate Mixer", spaceName: "A1", status: "confirmed", statusLabel: "Confirmed",
			startDay: 5, endDay: 5, startHour: 19, endHour: 23, attendees: 55,
			clientName: "Genti Marku", clientEmail: "gmarku@balfin.al", clientPhone: "+355 68 500 1000", clientCompany: "Balfin Group",
			eventType: "private", catering: true,
			slots: []slotBooking{{5, "Evening", "19:00", "23:00"}},
		},
		{
			name: "Late Meetup (overlap)", spaceName: "A1", status: "pending", statusLabel: "Under Review",
			startDay: 5, endDay: 5, startHour: 19, endHour: 23, attendees: 40,
			clientName: "Anisa Ruseti", clientEmail: "anisa@witech.al", clientPhone: "+355 67 333 4455", clientCompany: "Women in Tech Albania",
			eventType: "community",
			internalNotes: "Potential conflict with Corporate Mixer — needs manager decision.",
			slots: []slotBooking{{5, "Evening", "19:00", "23:00"}},
		},

		// Multi-day
		{
			name: "Startup Weekend Tirana", spaceName: "A13", status: "confirmed", statusLabel: "Confirmed",
			startDay: 7, endDay: 9, startHour: 9, endHour: 18, attendees: 200,
			clientName: "Klodian Gjika", clientEmail: "klodian@startupgrind.al", clientPhone: "+355 67 450 7890", clientCompany: "Startup Grind Tirana",
			eventType: "conference", avRequired: true, catering: true, taskTemplates: true,
			materialsWorkflow: "approved",
			slots: []slotBooking{
				{7, "Full Day", "09:00", "23:00"}, {8, "Full Day", "09:00", "23:00"}, {9, "Full Day", "09:00", "23:00"},
			},
		},

		// Pipeline — review & quotes
		{
			name: "Photography Exhibition Opening", spaceName: "A9", status: "pending", statusLabel: "Under Review",
			startDay: 11, endDay: 11, startHour: 10, endHour: 20, attendees: 80,
			clientName: "Mirela Kodra", clientEmail: "mirela@artfoundation.al", clientPhone: "+355 69 881 2345", clientCompany: "Albanian Art Foundation",
			eventType: "exhibition", materialsWorkflow: "pending",
			slots: []slotBooking{{11, "Full Day", "09:00", "23:00"}},
		},
		{
			name: "Leadership Retreat", spaceName: "A5", status: "pending", statusLabel: "Quote Sent",
			startDay: 13, endDay: 13, startHour: 9, endHour: 17, attendees: 60,
			clientName: "Genti Marku", clientEmail: "gmarku@balfin.al", clientPhone: "+355 68 500 1000", clientCompany: "Balfin Group",
			eventType: "private", catering: true, avRequired: true, materialsWorkflow: "mixed",
			slots: []slotBooking{{13, "Full Day", "09:00", "23:00"}},
		},
		{
			name: "Product Demo Day", spaceName: "A3", status: "pending", statusLabel: "Quote Sent",
			startDay: 15, endDay: 15, startHour: 9, endHour: 18, attendees: 100,
			clientName: "Besnik Leka", clientEmail: "besnik@digitalsolutions.al", clientPhone: "+355 69 777 8899", clientCompany: "Digital Solutions sh.p.k.",
			eventType: "conference", avRequired: true,
			slots: []slotBooking{{15, "Morning", "09:00", "13:00"}, {15, "Afternoon", "14:00", "18:00"}},
		},
		{
			name: "EU Policy Roundtable", spaceName: "A4", status: "review", statusLabel: "Under Review",
			startDay: 8, endDay: 8, startHour: 14, endHour: 18, attendees: 40,
			clientName: "Elena Schmidt", clientEmail: "elena@euprojects.eu", clientPhone: "+355 68 310 5566", clientCompany: "EU Delegation Tirana",
			eventType: "workshop", avRequired: true,
			slots: []slotBooking{{8, "Afternoon", "14:00", "18:00"}},
		},

		// Inquiries & unassigned
		{
			name: "Community Art Fair", spaceName: "A10", status: "draft", statusLabel: "Inquiry",
			startDay: 20, endDay: 20, startHour: 9, endHour: 20, attendees: 300,
			clientName: "Luan Brahimi", clientEmail: "luan@tiranacommunity.al", clientPhone: "+355 67 900 1122", clientCompany: "Tirana Community Arts",
			eventType: "community",
			customLayoutPreset: "exhibition",
			customLayoutNotes: "10 extra whiteboards along south wall; open circulation path in center.",
			slots: []slotBooking{{20, "Full Day", "09:00", "23:00"}},
		},
		{
			name: "Future Tech Summit (TBD space)", spaceName: "", status: "draft", statusLabel: "Inquiry",
			startDay: 22, endDay: 22, startHour: 9, endHour: 18, attendees: 250,
			clientName: "Arben Hoxha", clientEmail: "arben@albaniainnovation.al", clientPhone: "+355 69 201 1234", clientCompany: "Albania Innovation Hub",
			eventType: "conference", avRequired: true,
			internalNotes: "Awaiting space assignment — client prefers A13 or A3.",
		},

		// New spaces — ground floor ring
		{
			name: "Architecture Open House", spaceName: "A11", status: "confirmed", statusLabel: "Confirmed",
			startDay: 4, endDay: 4, startHour: 10, endHour: 18, attendees: 30,
			clientName: "Luan Brahimi", clientEmail: "luan@tiranacommunity.al", clientPhone: "+355 67 900 1122", clientCompany: "Tirana Community Arts",
			eventType: "exhibition",
			materialsWorkflow: "approved",
			slots: []slotBooking{{4, "Full Day", "09:00", "23:00"}},
		},
		{
			name: "Youth Coding Camp", spaceName: "A17", status: "confirmed", statusLabel: "Confirmed",
			startDay: 6, endDay: 6, startHour: 9, endHour: 16, attendees: 28,
			clientName: "Era Dervishi", clientEmail: "era@digitalskills.al", clientPhone: "+355 69 444 5566", clientCompany: "Digital Skills Albania",
			eventType: "workshop", avRequired: true,
			materialsWorkflow: "approved",
			slots: []slotBooking{{6, "Morning", "09:00", "13:00"}, {6, "Afternoon", "14:00", "18:00"}},
		},
		{
			name: "Design Sprint — Day 1", spaceName: "A19", status: "pending", statusLabel: "Under Review",
			startDay: 10, endDay: 10, startHour: 9, endHour: 17, attendees: 24,
			clientName: "Anisa Ruseti", clientEmail: "anisa@witech.al", clientPhone: "+355 67 333 4455", clientCompany: "Women in Tech Albania",
			eventType: "workshop", avRequired: true, materialsWorkflow: "pending",
			slots: []slotBooking{{10, "Full Day", "09:00", "23:00"}},
		},

		// Exterior boxes — new spaces
		{
			name: "Pop-up Fashion Market", spaceName: "BE16", status: "confirmed", statusLabel: "Confirmed",
			startDay: 12, endDay: 12, startHour: 10, endHour: 20, attendees: 40,
			clientName: "Mirela Kodra", clientEmail: "mirela@artfoundation.al", clientPhone: "+355 69 881 2345", clientCompany: "Albanian Art Foundation",
			eventType: "exhibition",
			materialsWorkflow: "approved",
			slots: []slotBooking{{12, "Full Day", "09:00", "23:00"}},
		},
		{
			name: "Outdoor Yoga Retreat", spaceName: "BE15", status: "confirmed", statusLabel: "Confirmed",
			startDay: 14, endDay: 14, startHour: 7, endHour: 12, attendees: 25,
			clientName: "Diana Prifti", clientEmail: "diana@foundation.org.al", clientPhone: "+355 68 111 2233", clientCompany: "Pyramid Foundation",
			eventType: "community",
			materialsWorkflow: "approved",
			slots: []slotBooking{{14, "Morning", "09:00", "13:00"}},
		},

		// Customer portal submissions
		{
			name: "Team Offsite Day", spaceName: "BE6", status: "draft", statusLabel: "Inquiry",
			startDay: 18, endDay: 18, startHour: 9, endHour: 17, attendees: 22,
			clientName: "John Doe", clientEmail: "john@example.com", clientPhone: "+355 69 111 2222", clientCompany: "Doe Enterprises",
			eventType: "private", customerEmail: "john@example.com",
			customLayoutPreset: "boardroom",
			customLayoutNotes: "U-shape table layout; need 2 extra laptops on credenza.",
			slots: []slotBooking{{18, "Full Day", "09:00", "23:00"}},
		},
		{
			name: "Office Space Rental — BE2", spaceName: "BE2", status: "pending", statusLabel: "Under Review",
			startDay: 30, endDay: 30, startHour: 0, endHour: 0, attendees: 0,
			clientName: "Jane Smith", clientEmail: "jane@example.com", clientPhone: "+355 69 333 4444", clientCompany: "Smith & Co",
			eventType: "office", customerEmail: "jane@example.com", rentalApp: true,
		},

		// Bootcamp multi-day exterior box
		{
			name: "Digital Skills Bootcamp", spaceName: "BE8", status: "confirmed", statusLabel: "Confirmed",
			startDay: 25, endDay: 27, startHour: 9, endHour: 17, attendees: 50,
			clientName: "Era Dervishi", clientEmail: "era@digitalskills.al", clientPhone: "+355 69 444 5566", clientCompany: "Digital Skills Albania",
			eventType: "workshop", avRequired: true,
			slots: []slotBooking{
				{25, "Full Day", "09:00", "23:00"}, {26, "Full Day", "09:00", "23:00"}, {27, "Full Day", "09:00", "23:00"},
			},
		},
		{
			name: "Annual Donors Gala", spaceName: "A9", status: "confirmed", statusLabel: "Confirmed",
			startDay: 35, endDay: 35, startHour: 18, endHour: 23, attendees: 170,
			clientName: "Diana Prifti", clientEmail: "diana@foundation.org.al", clientPhone: "+355 68 111 2233", clientCompany: "Pyramid Foundation",
			eventType: "performance", catering: true, avRequired: true,
			materialsWorkflow: "approved",
			slots: []slotBooking{{35, "Evening", "19:00", "23:00"}},
		},
	}
}

func quoteFor(e eventSeed) (float64, string) {
	days := e.endDay - e.startDay + 1
	if days < 1 {
		days = 1
	}
	att := e.attendees
	if att < 20 {
		att = 20
	}
	spaceRental := att * 5 * 8 * days
	if spaceRental < 200 {
		spaceRental = 200
	}
	assetFee := (att/10)*50 + 200
	if e.rentalApp {
		spaceRental = 504 * 3 // ~3 months office quote
		assetFee = 0
	}
	subtotal := spaceRental + assetFee
	staffFee := int(float64(subtotal) * 0.15)
	total := float64(subtotal + staffFee)
	breakdown := fmt.Sprintf(`{"space_rental":%d,"asset_fees":%d,"staff_fee":%d}`, spaceRental, assetFee, staffFee)
	return total, breakdown
}

func changeLogFor(e eventSeed) string {
	return fmt.Sprintf(`[{"action":"event_created","timestamp":"%s","user":"Admin User"},{"action":"status_changed","timestamp":"%s","user":"Event Manager","detail":"Status: %s"}]`,
		tsDaysAgo(30), tsDaysAgo(14), e.statusLabel)
}
