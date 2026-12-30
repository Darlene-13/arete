package web

import (
	"strings"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/entity"
	"github.com/Darlene-13/arete/internal/learning"
	"github.com/Darlene-13/arete/internal/library"
	"github.com/Darlene-13/arete/internal/web/views"
)

func (a *App) bookList(c *gin.Context) error {
	ctx, u := c.Request.Context(), user(c)
	books, err := a.library.List(ctx, u.ID, query(c, "status"), query(c, "category"))
	if err != nil {
		return err
	}
	categories, err := a.library.CategoriesInUse(ctx, u.ID)
	if err != nil {
		return err
	}
	return a.show(c, "Library", "library", views.BookList(books, categories, c.Query("status"), c.Query("category")))
}

func (a *App) bookNew(c *gin.Context) error {
	return a.show(c, "Add a book", "library", views.BookEditor(views.BookForm{Action: "/library", Cancel: "/library", In: library.Input{Status: "want_to_read"}}))
}

func bookInput(f *form) library.Input {
	return library.Input{Title: f.text("title"), Author: f.text("author"), Category: f.text("category"), Status: f.text("status"), Pages: f.number("pages"),
		Rating: f.small("rating"), Started: f.day("started"), Completed: f.day("completed"), Tags: entity.ParseTags(f.text("tags")), Version: f.version()}
}

func (a *App) bookCreate(c *gin.Context) error {
	f := newForm(c)
	in := bookInput(f)
	id := uuid.UUID{}
	err := f.bad.Err()
	if err == nil {
		id, err = a.library.Create(c.Request.Context(), user(c), in)
	}
	if status, alert, invalid := a.retry(c, err, id, &in.Version); status != 0 {
		return a.showStatus(c, status, "Add a book", "library", views.BookEditor(views.BookForm{Action: "/library", Cancel: "/library", In: in,
			Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert}))
	}
	if err != nil {
		return err
	}
	return a.goTo(c, "/library/"+id.String(), "")
}

func (a *App) bookRead(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), user(c)
	d := views.BookReadData{Today: u.Today()}
	if d.Book, err = a.library.Get(ctx, u.ID, id); err != nil {
		return err
	}
	err = all(
		func() (err error) { d.Tags, d.Linked, err = a.shared(c, id); return err },
		func() (err error) { d.Sessions, err = a.library.Sessions(ctx, u.ID, id); return err },
		func() (err error) { d.Notes, err = a.notes.About(ctx, u.ID, id); return err },
	)
	if err != nil {
		return err
	}
	return a.show(c, d.Book.Title, "library", views.BookRead(d))
}

func (a *App) bookEdit(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	b, err := a.library.Get(c.Request.Context(), user(c).ID, id)
	if err != nil {
		return err
	}
	tags, err := a.entities.Tags(c.Request.Context(), id)
	if err != nil {
		return err
	}
	path := "/library/" + id.String()
	return a.show(c, "Edit book", "library", views.BookEditor(views.BookForm{Action: path, Cancel: path, Tags: strings.Join(tags, ", "),
		In: library.Input{Title: b.Title, Author: b.Author, Category: b.Category, Status: b.Status, Pages: b.PageCount, Started: b.StartedDay,
			Completed: b.CompletedDay, Rating: b.Rating, Version: b.Version}}))
}

func (a *App) bookUpdate(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := bookInput(f)
	in.ID = id
	if err = f.bad.Err(); err == nil {
		err = a.library.Update(c.Request.Context(), user(c), in)
	}
	path := "/library/" + id.String()
	if status, alert, invalid := a.retry(c, err, id, &in.Version); status != 0 {
		return a.showStatus(c, status, "Edit book", "library", views.BookEditor(views.BookForm{Action: path, Cancel: path, In: in,
			Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert}))
	}
	if err != nil {
		return err
	}
	return a.goTo(c, path, "")
}

