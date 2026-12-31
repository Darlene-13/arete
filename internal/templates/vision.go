package templates

import (
	"strconv"
	"time"

	"github.com/Darlene-13/arete/internal/models"
)

type VisionPage struct {
	Pictures []models.VisionPicture
	Board    models.VisionBoard
	Due      bool
	Month    time.Time
}

type VisionMonthPage struct {
	Month, Current time.Time
	Checks         []models.VisionCheck
	Alert          string
}

func VisionMonthHref(month time.Time) string { return "/vision/month?month=" + month.Format("2006-01") }

func pictureAlt(p models.VisionPicture, n int) string {
	if p.Caption != "" {
		return p.Caption
	}
	return "Vision board picture " + num(n+1)
}

func pictureHref(p models.VisionPicture) string { return "/vision/" + p.ID.String() }

func boolText(b bool) string { return strconv.FormatBool(b) }

func visionSize(n int) string {
	switch {
	case n == 1:
		return "vision-one"
	case n < 5:
		return "vision-few"
	}
	return ""
}

func boardClass(n int) string {
	switch {
	case n == 1:
		return "board board-one"
	case n < 5:
		return "board board-few"
	}
	return "board"
}
