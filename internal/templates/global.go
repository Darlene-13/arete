package templates

import (
	"slices"
	"strconv"
	"strings"
	"uuid"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

type RecordForm struct {
	Section                              models.Section
	Atlas                                *models.Atlas
	Heading, Action, Cancel, Tags, Alert string
	In                                   models.RecordInput
	Errors                               fault.Invalid
}

type RecordData struct {
	Section models.Section
	Atlas   *models.Atlas
	Record  *models.Record
	Tags    []string
	Linked  []db.ListLinkedRow
}

func (f RecordForm) name(x models.Field) string {
	if v, ok := f.In.Names[x.Key]; ok {
		return v
	}
	for _, id := range f.In.Refs[x.Key] {
		if r := f.Atlas.Get(id); r != nil {
			return r.Title
		}
	}
	return ""
}

func (f RecordForm) open(i int, g models.FieldGroup) bool {
	if i == 0 || f.Section.Kind == models.KindProfile {
		return true
	}
	return slices.ContainsFunc(g.Fields, func(x models.Field) bool { return f.Errors[x.Key] != "" })
}

func (f RecordForm) filled(g models.FieldGroup) string {
	n := 0
	for _, x := range g.Fields {
		if f.In.Data[x.Key] != "" || len(f.In.Refs[x.Key]) > 0 {
			n++
		}
	}
	if n == 0 {
		return ""
	}
	return num(n) + " of " + num(len(g.Fields)) + " filled in"
}

func recordHref(r *models.Record) string { return href(r.Kind, r.ID) }

func placed(a *models.Atlas, r *models.Record) string {
	if u := a.University(r); u != nil {
		return r.Title + ", " + u.Title
	}
	return r.Title
}

func names(records []*models.Record) string {
	out := make([]string, len(records))
	for i, r := range records {
		out[i] = r.Title
	}
	return strings.Join(out, ", ")
}

func amount(n float64) string {
	s := strconv.FormatFloat(n, 'f', 0, 64)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func money(n float64, currency string) string { return strings.TrimSpace(currency + " " + amount(n)) }

func costText(c models.Cost) string {
	if !c.HasSome {
		return ""
	}
	s := money(c.PerYear, c.Currency) + " a year"
	if !c.Complete {
		return s + " so far"
	}
	if c.InUSD && c.Currency != "USD" {
		s += ", about " + money(c.USD, "USD")
	}
	return s
}

func one(n float64) string { return strconv.FormatFloat(n, 'f', 1, 64) }

func shown(a *models.Atlas, r *models.Record, f models.Field) string {
	v := r.Data[f.Key]
	switch f.Type {
	case models.FieldRef, models.FieldRefs:
		return names(a.Targets(r, f.Key))
	case models.FieldSelect:
		return label(v)
	case models.FieldMoney:
		if n, ok := r.Number(f.Key); ok {
			currency := ""
			if c := a.Countries(r); len(c) > 0 {
				currency = c[0].Data["currency"]
			}
			return money(n, currency)
		}
	case models.FieldDay:
		if d := r.Day(f.Key); d != nil {
			return shortDay(*d)
		}
	case models.FieldScore:
		if v != "" {
			return v + " out of 10"
		}
	case models.FieldRating:
		if v != "" {
			return v + " out of 5"
		}
	}
	return v
}

func present(a *models.Atlas, r *models.Record, fields []models.Field) (out []models.Field) {
	for _, f := range fields {
		if shown(a, r, f) != "" {
			out = append(out, f)
		}
	}
	return out
}

func missing(a *models.Atlas, r *models.Record, s models.Section) string {
	var out []string
	for _, f := range s.Fields() {
		if shown(a, r, f) == "" && f.Key != "notes" && !strings.HasPrefix(f.Key, "next_action") && !strings.HasSuffix(f.Key, "_note") {
			out = append(out, strings.ToLower(f.Label[:1])+f.Label[1:])
		}
	}
	return strings.Join(out, ", ")
}

func rows(a *models.Atlas, records []*models.Record, fields []models.Field) (out []models.Field) {
	for _, f := range fields {
		if slices.ContainsFunc(records, func(r *models.Record) bool { return shown(a, r, f) != "" }) {
			out = append(out, f)
		}
	}
	return out
}

func filterField(s models.Section, key string) models.Field {
	f, _ := s.Field(key)
	return f
}

func filtering(f models.Filter) bool {
	return len(f.Values) > 0 || f.Funding != "" || f.Country != (uuid.UUID{})
}

var sortNames = map[string]string{"score": "Best score first", "deadline": "Next deadline first", "cost": "Lowest cost first", "name": "Name", "realism": "Most realistic first"}

func stages(a *models.Atlas) map[string]int {
	out := map[string]int{}
	for _, r := range a.Of(models.KindFunding) {
		out[r.Data["status"]]++
	}
	return out
}

func verdictClass(v string) string {
	switch v {
	case models.FundedFully, "eligible", "awarded":
		return "chip chip-good"
	case models.FundedNot, "ineligible", "rejected":
		return "chip chip-bad"
	}
	return "chip"
}

type globalSummary struct {
	Programmes, Routes, Funded int
	Ranked, Pathways, Stale    []*models.Record
	Upcoming                   []models.Dated
}

func summarise(a *models.Atlas) (s globalSummary) {
	programmes, _ := models.SectionByKind(models.KindProgramme)
	pathways, _ := models.SectionByKind(models.KindPathway)
	for _, r := range a.List(programmes, models.Filter{Sort: "score"}) {
		s.Programmes++
		switch a.Verdict(r) {
		case models.FundedFully:
			s.Funded++
			s.Routes++
		case models.FundedPartly, models.FundedPossible:
			s.Routes++
		}
		if r.Scored() && r.Data["eligibility"] != "ineligible" && len(s.Ranked) < 5 {
			s.Ranked = append(s.Ranked, r)
		}
	}
	s.Pathways = a.List(pathways, models.Filter{Sort: "realism"})
	for _, x := range models.Sections {
		for _, r := range a.Of(x.Kind) {
			if a.Stale(r) {
				s.Stale = append(s.Stale, r)
			}
		}
	}
	s.Upcoming = a.Upcoming(90)
	return s
}

func ImportResult(added, skipped int) string {
	s := plural(int64(added), "record", "records") + " added."
	if skipped > 0 {
		s += " " + plural(int64(skipped), "was", "were") + " already here and left as they are."
	}
	return s
}

func containsID(ids []uuid.UUID, id uuid.UUID) bool { return slices.Contains(ids, id) }

func lines(s string) []string { return strings.Fields(s) }

func lowerFirst(s string) string { return strings.ToLower(s[:1]) + s[1:] }

func fundingHeadline(s globalSummary) string {
	if s.Programmes == 1 {
		switch {
		case s.Funded == 1:
			return "Your programme is fully funded."
		case s.Routes == 1:
			return "Your programme has a possible funding route, but it isn’t fully funded yet."
		}
		return "Your programme has no funding route yet."
	}
	total := num(s.Programmes) + " programmes"
	switch {
	case s.Funded > 0:
		return num(s.Funded) + " of your " + total + " fully funded."
	case s.Routes > 0:
		return num(s.Routes) + " of your " + total + " with a possible funding route. None fully funded yet."
	}
	return "None of your " + total + " has a funding route yet."
}