func (a *App) bookSession(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	day, page, minutes := f.mustDay("day"), f.number("page"), f.number("minutes")
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := a.library.LogSession(c.Request.Context(), user(c), id, day, page, minutes); err != nil {
		return err
	}
	return a.goTo(c, "/library/"+id.String(), "")
}

func (a *App) bookSessionDelete(c *gin.Context) error {
	return a.onOwner(c, "/library/", func(id uuid.UUID) (uuid.UUID, error) {
		return a.library.DeleteSession(c.Request.Context(), user(c).ID, id)
	})
}

func (a *App) pathList(c *gin.Context) error {
	paths, err := a.learning.Paths(c.Request.Context(), user(c).ID, nil)
	if err != nil {
		return err
	}
	return a.show(c, "Learning Lab", "learning", views.PathList(paths))
}

func (a *App) pathNew(c *gin.Context) error {
	return a.show(c, "New learning path", "learning", views.PathEditor(views.PathForm{Action: "/learning", Cancel: "/learning"}))
}

func pathInput(f *form) learning.PathInput {
	return learning.PathInput{Title: f.text("title"), Objectives: f.text("objectives"), Status: f.text("status"), Tags: entity.ParseTags(f.text("tags")), Version: f.version()}
}

func (a *App) pathCreate(c *gin.Context) error {
	f := newForm(c)
	in := pathInput(f)
	var id uuid.UUID
	err := f.bad.Err()
	if err == nil {
		id, err = a.learning.CreatePath(c.Request.Context(), user(c).ID, in)
	}
	if status, alert, invalid := a.retry(c, err, id, &in.Version); status != 0 {
		return a.showStatus(c, status, "New learning path", "learning", views.PathEditor(views.PathForm{Action: "/learning", Cancel: "/learning", In: in,
			Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert}))
	}
	if err != nil {
		return err
	}
	return a.goTo(c, "/learning/"+id.String(), "")
}

func (a *App) pathRead(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), user(c)
	d := views.PathReadData{Today: u.Today()}
	if d.Path, err = a.learning.Path(ctx, u.ID, id); err != nil {
		return err
	}
	err = all(
		func() (err error) { d.Tags, d.Linked, err = a.shared(c, id); return err },
		func() (err error) { d.Topics, err = a.learning.Topics(ctx, u.ID, id); return err },
		func() (err error) { d.Resources, err = a.learning.Resources(ctx, u.ID, id); return err },
	)
	if err != nil {
		return err
	}
	return a.show(c, d.Path.Title, "learning", views.PathRead(d))
}

func (a *App) pathEdit(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	p, err := a.learning.Path(c.Request.Context(), user(c).ID, id)
	if err != nil {
		return err
	}
	tags, err := a.entities.Tags(c.Request.Context(), id)
	if err != nil {
		return err
	}
	path := "/learning/" + id.String()
	return a.show(c, "Edit learning path", "learning", views.PathEditor(views.PathForm{Action: path, Cancel: path, Tags: strings.Join(tags, ", "),
		In: learning.PathInput{Title: p.Title, Objectives: p.Objectives, Status: p.Status, Version: p.Version}}))
}

func (a *App) pathUpdate(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	in := pathInput(f)
	in.ID = id
	if err = f.bad.Err(); err == nil {
		err = a.learning.UpdatePath(c.Request.Context(), user(c).ID, in)
	}
	path := "/learning/" + id.String()
	if status, alert, invalid := a.retry(c, err, id, &in.Version); status != 0 {
		return a.showStatus(c, status, "Edit learning path", "learning", views.PathEditor(views.PathForm{Action: path, Cancel: path, In: in,
			Tags: strings.Join(in.Tags, ", "), Errors: invalid, Alert: alert}))
	}
	if err != nil {
		return err
	}
	return a.goTo(c, path, "")
}

