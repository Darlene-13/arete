package models

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

const maxFieldText = 20_000

type RecordInput struct {
	ID      uuid.UUID
	Title   string
	Data    map[string]string
	Refs    map[string][]uuid.UUID
	Names   map[string]string
	Tags    []string
	Version int32
}

type GlobalModel struct{ store *postgres.Store }

func NewGlobalModel(store *postgres.Store) *GlobalModel { return &GlobalModel{store} }

func (s *GlobalModel) Atlas(ctx context.Context, u Owner) (*Atlas, error) {
	return loadAtlas(ctx, s.store.Queries, u)
}

func loadAtlas(ctx context.Context, q *db.Queries, u Owner) (*Atlas, error) {
	rows, err := q.ListGlobalRecords(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	refs, err := q.ListGlobalRefs(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	a := &Atlas{Today: u.Today(), byID: map[uuid.UUID]*Record{}}
	for _, r := range rows {
		rec := &Record{ID: r.ID, Kind: r.Kind, Title: r.Title, Version: r.Version, Refs: map[string][]uuid.UUID{}}
		if err := json.Unmarshal(r.Data, &rec.Data); err != nil {
			return nil, fmt.Errorf("read record %s: %w", r.ID, err)
		}
		a.add(rec)
	}
	for _, f := range refs {
		if from := a.byID[f.RecordID]; from != nil && a.byID[f.TargetID] != nil {
			from.Refs[f.Field] = append(from.Refs[f.Field], f.TargetID)
		}
	}
	return a, nil
}

func (in *RecordInput) prepare(sec Section, today time.Time) (EntityDraft, error) {
	in.Title = strings.TrimSpace(in.Title)
	v := fault.Invalid{}
	clean, body := map[string]string{}, []string{}
	for key := range in.Data {
		_, known := sec.Field(key)
		v.Add(!known, key, "“"+key+"” isn’t part of a "+sec.One+".")
	}
	for _, f := range sec.Fields() {
		value := strings.TrimSpace(in.Data[f.Key])
		if value == "" || f.Type == FieldRef || f.Type == FieldRefs {
			continue
		}
		value, problem := f.check(value)
		v.Add(problem != "", f.Key, f.Label+": "+problem)
		clean[f.Key] = value
		if f.Type == FieldText || f.Type == FieldLong {
			body = append(body, value)
		}
	}
	in.Data = clean
	d := EntityDraft{ID: in.ID, Kind: sec.Kind, Title: in.Title, Body: strings.Join(body, "\n"), Tags: in.Tags}
	d.Check(v, true)
	in.judge(sec, v, today)
	return d, v.Err()
}

func (f Field) check(value string) (string, string) {
	switch f.Type {
	case FieldURL:
		if !webAddress(value) {
			return value, "enter a full web address starting with https://."
		}
	case FieldLinks:
		links := strings.Fields(value)
		for _, l := range links {
			if !webAddress(l) {
				return value, "enter one full web address per line."
			}
		}
		value = strings.Join(links, "\n")
	case FieldMoney, FieldNumber:
		plain := strings.NewReplacer(",", "", " ", "").Replace(value)
		n, err := strconv.ParseFloat(plain, 64)
		if err != nil || math.IsNaN(n) || n < 0 || n > 1e9 {
			return value, "enter a plain number, without a currency sign."
		}
		return strconv.FormatFloat(n, 'f', -1, 64), ""
	case FieldDay:
		d, err := civil.Parse(value)
		if err != nil || d.Year() < 1900 || d.Year() > 2200 {
			return value, "enter a date as year-month-day."
		}
	case FieldSelect:
		if !slices.Contains(f.Options, value) {
			return value, "choose an option from the list."
		}
	case FieldScore, FieldRating:
		top := 10
		if f.Type == FieldRating {
			top = 5
		}
		if n, err := strconv.Atoi(value); err != nil || n < 1 || n > top {
			return value, fmt.Sprintf("choose a whole number from 1 to %d.", top)
		}
	}
	if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
		return value, "this contains characters that cannot be stored."
	}
	if utf8.RuneCountInString(value) > maxFieldText {
		return value, "keep this under 20,000 characters."
	}
	return value, ""
}

func webAddress(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

func (in *RecordInput) judge(sec Section, v fault.Invalid, today time.Time) {
	d := in.Data
	if _, ok := sec.Field("eligibility"); ok {
		if d["eligibility"] == "" {
			d["eligibility"] = "needs_investigation"
		}
		v.Add(d["eligibility"] != "needs_investigation" && d["eligibility_reason"] == "", "eligibility_reason", "Say why you chose that eligibility.")
	}
	if day, err := civil.Parse(d["verified"]); err == nil {
		v.Add(day.After(today), "verified", "The last verified date hasn’t happened yet.")
	}
	v.Add(d["next_action_day"] != "" && d["next_action"] == "", "next_action", "Say what the next action is.")
	switch sec.Kind {
	case KindCountry:
		d["currency"] = strings.ToUpper(d["currency"])
		code := d["currency"]
		v.Add(code != "" && (len(code) != 3 || strings.Trim(code, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != ""), "currency", "Enter a three-letter currency code, such as USD.")
		v.Add(d["usd_rate"] == "0", "usd_rate", "The exchange rate has to be more than zero.")
		if code == "" {
			delete(d, "currency")
		}
		if d["role"] == "" {
			d["role"] = "considering"
		}
	case KindPathway:
		if d["status"] == "" {
			d["status"] = "exploring"
		}
	case KindFunding:
		if d["status"] == "" {
			d["status"] = "discovered"
		}
		if d["certainty"] == "" {
			d["certainty"] = "unverified"
		}
		v.Add(d["certainty"] != "unverified" && (d["sources"] == "" || d["verified"] == ""), "certainty", "Add a source link and the date you checked it before calling this verified.")
		v.Add(d["status"] == "awarded" && d["certainty"] != "confirmed", "status", "Mark the money as confirmed, with its source, before recording an award.")
		v.Add(d["opens"] != "" && d["deadline"] != "" && d["deadline"] < d["opens"], "deadline", "The deadline is before applications open.")
	}
}

func (s *GlobalModel) Save(ctx context.Context, u Owner, sec Section, in RecordInput) (uuid.UUID, error) {
	if in.ID == (uuid.UUID{}) {
		in.ID, in.Version = uuid.NewV7(), 0
	} else if in.Version == 0 {
		return in.ID, fault.ErrConflict
	}
	return in.ID, s.store.InTx(ctx, func(q *db.Queries) error {
		a, err := loadAtlas(ctx, q, u)
		if err != nil {
			return err
		}
		return saveRecord(ctx, q, u, a, sec, in)
	})
}

func saveRecord(ctx context.Context, q *db.Queries, u Owner, a *Atlas, sec Section, in RecordInput) error {
	d, err := in.prepare(sec, a.Today)
	if err != nil {
		return err
	}
	if same := a.Find(sec.Kind, in.Title); sec.Unique && same != nil && same.ID != in.ID {
		return fault.Invalid{"title": "You already have a " + sec.One + " called " + same.Title + "."}
	}
	if sec.Kind == KindProfile && in.Version == 0 && a.Profile() != nil {
		return fault.ErrConflict
	}
	rec := &Record{ID: in.ID, Kind: sec.Kind, Title: in.Title, Data: in.Data, Refs: map[string][]uuid.UUID{}}
	for _, f := range sec.Fields() {
		if f.Target == "" {
			continue
		}
		ids := in.Refs[f.Key]
		if name := strings.TrimSpace(in.Names[f.Key]); f.ByName && name != "" {
			target := a.Find(f.Target, name)
			if target == nil {
				kind, _ := SectionByKind(f.Target)
				id := uuid.NewV7()
				if err := saveRecord(ctx, q, u, a, kind, RecordInput{ID: id, Title: name, Data: map[string]string{}}); err != nil {
					return err
				}
				target = a.Get(id)
			}
			ids = []uuid.UUID{target.ID}
		}
		if f.Type == FieldRef && len(ids) > 1 {
			return fault.Invalid{f.Key: f.Label + ": choose one."}
		}
		rec.Refs[f.Key] = ids
	}
	data, err := json.Marshal(in.Data)
	if err != nil {
		return err
	}
	if in.Version == 0 {
		if err := CreateEntity(ctx, q, u.ID, d); err != nil {
			return err
		}
		if err := q.InsertGlobalRecord(ctx, db.InsertGlobalRecordParams{ID: in.ID, Kind: sec.Kind, Data: data}); err != nil {
			return err
		}
	} else {
		if _, err := UpdateEntity(ctx, q, u.ID, d, in.Version); err != nil {
			return err
		}
		if err := q.UpdateGlobalRecord(ctx, db.UpdateGlobalRecordParams{ID: in.ID, Data: data}); err != nil {
			return err
		}
		if err := q.ClearGlobalRefs(ctx, in.ID); err != nil {
			return err
		}
	}
	for _, f := range sec.Fields() {
		slices.SortFunc(rec.Refs[f.Key], func(x, y uuid.UUID) int { return strings.Compare(x.String(), y.String()) })
		for _, id := range slices.Compact(rec.Refs[f.Key]) {
			n, err := q.AddGlobalRef(ctx, db.AddGlobalRefParams{RecordID: in.ID, Field: f.Key, TargetID: id, UserID: u.ID, Kind: f.Target})
			if err != nil {
				return err
			}
			if n == 0 {
				return fault.Invalid{f.Key: f.Label + ": one of those is no longer there. Choose again."}
			}
		}
	}
	a.add(rec)
	return nil
}

func (s *GlobalModel) MoveFunding(ctx context.Context, u Owner, id uuid.UUID, status string) error {
	sec, _ := SectionByKind(KindFunding)
	return s.store.InTx(ctx, func(q *db.Queries) error {
		a, err := loadAtlas(ctx, q, u)
		if err != nil {
			return err
		}
		r := a.Get(id)
		if r == nil || r.Kind != KindFunding {
			return fault.ErrNotFound
		}
		tags, err := q.ListEntityTags(ctx, id)
		if err != nil {
			return err
		}
		r.Data["status"] = status
		return saveRecord(ctx, q, u, a, sec, RecordInput{ID: id, Title: r.Title, Data: r.Data, Refs: r.Refs, Tags: tags, Version: r.Version})
	})
}

type importItem struct {
	Section string              `json:"section"`
	Title   string              `json:"title"`
	Data    map[string]string   `json:"data"`
	Refs    map[string][]string `json:"refs"`
	Tags    []string            `json:"tags"`
}

func (s *GlobalModel) Import(ctx context.Context, u Owner, file []byte) (added, skipped int, err error) {
	var items []importItem
	if err := json.Unmarshal(file, &items); err != nil {
		return 0, 0, fault.Invalid{"file": "That isn’t an ARETÉ import file."}
	}
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		a, err := loadAtlas(ctx, q, u)
		if err != nil {
			return err
		}
		for _, item := range items {
			sec, ok := SectionBySlug(item.Section)
			if !ok {
				return fault.Invalid{"file": "“" + item.Title + "” belongs to an unknown section, so nothing was added."}
			}
			in := RecordInput{ID: uuid.NewV7(), Title: item.Title, Data: item.Data, Refs: map[string][]uuid.UUID{}, Tags: item.Tags}
			for key, names := range item.Refs {
				f, ok := sec.Field(key)
				if !ok || f.Target == "" {
					return fault.Invalid{"file": "“" + item.Title + "” has an unknown link called “" + key + "”, so nothing was added."}
				}
				for _, name := range names {
					target := a.Find(f.Target, name)
					if target == nil {
						return fault.Invalid{"file": "“" + item.Title + "” refers to “" + name + "”, which isn’t there, so nothing was added."}
					}
					in.Refs[key] = append(in.Refs[key], target.ID)
				}
			}
			if a.has(sec, in) {
				skipped++
				continue
			}
			if err := saveRecord(ctx, q, u, a, sec, in); err != nil {
				if invalid, ok := err.(fault.Invalid); ok {
					return fault.Invalid{"file": "“" + item.Title + "” couldn’t be added, so nothing was. " + invalid.Error()}
				}
				return err
			}
			added++
		}
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	return added, skipped, nil
}
