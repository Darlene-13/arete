package handlers

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/templates"
)

const maxCompared = 6

func (h *Handlers) atlas(c *gin.Context) (*models.Atlas, error) {
	return h.global.Atlas(c.Request.Context(), middleware.Owner(c))
}

func section(c *gin.Context) (models.Section, error) {
	s, ok := models.SectionBySlug(c.Param("section"))
	if !ok {
		return s, fault.ErrNotFound
	}
	return s, nil
}

func (h *Handlers) record(c *gin.Context) (s models.Section, a *models.Atlas, r *models.Record, err error) {
	if s, err = section(c); err != nil {
		return s, nil, nil, err
	}
	id, err := param(c, "id")
	if err != nil {
		return s, nil, nil, err
	}
	if a, err = h.atlas(c); err != nil {
		return s, nil, nil, err
	}
	if r = a.Get(id); r == nil || r.Kind != s.Kind {
		return s, a, nil, fault.ErrNotFound
	}
	return s, a, r, nil
}

func recordInput(f *form, s models.Section) models.RecordInput {
	in := models.RecordInput{Title: f.text("title"), Data: map[string]string{}, Refs: map[string][]uuid.UUID{}, Names: map[string]string{},
		Tags: models.ParseTags(f.text("tags")), Version: f.version()}
	for _, x := range s.Fields() {
		switch {
		case x.ByName:
			in.Names[x.Key] = f.text(x.Key)
		case x.Target != "":
			for _, value := range f.c.PostFormArray(x.Key) {
				id, err := uuid.Parse(value)
				if err != nil {
					f.bad[x.Key] = "Choose an item from the list."
					continue
				}
				in.Refs[x.Key] = append(in.Refs[x.Key], id)
			}
		default:
			in.Data[x.Key] = f.text(x.Key)
		}
	}
	return in
}

func (h *Handlers) GlobalHandler(c *gin.Context) error {
	a, err := h.atlas(c)
	if err != nil {
		return err
	}
	return h.show(c, "Global Opportunities", "global", templates.Global(a))
}

func (h *Handlers) RecordListHandler(c *gin.Context) error {
	s, err := section(c)
	if err != nil {
		return err
	}
	a, err := h.atlas(c)
	if err != nil {
		return err
	}
	f := models.Filter{Values: map[string]string{}, Sort: s.Sorts[0]}
	if v := c.Query("sort"); v != "" {
		f.Sort = v
	}
	if s.ByCountry {
		f.Country, _ = uuid.Parse(c.Query("country"))
	}
	if s.Kind == models.KindProgramme {
		f.Funding = c.Query("funding")
	}
	for _, key := range s.Filters {
		if v := c.Query(key); v != "" {
			f.Values[key] = v
		}
	}
	return h.show(c, s.Name, "global", templates.RecordList(s, a, f))
}

func (h *Handlers) showEditor(c *gin.Context, status int, f templates.RecordForm) error {
	title := "Edit " + f.Section.One
	if f.In.Version == 0 {
		title = "Add a " + f.Section.One
	}
	if f.Section.Kind == models.KindProfile {
		title = f.Section.Name
	}
	f.Heading = title
	return h.showStatus(c, status, title, "global", templates.RecordEditor(f))
}

func (h *Handlers) RecordNewHandler(c *gin.Context) error {
	s, err := section(c)
	if err != nil {
		return err
	}
	a, err := h.atlas(c)
	if err != nil {
		return err
	}
	in := models.RecordInput{Data: map[string]string{}, Refs: map[string][]uuid.UUID{}}
	for _, f := range s.Fields() {
		if id, err := uuid.Parse(c.Query(f.Key)); f.Target != "" && err == nil {
			in.Refs[f.Key] = []uuid.UUID{id}
		}
	}
	path := "/global/" + s.Slug
	return h.showEditor(c, http.StatusOK, templates.RecordForm{Section: s, Atlas: a, Action: path, Cancel: path, In: in})
}

func (h *Handlers) saveRecord(c *gin.Context, s models.Section, id uuid.UUID, action, cancel string, next func(uuid.UUID) string) error {
	f := newForm(c)
	in := recordInput(f, s)
	in.ID = id
	err := f.bad.Err()
	if err == nil {
		id, err = h.global.Save(c.Request.Context(), middleware.Owner(c), s, in)
	}
	if status, alert, invalid := h.retry(c, err, id, &in.Version); status != 0 {
		a, err := h.atlas(c)
		if err != nil {
			return err
		}
		return h.showEditor(c, status, templates.RecordForm{Section: s, Atlas: a, Action: action, Cancel: cancel, In: in, Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert})
	}
	if err != nil {
		return err
	}
	return h.goTo(c, next(id), "")
}

func (h *Handlers) RecordCreateHandler(c *gin.Context) error {
	s, err := section(c)
	if err != nil {
		return err
	}
	path := "/global/" + s.Slug
	return h.saveRecord(c, s, uuid.UUID{}, path, path, func(id uuid.UUID) string { return path + "/" + id.String() })
}

