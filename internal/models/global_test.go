package models

import (
	"errors"
	"testing"
	"uuid"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/fault"
)

func atlasOf(records ...*Record) *Atlas {
	a := &Atlas{Today: civil.Date(2026, 12, 30), byID: map[uuid.UUID]*Record{}}
	for _, r := range records {
		if r.Data == nil {
			r.Data = map[string]string{}
		}
		a.add(r)
	}
	return a
}

func record(kind, title string, data map[string]string, refs map[string][]uuid.UUID) *Record {
	return &Record{ID: uuid.NewV7(), Kind: kind, Title: title, Data: data, Refs: refs}
}

func TestSectionsAreWellFormed(t *testing.T) {
	t.Parallel()
	for _, s := range append([]Section{Profile}, Sections...) {
		seen := map[string]bool{"title": true, "version": true, "tags": true}
		for _, f := range s.Fields() {
			if seen[f.Key] {
				t.Errorf("%s: %q is used twice or reserved", s.Slug, f.Key)
			}
			seen[f.Key] = true
			if (f.Type == FieldSelect) != (len(f.Options) > 0) {
				t.Errorf("%s.%s: only a choice has options", s.Slug, f.Key)
			}
			if _, ok := SectionByKind(f.Target); (f.Type == FieldRef || f.Type == FieldRefs) != ok {
				t.Errorf("%s.%s: links need a known target", s.Slug, f.Key)
			}
		}
		for _, key := range s.Filters {
			if f, _ := s.Field(key); f.Type != FieldSelect {
				t.Errorf("%s: cannot filter by %q", s.Slug, key)
			}
		}
	}
}

func TestAdmissionWithoutMoneyIsNotFunded(t *testing.T) {
	t.Parallel()
	country := record(KindCountry, "Elsewhere", map[string]string{"currency": "GBP", "usd_rate": "1.25"}, nil)
	university := record(KindUniversity, "U", nil, map[string][]uuid.UUID{"country": {country.ID}})
	programme := record(KindProgramme, "P", map[string]string{"eligibility": "eligible"}, map[string][]uuid.UUID{"university": {university.ID}})
	fund := func(status, kind string, refs map[string][]uuid.UUID) *Record {
		return record(KindFunding, "F", map[string]string{"status": status, "type": kind}, refs)
	}
	named, across, wide := map[string][]uuid.UUID{"programmes": {programme.ID}}, map[string][]uuid.UUID{"universities": {university.ID}}, map[string][]uuid.UUID{"countries": {country.ID}}
	for name, c := range map[string]struct {
		funds []*Record
		want  string
	}{
		"nothing linked":                   {nil, FundedNot},
		"only country-wide":                {[]*Record{fund("discovered", "fully_funded", wide)}, FundedNot},
		"possible assistantship":           {[]*Record{fund("eligible", "research_assistantship", named)}, FundedPossible},
		"university fund":                  {[]*Record{fund("discovered", "fellowship", across)}, FundedPossible},
		"award not tied to this programme": {[]*Record{fund("awarded", "fully_funded", across)}, FundedPossible},
		"rejected":                         {[]*Record{fund("rejected", "fully_funded", named)}, FundedNot},
		"paying for it alone":              {[]*Record{fund("eligible", "self_funded", named)}, FundedNot},
		"tuition only":                     {[]*Record{fund("awarded", "full_tuition", named), fund("discovered", "fellowship", named)}, FundedPartly},
		"full award":                       {[]*Record{fund("discovered", "fellowship", named), fund("awarded", "fully_funded", named)}, FundedFully},
	} {
		if got := atlasOf(append(c.funds, country, university, programme)...).Verdict(programme); got != c.want {
			t.Errorf("%s: got %s, want %s", name, got, c.want)
		}
	}
}

