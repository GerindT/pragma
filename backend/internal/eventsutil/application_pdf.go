package eventsutil

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ApplicationField is a labeled row for PDF/display export.
type ApplicationField struct {
	Label string
	Value string
}

// ApplicationSections groups application fields by section title.
type ApplicationSections struct {
	Sections []struct {
		Title  string
		Fields []ApplicationField
	}
}

var applicationFieldLabels = map[string]string{
	"emertimi_i_ambjentit": "Space name",
	"pozicionimi":          "Position",
	"kategoria_e_sherbimit": "Service category",
	"siperfaqja":           "Area (m²)",
	"planimetria":          "Floor plan",
	"subjekti":             "Entity name",
	"nipt":                 "NIPT (tax ID)",
	"adresa":               "Address",
	"qyteti":               "City",
	"lloji_i_entitetit":    "Entity type",
	"viti_i_themelimit":    "Year founded",
	"xhiro_vjetore":        "Annual turnover (EUR)",
	"numri_i_punonjesve":   "Number of employees",
	"email":                "Email",
	"telefon":              "Phone",
	"oferta_juaj_per_m2_eur":     "Offer per m² (EUR)",
	"qira_mujore_sipas_ofertes":  "Monthly rent per offer (EUR)",
	"kategoria_e_sherbimit_oferte": "Service category (offer)",
}

var docFieldLabels = map[string]string{
	"profili_i_kompanise": "Company profile",
	"ekstrakt_qkb":        "QKB extract",
	"certifikate_e_nr_te_punonjesve": "Employee count certificate",
	"vertetim_i_mosdenimit": "Non-debt certificate",
	"vertetim_per_mungese_padish": "No lawsuit certificate",
	"vertetim_qe_kompania_nuk_eshte_proces_likujdimi": "Not in liquidation",
	"vertetim_qe_kompania_s_ka_detyrime_taksash": "No tax debt",
	"pasqyrat_financiare": "Financial statements",
	"oferta_financiare":   "Financial offer",
	"koncepti":            "Concept",
	"dokumente_te_tjera":  "Other documents",
}

// FormatApplicationForExport parses rental JSON into labeled sections.
func FormatApplicationForExport(specialRequirements string) (ApplicationSections, bool) {
	if !IsRentalApplication(specialRequirements) {
		return ApplicationSections{}, false
	}
	var app map[string]json.RawMessage
	if err := json.Unmarshal([]byte(specialRequirements), &app); err != nil {
		return ApplicationSections{}, false
	}

	out := ApplicationSections{}
	addSection := func(title string, sectionKey string, keys []string) {
		sec := struct {
			Title  string
			Fields []ApplicationField
		}{Title: title}
		var section map[string]interface{}
		if raw, ok := app[sectionKey]; ok {
			_ = json.Unmarshal(raw, &section)
		}
		for _, k := range keys {
			val := fmt.Sprintf("%v", section[k])
			if val == "" || val == "<nil>" {
				continue
			}
			label := applicationFieldLabels[k]
			if label == "" {
				label = strings.ReplaceAll(k, "_", " ")
			}
			sec.Fields = append(sec.Fields, ApplicationField{Label: label, Value: val})
		}
		if len(sec.Fields) > 0 {
			out.Sections = append(out.Sections, sec)
		}
	}

	addSection("Application for", "aplikim_per", []string{
		"emertimi_i_ambjentit", "pozicionimi", "kategoria_e_sherbimit", "siperfaqja", "planimetria",
	})
	addSection("Applicant information", "informacioni_i_aplikantit", []string{
		"subjekti", "nipt", "adresa", "qyteti", "lloji_i_entitetit", "viti_i_themelimit",
		"xhiro_vjetore", "numri_i_punonjesve", "email", "telefon",
	})
	addSection("Your offer", "oferta_juaj", []string{
		"oferta_juaj_per_m2_eur", "qira_mujore_sipas_ofertes", "kategoria_e_sherbimit",
	})

	var docs map[string]interface{}
	if raw, ok := app["dokumentet_e_duhura"]; ok {
		_ = json.Unmarshal(raw, &docs)
		docSec := struct {
			Title  string
			Fields []ApplicationField
		}{Title: "Required documents"}
		for k, label := range docFieldLabels {
			if v, ok := docs[k]; ok && fmt.Sprintf("%v", v) != "" {
				docSec.Fields = append(docSec.Fields, ApplicationField{Label: label, Value: fmt.Sprintf("%v", v)})
			}
		}
		if len(docSec.Fields) > 0 {
			out.Sections = append(out.Sections, docSec)
		}
	}

	return out, len(out.Sections) > 0
}
