package models

import (
	"slices"
	"testing"
	"uuid"
)

func TestReorder(t *testing.T) {
	t.Parallel()
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	for _, x := range []struct {
		id   uuid.UUID
		to   string
		want []uuid.UUID
	}{
		{c, "first", []uuid.UUID{c, a, b}}, {c, "earlier", []uuid.UUID{a, c, b}}, {a, "later", []uuid.UUID{b, a, c}},
		{a, "earlier", []uuid.UUID{a, b, c}}, {c, "later", []uuid.UUID{a, b, c}},
	} {
		got, err := reorder([]uuid.UUID{a, b, c}, x.id, x.to)
		if err != nil || !slices.Equal(got, x.want) {
			t.Errorf("%s: got %v, %v", x.to, got, err)
		}
	}
	if _, err := reorder([]uuid.UUID{a}, b, "first"); err == nil {
		t.Error("moved a picture that isn't on the board")
	}
	if _, err := reorder([]uuid.UUID{a}, a, "sideways"); err == nil {
		t.Error("accepted an unknown direction")
	}
}