func TestCostNeedsTuitionAndLiving(t *testing.T) {
	t.Parallel()
	country := record(KindCountry, "Elsewhere", map[string]string{"currency": "GBP", "usd_rate": "1.25"}, nil)
	university := record(KindUniversity, "U", nil, map[string][]uuid.UUID{"country": {country.ID}})
	p := record(KindProgramme, "P", map[string]string{"tuition": "20000", "months": "18"}, map[string][]uuid.UUID{"university": {university.ID}})
	a := atlasOf(country, university, p)
	if c := a.Cost(p); c.Complete || c.HasWhole {
		t.Errorf("a cost without living expenses is not complete: %+v", c)
	}
	p.Data["living"] = "12000"
	if c := a.Cost(p); !c.Complete || c.PerYear != 32000 || c.USD != 40000 || c.Whole != 48000 || c.Currency != "GBP" {
		t.Errorf("got %+v", c)
	}
}

func TestRealismIsTheWeakerHalf(t *testing.T) {
	t.Parallel()
	r := record(KindPathway, "R", map[string]string{}, nil)
	for _, c := range PathwayCriteria[0].Criteria {
		r.Data[c.Key+"_rating"] = "5"
	}
	if r.Realism().Known {
		t.Error("realism must wait until the money is rated too")
	}
	for _, c := range PathwayCriteria[1].Criteria {
		r.Data[c.Key+"_rating"] = "2"
	}
	if got := r.Realism(); !got.Known || got.Score != 2 || got.Weakest != "Paying for it" {
		t.Errorf("got %+v", got)
	}
}

func TestOverallNeedsEveryScore(t *testing.T) {
	t.Parallel()
	r := record(KindProgramme, "P", map[string]string{"funding_score": "10", "academic_score": "4", "financial_score": "2"}, nil)
	if r.Scored() {
		t.Error("three scores are not enough")
	}
	r.Data["career_score"] = "10"
	if got, _ := r.Overall(); !r.Scored() || got != 6.5 {
		t.Errorf("got %v, want 6.5", got)
	}
}

func TestClaimsNeedEvidence(t *testing.T) {
	t.Parallel()
	today := civil.Date(2026, 12, 30)
	proof := map[string]string{"sources": "https://example.org/a", "verified": "2026-12-01"}
	with := func(base map[string]string, extra ...string) map[string]string {
		out := map[string]string{}
		for k, v := range base {
			out[k] = v
		}
		for i := 0; i < len(extra); i += 2 {
			out[extra[i]] = extra[i+1]
		}
		return out
	}
	for name, c := range map[string]struct {
		kind  string
		data  map[string]string
		field string
	}{
		"new funding":                {KindFunding, with(nil), ""},
		"guaranteed without source":  {KindFunding, with(nil, "certainty", "confirmed"), "certainty"},
		"guaranteed with source":     {KindFunding, with(proof, "certainty", "confirmed"), ""},
		"award that isn't confirmed": {KindFunding, with(proof, "certainty", "competitive", "status", "awarded"), "status"},
		"closes before it opens":     {KindFunding, with(nil, "opens", "2027-03-01", "deadline", "2027-02-01"), "deadline"},
		"eligible without a reason":  {KindProgramme, with(nil, "eligibility", "eligible"), "eligibility_reason"},
		"verified tomorrow":          {KindProgramme, with(nil, "verified", "2026-12-31"), "verified"},
		"unsafe link":                {KindProgramme, with(nil, "website", "javascript:alert(1)"), "website"},
		"tuition in words":           {KindProgramme, with(nil, "tuition", "a lot"), "tuition"},
		"tuition with commas":        {KindProgramme, with(nil, "tuition", "20,500"), ""},
		"score out of range":         {KindProgramme, with(nil, "career_score", "11"), "career_score"},
		"unknown field":              {KindProgramme, with(nil, "surprise", "x"), "surprise"},
		"currency by name":           {KindCountry, with(nil, "currency", "dollars"), "currency"},
		"lower-case currency":        {KindCountry, with(nil, "currency", "usd", "usd_rate", "1"), ""},
	} {
		sec, _ := SectionByKind(c.kind)
		in := RecordInput{ID: uuid.NewV7(), Title: "X", Data: c.data}
		_, err := in.prepare(sec, today)
		var invalid fault.Invalid
		errors.As(err, &invalid)
		if (c.field == "") != (err == nil) || (c.field != "" && invalid[c.field] == "") {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
