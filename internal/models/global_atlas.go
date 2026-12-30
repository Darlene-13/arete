package models

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/Darlene-13/arete/internal/civil"
)

const staleAfterDays = 180

type Record struct {
	ID      uuid.UUID
	Kind    string
	Title   string
	Data    map[string]string
	Refs    map[string][]uuid.UUID
	Version int32
}

type Atlas struct {
	Today   time.Time
	records []*Record
	byID    map[uuid.UUID]*Record
}

func (a *Atlas) add(r *Record) {
	if a.byID[r.ID] != nil {
		a.records = slices.DeleteFunc(a.records, func(x *Record) bool { return x.ID == r.ID })
	}
	a.records = append(a.records, r)
	a.byID[r.ID] = r
}

func (a *Atlas) Get(id uuid.UUID) *Record { return a.byID[id] }

func (a *Atlas) Of(kind string) (out []*Record) {
	for _, r := range a.records {
		if r.Kind == kind {
			out = append(out, r)
		}
	}
	return out
}

func (a *Atlas) Find(kind, title string) *Record {
	for _, r := range a.records {
		if r.Kind == kind && strings.EqualFold(r.Title, strings.TrimSpace(title)) {
			return r
		}
	}
	return nil
}

func (a *Atlas) has(sec Section, in RecordInput) bool {
	if sec.Kind == KindProfile {
		return a.Profile() != nil
	}
	return slices.ContainsFunc(a.Of(sec.Kind), func(r *Record) bool {
		return strings.EqualFold(r.Title, strings.TrimSpace(in.Title)) && slices.Equal(r.Refs["university"], in.Refs["university"])
	})
}

func (a *Atlas) Profile() *Record {
	if p := a.Of(KindProfile); len(p) > 0 {
		return p[0]
	}
	return nil
}

func (a *Atlas) Targets(r *Record, field string) (out []*Record) {
	for _, id := range r.Refs[field] {
		if t := a.byID[id]; t != nil {
			out = append(out, t)
		}
	}
	return out
}

func (a *Atlas) Pointing(r *Record, kind string) (out []*Record) {
	for _, x := range a.Of(kind) {
		for _, ids := range x.Refs {
			if slices.Contains(ids, r.ID) {
				out = append(out, x)
				break
			}
		}
	}
	return out
}

func (a *Atlas) University(r *Record) *Record {
	if u := a.Targets(r, "university"); len(u) > 0 {
		return u[0]
	}
	return nil
}

func (a *Atlas) Countries(r *Record) []*Record {
	switch r.Kind {
	case KindCountry:
		return []*Record{r}
	case KindUniversity:
		return a.Targets(r, "country")
	case KindProgramme:
		if u := a.University(r); u != nil {
			return a.Targets(u, "country")
		}
	case KindFunding:
		out := a.Targets(r, "countries")
		for _, field := range []string{"universities", "programmes"} {
			for _, t := range a.Targets(r, field) {
				for _, c := range a.Countries(t) {
					if !slices.Contains(out, c) {
						out = append(out, c)
					}
				}
			}
		}
		return out
	}
	return nil
}

func (r *Record) Number(key string) (float64, bool) {
	n, err := strconv.ParseFloat(r.Data[key], 64)
	return n, err == nil
}

func (r *Record) Day(key string) *time.Time {
	d, err := civil.Parse(r.Data[key])
	if err != nil {
		return nil
	}
	return &d
}

type Cost struct {
	PerYear, Whole    float64
	Currency          string
	USD               float64
	Complete, InUSD   bool
	HasWhole, HasSome bool
}

func (a *Atlas) Cost(r *Record) (c Cost) {
	tuition, hasTuition := r.Number("tuition")
	living, hasLiving := r.Number("living")
	other, hasOther := r.Number("other_costs")
	c.PerYear, c.Complete, c.HasSome = tuition+living+other, hasTuition && hasLiving, hasTuition || hasLiving || hasOther
	if months, ok := r.Number("months"); ok && c.Complete {
		c.Whole, c.HasWhole = c.PerYear*months/12, true
	}
	if countries := a.Countries(r); len(countries) > 0 {
		c.Currency = countries[0].Data["currency"]
		if rate, ok := countries[0].Number("usd_rate"); ok {
			c.USD, c.InUSD = c.PerYear*rate, true
		}
	}
	return c
}

var scoreWeights = []struct {
	Key    string
	Weight float64
}{{"funding_score", 30}, {"academic_score", 25}, {"financial_score", 25}, {"career_score", 20}}

func (r *Record) Overall() (score float64, scored int) {
	for _, w := range scoreWeights {
		if n, ok := r.Number(w.Key); ok {
			score += n * w.Weight / 100
			scored++
		}
	}
	return score, scored
}

func (r *Record) Scored() bool { _, n := r.Overall(); return n == len(scoreWeights) }

const (
	FundedFully    = "funded"
	FundedPartly   = "partly_funded"
	FundedPossible = "possible_funding"
	FundedNot      = "no_funding_route"
)

var FundingVerdicts = []string{FundedFully, FundedPartly, FundedPossible, FundedNot}

func (r *Record) closed() bool {
	return slices.Contains([]string{"rejected", "not_pursuing"}, r.Data["status"]) || r.Data["eligibility"] == "ineligible" || r.Data["type"] == "self_funded"
}