func (a *App) topicAdd(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := a.learning.AddTopic(c.Request.Context(), user(c).ID, id, c.PostForm("title")); err != nil {
		return err
	}
	return a.goTo(c, "/learning/"+id.String(), "")
}

func (a *App) resourceAdd(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := a.learning.AddResource(c.Request.Context(), user(c).ID, id, c.PostForm("title"), c.PostForm("url")); err != nil {
		return err
	}
	return a.goTo(c, "/learning/"+id.String(), "")
}

func (a *App) resourceToggle(c *gin.Context) error {
	return a.onOwner(c, "/learning/", func(id uuid.UUID) (uuid.UUID, error) {
		return a.learning.ToggleResource(c.Request.Context(), user(c).ID, id)
	})
}

func (a *App) resourceDelete(c *gin.Context) error {
	return a.onOwner(c, "/learning/", func(id uuid.UUID) (uuid.UUID, error) {
		return a.learning.DeleteResource(c.Request.Context(), user(c).ID, id)
	})
}

func (a *App) topicRead(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, u := c.Request.Context(), user(c)
	d := views.TopicData{Today: u.Today()}
	if d.Topic, err = a.learning.Topic(ctx, u.ID, id); err != nil {
		return err
	}
	err = all(
		func() (err error) { d.Levels, err = a.learning.LevelHistory(ctx, u.ID, id); return err },
		func() (err error) { d.Sessions, err = a.learning.StudySessions(ctx, u.ID, id); return err },
		func() (err error) { d.Notes, err = a.notes.About(ctx, u.ID, id); return err },
		func() (err error) { d.Linked, err = a.entities.Linked(ctx, u.ID, id); return err },
	)
	if err != nil {
		return err
	}
	return a.show(c, d.Topic.Title, "learning", views.TopicRead(d))
}

func (a *App) onTopic(c *gin.Context, read func(id uuid.UUID, f *form) (change func() error)) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	f := newForm(c)
	change := read(id, f)
	if err := f.bad.Err(); err != nil {
		return err
	}
	if err := change(); err != nil {
		return err
	}
	return a.goTo(c, "/topics/"+id.String(), "")
}

func (a *App) topicRename(c *gin.Context) error {
	return a.onTopic(c, func(id uuid.UUID, f *form) func() error {
		title, version := f.text("title"), f.version()
		return func() error { return a.learning.RenameTopic(c.Request.Context(), user(c).ID, id, title, version) }
	})
}

func (a *App) topicLevel(c *gin.Context) error {
	return a.onTopic(c, func(id uuid.UUID, f *form) func() error {
		level, day := f.integer("level"), f.mustDay("day")
		return func() error {
			return a.learning.RecordLevel(c.Request.Context(), user(c), id, level, f.text("evidence"), f.text("link"), day)
		}
	})
}

func (a *App) topicStudy(c *gin.Context) error {
	return a.onTopic(c, func(id uuid.UUID, f *form) func() error {
		day, minutes := f.mustDay("day"), f.integer("minutes")
		return func() error {
			return a.learning.LogStudy(c.Request.Context(), user(c), id, day, minutes, f.text("activity"), f.text("notes"))
		}
	})
}

func (a *App) topicReview(c *gin.Context) error {
	return a.onTopic(c, func(id uuid.UUID, f *form) func() error {
		day := f.day("day")
		return func() error { return a.learning.SetReview(c.Request.Context(), user(c).ID, id, day) }
	})
}

func (a *App) topicLevelDelete(c *gin.Context) error {
	return a.onOwner(c, "/topics/", func(id uuid.UUID) (uuid.UUID, error) {
		return a.learning.DeleteLevel(c.Request.Context(), user(c).ID, id)
	})
}

func (a *App) studyDelete(c *gin.Context) error {
	return a.onOwner(c, "/topics/", func(id uuid.UUID) (uuid.UUID, error) {
		return a.learning.DeleteStudy(c.Request.Context(), user(c).ID, id)
	})
}
