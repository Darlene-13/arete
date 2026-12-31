package pinterest

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type fake map[string]string

func (f fake) RoundTrip(r *http.Request) (*http.Response, error) {
	reply, ok := f[r.URL.String()]
	res := &http.Response{StatusCode: 404, Header: http.Header{}, Request: r, Body: io.NopCloser(strings.NewReader(reply))}
	if to, moved := strings.CutPrefix(reply, "-> "); moved {
		res.StatusCode = 302
		res.Header.Set("Location", to)
	} else if ok {
		res.StatusCode = 200
	}
	return res, nil
}

const lookup = "https://www.pinterest.com/oembed.json?url=https%3A%2F%2Fwww.pinterest.com%2Fpin%2F42%2F"

func TestPicture(t *testing.T) {
	t.Parallel()
	web := fake{
		lookup:                              `{"thumbnail_url":"https://i.pinimg.com/236x/a/b.jpg"}`,
		"https://i.pinimg.com/736x/a/b.jpg": "large",
		"https://pin.it/abc":                "-> https://api.pinterest.com/url_shortener/abc/redirect/",
		"https://api.pinterest.com/url_shortener/abc/redirect/": "-> https://www.pinterest.com/pin/42/sent/?x=1",
		"https://pin.it/away":  "-> http://169.254.169.254/latest",
		"https://pin.it/board": "-> https://www.pinterest.com/someone/home/",
	}
	for _, link := range []string{"https://www.pinterest.com/pin/42/", "pinterest.com/pin/42", "https://ke.pinterest.com/pin/42/?utm=1", "https://www.pinterest.co.uk/pin/a-house--42/", "https://pin.it/abc"} {
		id, picture, err := New(web).Picture(t.Context(), link)
		if err != nil || id != "42" || string(picture) != "large" {
			t.Errorf("%s: %s %q %v", link, id, picture, err)
		}
	}
	for _, link := range []string{"", "https://example.com/pin/42/", "https://pinterest.com.evil.example/pin/42/", "https://evilpinterest.com/pin/42", "file:///pin/42", "https://www.pinterest.com/someone/home/", "https://pin.it/away", "https://pin.it/board"} {
		if _, _, err := New(web).Picture(t.Context(), link); !errors.Is(err, ErrNotPin) {
			t.Errorf("%s: %v", link, err)
		}
	}
}

func TestPictureFallsBackAndRefusesOtherHosts(t *testing.T) {
	t.Parallel()
	small := fake{lookup: `{"thumbnail_url":"https://i.pinimg.com/236x/a/b.jpg"}`, "https://i.pinimg.com/236x/a/b.jpg": "small"}
	if _, picture, err := New(small).Picture(t.Context(), "pinterest.com/pin/42"); err != nil || string(picture) != "small" {
		t.Errorf("%q %v", picture, err)
	}
	for _, web := range []fake{{}, {lookup: `{"thumbnail_url":"http://localhost/x.jpg"}`}, {lookup: `{}`}} {
		if _, _, err := New(web).Picture(t.Context(), "pinterest.com/pin/42"); !errors.Is(err, ErrMissing) {
			t.Error(err)
		}
	}
}