func (a *Atlas) FundingFor(programme *Record) (direct, countryWide []*Record) {
	university := a.University(programme)
	countries := a.Countries(programme)
	for _, f := range a.Of(KindFunding) {
		switch {
		case slices.Contains(f.Refs["programmes"], programme.ID):
			direct = append(direct, f)
		case len(f.Refs["programmes"]) > 0:
		case university != nil && slices.Contains(f.Refs["universities"], university.ID):
			direct = append(direct, f)
		case len(f.Refs["universities"]) == 0 && slices.ContainsFunc(countries, func(c *Record) bool { return slices.Contains(f.Refs["countries"], c.ID) }):
			countryWide = append(countryWide, f)
		}
	}
	return direct, countryWide
}

func (a *Atlas) Verdict(programme *Record) string {
	verdict := FundedNot
	direct, _ := a.FundingFor(programme)
	for _, f := range direct {
		named := slices.Contains(f.Refs["programmes"], programme.ID)
		switch {
		case f.closed():
		case f.Data["status"] == "awarded" && named && f.Data["type"] == "fully_funded":
			return FundedFully
		case f.Data["status"] == "awarded" && named:
			verdict = FundedPartly
		case verdict == FundedNot:
			verdict = FundedPossible
		}
	}
	return verdict
}

type Realism struct {
	Groups       []GroupRating
	Score        float64
	Weakest      string
	Rated, Total int
	Known        bool
}

type GroupRating struct {
	Name         string
	Average      float64
	Rated, Total int
}

func (r *Record) Realism() (out Realism) {
	for _, g := range PathwayCriteria {
		rating := GroupRating{Name: g.Name, Total: len(g.Criteria)}
		for _, c := range g.Criteria {
			if n, ok := r.Number(c.Key + "_rating"); ok {
				rating.Average += n
				rating.Rated++
			}
		}
		if rating.Rated > 0 {
			rating.Average /= float64(rating.Rated)
		}
		out.Groups = append(out.Groups, rating)
	}
	entry, money := out.Groups[0], out.Groups[1]
	out.Rated, out.Total = entry.Rated+money.Rated, entry.Total+money.Total
	out.Known = out.Rated == out.Total
	if out.Known {
		out.Score, out.Weakest = entry.Average, entry.Name
		if money.Average < entry.Average {
			out.Score, out.Weakest = money.Average, money.Name
		}
	}
	return out
}

func (a *Atlas) Stale(r *Record) bool {
	sec, _ := SectionByKind(r.Kind)
	if _, tracked := sec.Field("verified"); !tracked || r.closed() {
		return false
	}
	d := r.Day("verified")
	return d == nil || a.Today.Sub(*d).Hours()/24 > staleAfterDays
}

type Dated struct {
	Record *Record
	Day    time.Time
	What   string
}

func (a *Atlas) Upcoming(days int) (out []Dated) {
	until := a.Today.AddDate(0, 0, days)
	for _, r := range a.records {
		if r.closed() {
			continue
		}
		applied := slices.Contains([]string{"submitted", "interview", "awarded"}, r.Data["status"])
		if d := r.Day("deadline"); d != nil && !applied && !d.Before(a.Today) && !d.After(until) {
			out = append(out, Dated{r, *d, "Deadline"})
		}
		if d := r.Day("opens"); d != nil && !applied && !d.Before(a.Today) && !d.After(until) {
			out = append(out, Dated{r, *d, "Opens"})
		}
		if d := r.Day("next_action_day"); d != nil && !d.After(until) {
			out = append(out, Dated{r, *d, r.Data["next_action"]})
		}
	}
	slices.SortStableFunc(out, func(x, y Dated) int { return x.Day.Compare(y.Day) })
	return out
}

type Filter struct {
	Country uuid.UUID
	Values  map[string]string
	Funding string
	Sort    string
}

func (a *Atlas) List(sec Section, f Filter) []*Record {
	var out []*Record
	for _, r := range a.Of(sec.Kind) {
		inCountry := f.Country == (uuid.UUID{}) || slices.ContainsFunc(a.Countries(r), func(c *Record) bool { return c.ID == f.Country })
		matches := inCountry && (f.Funding == "" || a.Verdict(r) == f.Funding)
		for key, value := range f.Values {
			matches = matches && r.Data[key] == value
		}
		if matches {
			out = append(out, r)
		}
	}
	byTitle := func(x, y *Record) int { return strings.Compare(strings.ToLower(x.Title), strings.ToLower(y.Title)) }
	rank := func(x, y *Record) int { return 0 }
	switch f.Sort {
	case "score":
		rank = func(x, y *Record) int {
			sx, _ := x.Overall()
			sy, _ := y.Overall()
			return knownFirst(x.Scored(), y.Scored(), sy, sx)
		}
	case "realism":
		rank = func(x, y *Record) int {
			rx, ry := x.Realism(), y.Realism()
			return knownFirst(rx.Known, ry.Known, ry.Score, rx.Score)
		}
	case "cost":
		rank = func(x, y *Record) int {
			cx, cy := a.Cost(x), a.Cost(y)
			return knownFirst(cx.Complete && cx.InUSD, cy.Complete && cy.InUSD, cx.USD, cy.USD)
		}
	case "deadline":
		rank = func(x, y *Record) int {
			dx, dy := x.Day("deadline"), y.Day("deadline")
			future := func(d *time.Time) bool { return d != nil && !d.Before(a.Today) }
			return knownFirst(future(dx), future(dy), x.Data["deadline"], y.Data["deadline"])
		}
	}
	slices.SortStableFunc(out, func(x, y *Record) int { return cmp.Or(rank(x, y), byTitle(x, y)) })
	return out
}

func knownFirst[T cmp.Ordered](knownX, knownY bool, x, y T) int {
	switch {
	case knownX && knownY:
		return cmp.Compare(x, y)
	case knownX:
		return -1
	case knownY:
		return 1
	}
	return 0
}
