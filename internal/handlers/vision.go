package handlers

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/middleware"
	"github.com/Darlene-13/arete/internal/models"
	"github.com/Darlene-13/arete/internal/templates"
)

func (h *Handlers) visionPage(c *gin.Context) (d templates.VisionPage, err error) {
	ctx, u := c.Request.Context(), middleware.Owner(c)
	d.Month = models.MonthOf(u.Today())
	err = all(
		func() (err error) { d.Pictures, err = h.vision.Pictures(ctx, u.ID); return err },
		func() (err error) { d.Board, err = h.vision.Board(ctx, u.ID); return err },
		func() (err error) { d.Due, err = h.vision.FollowUpDue(ctx, u); return err },
	)
	return d, err
}

func (h *Handlers) VisionHandler(c *gin.Context) error {
	d, err := h.visionPage(c)
	if err != nil {
		return err
	}
	return h.show(c, "Vision board", "vision", templates.Vision(d))
}

func (h *Handlers) VisionPicturesHandler(c *gin.Context) error {
	d, err := h.visionPage(c)
	if err != nil {
		return err
	}
	h.page(c, http.StatusOK, templates.VisionPictures(d))
	return nil
}

func (h *Handlers) VisionPinHandler(c *gin.Context) error {
	links := strings.Fields(c.PostForm("link"))
	if len(links) == 0 {
		return fault.Invalid{"link": "Paste a link to a pin."}
	}
	if len(links) > 5 {
		return fault.Invalid{"link": "Paste up to five links at a time."}
	}
	for _, link := range links {
		if err := h.vision.AddPin(c.Request.Context(), middleware.Owner(c).ID, link); err != nil {
			return err
		}
	}
	return h.done(c, "/vision")
}

func (h *Handlers) VisionReadyHandler(c *gin.Context) error {
	ready, notice := c.PostForm("ready") == "1", "Your board now greets you when you open ARETÉ."
	if !ready {
		notice = "Your board is off the opening page."
	}
	if err := h.vision.SetReady(c.Request.Context(), middleware.Owner(c).ID, ready); err != nil {
		return err
	}
	return h.goTo(c, "/vision", notice)
}

func (h *Handlers) VisionLetteringHandler(c *gin.Context) error {
	if err := h.vision.SetItalic(c.Request.Context(), middleware.Owner(c).ID, c.PostForm("italic") == "1"); err != nil {
		return err
	}
	return h.goTo(c, "/vision", "Lettering changed.")
}

func visionMonth(c *gin.Context, value string) time.Time {
	current := models.MonthOf(middleware.Owner(c).Today())
	month, err := time.Parse("2006-01", value)
	if err != nil || month.Year() < 2000 || month.After(current) {
		return current
	}
	return models.MonthOf(month)
}

func (h *Handlers) VisionMonthHandler(c *gin.Context) (err error) {
	u := middleware.Owner(c)
	d := templates.VisionMonthPage{Month: visionMonth(c, c.Query("month")), Current: models.MonthOf(u.Today())}
	if d.Checks, err = h.vision.Month(c.Request.Context(), u, d.Month); err != nil {
		return err
	}
	return h.show(c, "Monthly follow-up", "vision", templates.VisionMonth(d))
}

func (h *Handlers) VisionMonthSaveHandler(c *gin.Context) error {
	f, month := newForm(c), visionMonth(c, c.PostForm("month"))
	answer := func(id uuid.UUID) models.VisionAnswer {
		return models.VisionAnswer{Status: f.text("status-" + id.String()), Did: f.text("did-" + id.String()), Next: f.text("next-" + id.String())}
	}
	err := h.vision.SaveMonth(c.Request.Context(), middleware.Owner(c), month, answer)
	var invalid fault.Invalid
	if errors.As(err, &invalid) {
		d := templates.VisionMonthPage{Month: month, Current: models.MonthOf(middleware.Owner(c).Today()), Alert: invalid.Error()}
		if d.Checks, err = h.vision.Month(c.Request.Context(), middleware.Owner(c), month); err != nil {
			return err
		}
		for i := range d.Checks {
			a := answer(d.Checks[i].Picture.ID)
			d.Checks[i].Now.Status, d.Checks[i].Now.Did, d.Checks[i].Now.Next = a.Status, a.Did, a.Next
		}
		return h.showStatus(c, http.StatusUnprocessableEntity, "Monthly follow-up", "vision", templates.VisionMonth(d))
	}
	if err != nil {
		return err
	}
	return h.goTo(c, templates.VisionMonthHref(month), "Your "+month.Format("January")+" follow-up is saved.")
}

func (h *Handlers) VisionImageHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	image, err := h.vision.Image(c.Request.Context(), middleware.Owner(c).ID, id)
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "private, max-age=31536000, immutable")
	c.Data(http.StatusOK, "image/jpeg", image)
	return nil
}

func readUpload(file *multipart.FileHeader) ([]byte, error) {
	f, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

func (h *Handlers) VisionAddHandler(c *gin.Context) error {
	sent, err := c.MultipartForm()
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return fault.Invalid{"picture": "That’s too much to send at once. Add smaller pictures, one at a time."}
	}
	if err != nil || len(sent.File["picture"]) == 0 {
		return fault.Invalid{"picture": "Choose a picture to add."}
	}
	for _, file := range sent.File["picture"] {
		image, err := readUpload(file)
		if err != nil {
			return err
		}
		if err := h.vision.Add(c.Request.Context(), middleware.Owner(c).ID, c.PostForm("caption"), image); err != nil {
			return err
		}
	}
	return h.done(c, "/vision")
}

func (h *Handlers) onPicture(c *gin.Context, notice string, change func(owner, id uuid.UUID) error) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := change(middleware.Owner(c).ID, id); err != nil {
		return err
	}
	return h.goTo(c, "/vision#picture-"+id.String(), notice)
}

func (h *Handlers) VisionWriteHandler(c *gin.Context) error {
	return h.onPicture(c, "Saved.", func(owner, id uuid.UUID) error {
		return h.vision.Write(c.Request.Context(), owner, id, c.PostForm("caption"), newForm(c).text("note"))
	})
}

func (h *Handlers) VisionMoveHandler(c *gin.Context) error {
	return h.onPicture(c, "", func(owner, id uuid.UUID) error {
		return h.vision.Move(c.Request.Context(), owner, id, c.PostForm("to"))
	})
}

func (h *Handlers) VisionDeleteHandler(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	if err := h.vision.Delete(c.Request.Context(), middleware.Owner(c).ID, id); err != nil {
		return err
	}
	return h.goTo(c, "/vision", "Picture deleted.")
}
