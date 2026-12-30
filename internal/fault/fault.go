package fault

import (
	"errors"
	"sort"
	"strings"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("changed elsewhere since it was opened")
)

type Invalid map[string]string

func (i Invalid) Error() string {
	keys := make([]string, 0, len(i))
	for k := range i {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	msgs := make([]string, 0, len(i))
	for _, k := range keys {
		msgs = append(msgs, i[k])
	}
	return strings.Join(msgs, " ")
}

func (i Invalid) Add(bad bool, field, msg string) {
	if _, seen := i[field]; bad && !seen {
		i[field] = msg
	}
}

func (i Invalid) Err() error {
	if len(i) == 0 {
		return nil
	}
	return i
}

func Affected(n int64, err error) error {
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}