func (h *Handlers) RecordUpdateHandler(c *gin.Context) error {
	s, err := section(c)
	if err != nil {
		return err
	}
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	path := "/global/" + s.Slug + "/" + id.String()
	return h.saveRecord(c, s, id, path, path, func(uuid.UUID) string { return path })
}

func (h *Handlers) RecordReadHandler(c *gin.Context) error {
	s, a, r, err := h.record(c)
	if err != nil {
		return err
	}
	if s.Kind == models.KindProfile {
		return h.goTo(c, "/global/profile", "")
	}
	tags, linked, err := h.shared(c, r.ID)
	if err != nil {
		return err
	}
	return h.show(c, r.Title, "global", templates.RecordRead(templates.RecordData{Section: s, Atlas: a, Record: r, Tags: tags, Linked: linked}))
}

func (h *Handlers) editor(c *gin.Context, s models.Section, a *models.Atlas, r *models.Record, action, cancel string) error {
	tags, err := h.entities.Tags(c.Request.Context(), r.ID)
	if err != nil {
		return err
	}
	return h.showEditor(c, http.StatusOK, templates.RecordForm{Section: s, Atlas: a, Action: action, Cancel: cancel, Tags: strings.Join(tags, ", "),
		In: models.RecordInput{ID: r.ID, Title: r.Title, Data: r.Data, Refs: r.Refs, Version: r.Version}})
}

func (h *Handlers) RecordEditHandler(c *gin.Context) error {
	s, a, r, err := h.record(c)
	if err != nil {
		return err
	}
	path := "/global/" + s.Slug + "/" + r.ID.String()
	return h.editor(c, s, a, r, path, path)
}

func (h *Handlers) GlobalProfileHandler(c *gin.Context) error {
	a, err := h.atlas(c)
	if err != nil {
		return err
	}
	if p := a.Profile(); p != nil {
		return h.editor(c, models.Profile, a, p, "/global/profile", "/global")
	}
	return h.showEditor(c, http.StatusOK, templates.RecordForm{Section: models.Profile, Atlas: a, Action: "/global/profile", Cancel: "/global",
		In: models.RecordInput{Title: models.Profile.Name, Data: map[string]string{}}})
}

func (h *Handlers) GlobalProfileSaveHandler(c *gin.Context) error {
	a, err := h.atlas(c)
	if err != nil {
		return err
	}
	var id uuid.UUID
	if p := a.Profile(); p != nil {
		id = p.ID
	}
	return h.saveRecord(c, models.Profile, id, "/global/profile", "/global", func(uuid.UUID) string { return "/global" })
}

func (h *Handlers) RecordCompareHandler(c *gin.Context) error {
	s, err := section(c)
	if err != nil {
		return err
	}
	if !s.Compare {
		return fault.ErrNotFound
	}
	a, err := h.atlas(c)
	if err != nil {
		return err
	}
	var chosen []*models.Record
	seen := map[uuid.UUID]bool{}
	for _, value := range c.QueryArray("id") {
		id, err := uuid.Parse(value)
		if r := a.Get(id); err == nil && r != nil && r.Kind == s.Kind && !seen[id] {
			seen[id] = true
			chosen = append(chosen, r)
		}
	}
	if len(chosen) < 2 || len(chosen) > maxCompared {
		h.flash(c, "", "Choose between two and "+strconv.Itoa(maxCompared)+" to compare.")
		c.Redirect(http.StatusSeeOther, "/global/"+s.Slug)
		return nil
	}
	return h.show(c, "Compare "+strings.ToLower(s.Name), "global", templates.RecordCompare(s, a, chosen))
}

func (h *Handlers) FundingMoveHandler(c *gin.Context) error {
	s, err := section(c)
	if err != nil {
		return err
	}
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if s.Kind != models.KindFunding {
		return fault.ErrNotFound
	}
	if err := h.global.MoveFunding(c.Request.Context(), middleware.Owner(c), id, c.PostForm("status")); err != nil {
		return err
	}
	return h.goTo(c, "/global/"+s.Slug+"/"+id.String(), "Stage updated.")
}

func (h *Handlers) GlobalImportFormHandler(c *gin.Context) error {
	return h.show(c, "Import", "global", templates.GlobalImport())
}

func (h *Handlers) GlobalImportHandler(c *gin.Context) error {
	header, err := c.FormFile("file")
	if err != nil {
		return fault.Invalid{"file": "Choose a file to import."}
	}
	file, err := header.Open()
	if err != nil {
		return err
	}
	defer file.Close()
	b, err := io.ReadAll(file)
	if err != nil {
		return err
	}
	added, skipped, err := h.global.Import(c.Request.Context(), middleware.Owner(c), b)
	if err != nil {
		return err
	}
	return h.goTo(c, "/global", templates.ImportResult(added, skipped))
}
