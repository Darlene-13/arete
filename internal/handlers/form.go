package handlers

import (
	"math"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/fault"
)

func param(c *gin.Context, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		return id, fault.ErrNotFound
	}
	return id, nil
}

type form struct {
	c   *gin.Context
	bad fault.Invalid
}

func newForm(c *gin.Context) *form { return &form{c, fault.Invalid{}} }

func (f *form) text(name string) string { return strings.ReplaceAll(f.c.PostForm(name), "\r\n", "\n") }

func (f *form) day(name string) *time.Time {
	s := f.c.PostForm(name)
	if s == "" {
		return nil
	}
	d, err := civil.Parse(s)
	if err != nil || d.Year() < 1000 || d.Year() > 9999 {
		f.bad[name] = "Enter a date as year-month-day."
		return nil
	}
	return &d
}

func (f *form) clock(name string) *int16 {
	s := f.c.PostForm(name)
	if s == "" {
		return nil
	}
	t, err := time.Parse("15:04", s)
	if err != nil {
		f.bad[name] = "Enter a time as hours:minutes."
		return nil
	}
	v := int16(t.Hour()*60 + t.Minute())
	return &v
}

func (f *form) scaled(name string, scale float64) *int32 {
	s := strings.ReplaceAll(strings.TrimSpace(f.c.PostForm(name)), ",", ".")
	if s == "" {
		return nil
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || n != n || n < 0 || n*scale > 1e9 {
		f.bad[name] = "Enter a number such as 42.5."
		return nil
	}
	v := int32(math.Round(n * scale))
	return &v
}

func (f *form) mustDay(name string) time.Time {
	if d := f.day(name); d != nil {
		return *d
	}
	return time.Time{}
}

func (f *form) number(name string) *int32 {
	s := strings.TrimSpace(f.c.PostForm(name))
	if s == "" {
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		f.bad[name] = "Enter a whole number."
		return nil
	}
	v := int32(n)
	return &v
}

func (f *form) small(name string) *int16 {
	n := f.number(name)
	if n == nil || *n == 0 {
		return nil
	}
	if *n < -100 || *n > 100 {
		f.bad[name] = "That number is out of range."
		return nil
	}
	v := int16(*n)
	return &v
}

func (f *form) integer(name string) int {
	if n := f.number(name); n != nil {
		return int(*n)
	}
	return 0
}

func (f *form) version() int32 { return int32(f.integer("version")) }

func (f *form) id(name string) *uuid.UUID {
	s := f.c.PostForm(name)
	if s == "" {
		return nil
	}
	id, err := uuid.Parse(s)
	if err != nil {
		f.bad[name] = "Choose an item from the list."
		return nil
	}
	return &id
}

func query(c *gin.Context, name string) *string {
	if v := strings.TrimSpace(c.Query(name)); v != "" {
		return &v
	}
	return nil
}

func pageNumber(c *gin.Context) int {
	n, err := strconv.Atoi(c.Query("page"))
	if err != nil || n < 0 || n > 100_000 {
		return 0
	}
	return n
}
