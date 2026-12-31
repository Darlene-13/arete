package pinterest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var (
	ErrNotPin      = errors.New("not a link to a pin")
	ErrMissing     = errors.New("the pin is private or gone")
	ErrUnreachable = errors.New("pinterest could not be reached")
)

const pictureBytes = 3 << 20

var (
	siteHost = regexp.MustCompile(`^([a-z-]+\.)?pinterest\.(com|[a-z]{2}|co\.[a-z]{2}|com\.[a-z]{2})$`)
	pinPath  = regexp.MustCompile(`^/pin/(?:[^/]*--)?([0-9]{1,30})(?:/|$)`)
	sized    = regexp.MustCompile(`^/[0-9]+x[0-9]*/`)
)

type Client struct{ transport http.RoundTripper }

func New(transport http.RoundTripper) *Client { return &Client{transport} }

func PinLink(id string) string { return "https://www.pinterest.com/pin/" + id + "/" }

func parse(link string) (*url.URL, error) {
	link = strings.TrimSpace(link)
	if !strings.Contains(link, "://") {
		link = "https://" + link
	}
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, ErrNotPin
	}
	return u, nil
}

func pinID(u *url.URL) string {
	if !siteHost.MatchString(strings.ToLower(u.Hostname())) {
		return ""
	}
	if m := pinPath.FindStringSubmatch(u.Path); m != nil {
		return m[1]
	}
	return ""
}

func (c *Client) get(ctx context.Context, link string, follow func(*http.Request, []*http.Request) error) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; link-preview)")
	client := http.Client{Transport: c.transport, CheckRedirect: follow, Timeout: 8 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnreachable, err)
	}
	return res, nil
}

func stay(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

func (c *Client) resolve(ctx context.Context, link string) (string, error) {
	u, err := parse(link)
	if err != nil {
		return "", err
	}
	if id := pinID(u); id != "" {
		return id, nil
	}
	code := strings.Trim(u.Path, "/")
	if strings.ToLower(u.Hostname()) != "pin.it" || code == "" || strings.Contains(code, "/") {
		return "", ErrNotPin
	}
	id := ""
	res, err := c.get(ctx, "https://pin.it/"+url.PathEscape(code), func(next *http.Request, seen []*http.Request) error {
		id = pinID(next.URL)
		if id != "" || len(seen) > 5 || next.URL.Scheme != "https" || !siteHost.MatchString(next.URL.Hostname()) {
			return http.ErrUseLastResponse
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	_ = res.Body.Close()
	if id == "" {
		return "", ErrNotPin
	}
	return id, nil
}

func (c *Client) Picture(ctx context.Context, link string) (id string, picture []byte, err error) {
	if id, err = c.resolve(ctx, link); err != nil {
		return "", nil, err
	}
	thumbnail, err := c.thumbnail(ctx, id)
	if err != nil {
		return "", nil, err
	}
	large := *thumbnail
	large.Path = sized.ReplaceAllString(thumbnail.Path, "/736x/")
	if picture, err = c.download(ctx, large.String()); errors.Is(err, ErrMissing) {
		picture, err = c.download(ctx, thumbnail.String())
	}
	return id, picture, err
}

func (c *Client) thumbnail(ctx context.Context, id string) (*url.URL, error) {
	res, err := c.get(ctx, "https://www.pinterest.com/oembed.json?url="+url.QueryEscape(PinLink(id)), stay)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500:
		return nil, fmt.Errorf("%w: status %d", ErrUnreachable, res.StatusCode)
	case res.StatusCode != http.StatusOK:
		return nil, ErrMissing
	}
	var pin struct {
		Thumbnail string `json:"thumbnail_url"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&pin); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnreachable, err)
	}
	u, err := url.Parse(pin.Thumbnail)
	if err != nil || u.Scheme != "https" || u.Host != "i.pinimg.com" {
		return nil, ErrMissing
	}
	return u, nil
}

func (c *Client) download(ctx context.Context, link string) ([]byte, error) {
	res, err := c.get(ctx, link, stay)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, ErrMissing
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, pictureBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnreachable, err)
	}
	if len(b) > pictureBytes {
		return nil, ErrMissing
	}
	return b, nil
}
