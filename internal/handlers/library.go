package handlers

import (
	"strings"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) BookListHandler(c *gin.Context) error {
	ctx, u := c.Request.Context(), middleware.Owner(c)
	books, err := h.library.List(ctx, u.ID, query(c, "status"), query(c, "category"))
	if err != nil {
		return err
	}
	categories, err := h.library.CategoriesInUse(ctx, u.ID)
	if err != nil {
		return err
	}
	return h.show(c, "Library", "library", templates.BookList(books, categories, c.Query("status"), c.Query("category")))
}

func (h *Handlers) BookNewHandler(c *gin.Context) error {
	return h.show(c, "Add a book", "library", templates.BookEditor(templates.BookForm{Action: "/library", Cancel: "/library", In: models.BookInput{Status: "want_to_read"}}))
}

func bookInput(f *form) models.BookInput {
	return models.BookInput{Title: f.text("title"), Author: f.text("author"), Category: f.text("category"), Status: f.text("status"), Why: f.text("why"), Aims: f.text("aims"), Pages: f.number("pages"),
		Rating: f.small("rating"), Started: f.day("started"), Completed: f.day("completed"), Tags: models.ParseTags(f.text("tags")), Version: f.version()}
}

func (h *Handlers) BookCreateHandler(c *gin.Context) error {
	f := newForm(c)
	in := bookInput(f)
	id := uuid.UUID{}
	err := f.bad.Err()
	if err == nil {
		id, err = h.library.Create(c.Request.Context(), middleware.Owner(c), in)
	}
	if status, alert, invalid := h.retry(c, err, id, &in.Version); status != 0 {
		return h.showStatus(c, status, "Add a book", "library", templates.BookEditor(templates.BookForm{Action: "/library", Cancel: "/library", In: in,
			Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert}))
	}
	if err != nil {
		return err
	}
	return h.goTo(c, "/library/"+id.String(), "")
}

func (h *Handlers) BookReadHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), middleware.Owner(c)
	d := templates.BookReadData{Today: u.Today()}
	if d.Book, err = h.library.Get(ctx, u.ID, id); err != nil {
		return err
	}
	err = all(
		func() (err error) { d.Tags, d.Linked, err = h.shared(c, id); return err },
		func() (err error) { d.Sessions, err = h.library.Sessions(ctx, u.ID, id); return err },
		func() (err error) { d.Notes, err = h.notes.About(ctx, u.ID, id); return err },
	)
	if err != nil {
		return err
	}
	return h.show(c, d.Book.Title, "library", templates.BookRead(d))
}

func (h *Handlers) BookEditHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	b, err := h.library.Get(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	tags, err := h.entities.Tags(c.Request.Context(), id)
	if err != nil {
		return err
	}
	path := "/library/" + id.String()
	return h.show(c, "Edit book", "library", templates.BookEditor(templates.BookForm{Action: path, Cancel: path, Tags: strings.Join(tags, ", "),
		In: models.BookInput{Title: b.Title, Author: b.Author, Category: b.Category, Status: b.Status, Pages: b.PageCount, Started: b.StartedDay,
			Completed: b.CompletedDay, Rating: b.Rating, Why: b.Why, Aims: b.Aims, Version: b.Version}}))
}

func (h *Handlers) BookUpdateHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := bookInput(f)
	in.ID = id
	if err = f.bad.Err(); err == nil {
		err = h.library.Update(c.Request.Context(), middleware.Owner(c), in)
	}
	path := "/library/" + id.String()
	if status, alert, invalid := h.retry(c, err, id, &in.Version); status != 0 {
		return h.showStatus(c, status, "Edit book", "library", templates.BookEditor(templates.BookForm{Action: path, Cancel: path, In: in,
			Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert}))
	}
	if err != nil {
		return err
	}
	return h.goTo(c, path, "")
}

func (h *Handlers) BookSessionHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	day, page, minutes := f.mustDay("day"), f.number("page"), f.number("minutes")
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := h.library.LogSession(c.Request.Context(), middleware.Owner(c), id, day, page, minutes); err != nil {
		return err
	}
	return h.goTo(c, "/library/"+id.String(), "")
}

func (h *Handlers) BookSessionDeleteHandler(c *gin.Context) error {
	return h.onOwner(c, "/library/", func(id uuid.UUID) (uuid.UUID, error) {
		return h.library.DeleteSession(c.Request.Context(), middleware.Owner(c).ID, id)
	})
}
