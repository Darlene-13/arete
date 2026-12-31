package router

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Darlene-13/arete/internal/models"
)

func picture(t *testing.T, width, height int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, width, height)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func (c *client) addPicture(caption string, file []byte) (int, string) {
	c.t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile("picture", "picture.jpg")
	if err != nil {
		c.t.Fatal(err)
	}
	_, writeErr := part.Write(file)
	if err := errors.Join(writeErr, w.WriteField("caption", caption), w.Close()); err != nil {
		c.t.Fatal(err)
	}
	req, _ := http.NewRequest("POST", c.base+"/vision", &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("HX-Request", "true")
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	text, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(text)
}

func TestVisionBoardGreetsYou(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	has(t, c.get("/vision", 200), "Your board is empty", `aria-current="page"`)
	hasNot(t, c.get("/", 200), "Your vision board")
	sea := picture(t, 30, 20)
	if status, text := c.addPicture("A house by the sea", sea); status != 204 {
		t.Fatal(status, text)
	}
	c.addPicture("", picture(t, 10, 40))
	hasNot(t, c.get("/", 200), "Your vision board")
	c.post("/vision/ready", url.Values{"ready": {"1"}}, 200)
	landing := c.get("/", 200)
	has(t, landing, "Your vision board", "A house by the sea", `width="30" height="20"`, "Step into today", "Vision board picture 2")
	id := find(t, landing, `src="/vision/([0-9a-f-]+)/image" alt="A house by the sea"`)
	res, body := c.do("GET", "/vision/"+id+"/image", nil, nil)
	if body != string(sea) || res.Header.Get("Content-Type") != "image/jpeg" || !strings.HasPrefix(res.Header.Get("Cache-Control"), "private") {
		t.Error("the picture came back changed or publicly cacheable", res.Header)
	}

	hasNot(t, landing, "vision-italic")
	c.post("/vision/lettering", url.Values{"italic": {"1"}}, 200)
	has(t, c.get("/", 200), "board-few vision-italic")
	c.post("/vision/"+id+"/move", url.Values{"to": {"later"}}, 200)
	c.post("/vision/"+id, url.Values{"caption": {"<b>Home</b>"}, "note": {"Save every month"}}, 200)
	has(t, c.get("/vision", 200), "Save every month")
	landing = c.get("/", 200)
	has(t, landing, "&lt;b&gt;Home", "Vision board picture 1")
	if strings.Index(landing, "Vision board picture 1") > strings.Index(landing, "&lt;b&gt;Home") {
		t.Error("the picture didn't move later")
	}
	c.post("/vision/ready", url.Values{"ready": {"0"}}, 200)
	hasNot(t, c.get("/", 200), "Your vision board")
	c.post("/vision/"+id+"/delete", nil, 200)
	hasNot(t, c.get("/vision", 200), id)
	c.get("/vision/"+id+"/image", 404)
}

func TestVisionBoardRefusesBadPictures(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	whole := picture(t, 200, 200)
	for name, x := range map[string]struct {
		file []byte
		want string
	}{
		"page":    {[]byte("<html><script>alert(1)</script>"), "JPEG"},
		"empty":   {nil, "JPEG"},
		"damaged": {whole[:len(whole)/2], "damaged"},
		"wide":    {picture(t, 4001, 1), "4,000"},
		"heavy":   {append(picture(t, 9, 9), make([]byte, 3<<20)...), "3 MB"},
		"huge":    {make([]byte, 5<<20), "smaller"},
	} {
		status, text := c.addPicture("", x.file)
		if status != 422 || !strings.Contains(text, x.want) {
			t.Errorf("%s: %d %s", name, status, text)
		}
	}
	if status, _ := c.addPicture(strings.Repeat("a", 161), whole); status != 422 {
		t.Error("accepted a long caption")
	}
	has(t, c.get("/vision", 200), "Your board is empty")
}

func TestVisionBoardFillsUp(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	c.addPicture("", picture(t, 5, 5))
	if _, err := c.store.Pool.Exec(context.Background(), "INSERT INTO vision_pictures (user_id, width, height, image, position) SELECT user_id, 5, 5, image, n FROM vision_pictures, generate_series(2, 30) n"); err != nil {
		t.Fatal(err)
	}
	if status, text := c.addPicture("", picture(t, 5, 5)); status != 422 || !strings.Contains(text, "full at 30") {
		t.Error(status, text)
	}
}

func TestVisionMonthlyFollowUp(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	hasNot(t, c.get("/command-centre", 200), "follow-up is waiting")
	c.addPicture("A house by the sea", picture(t, 5, 5))
	has(t, c.get("/command-centre", 200), "follow-up is waiting")
	id := find(t, c.get("/vision", 200), `id="picture-([0-9a-f-]+)"`)
	if _, err := c.store.Pool.Exec(context.Background(), "UPDATE vision_pictures SET created_at = now() - interval '70 days'"); err != nil {
		t.Fatal(err)
	}
	now := models.MonthOf(time.Now().In(time.FixedZone("EAT", 3*3600)))
	before := now.AddDate(0, -1, 0).Format("2006-01")
	c.post("/vision/month", url.Values{"month": {before}, "status-" + id: {"stuck"}, "next-" + id: {"Open a savings account"}}, 200)
	page := c.get("/vision/month", 200)
	has(t, page, "You planned: Open a savings account", "Stuck")
	has(t, c.get("/command-centre", 200), "follow-up is waiting")

	_, body := c.post("/vision/month", url.Values{"month": {now.Format("2006-01")}, "did-" + id: {"Saved a little"}}, 422)
	has(t, body, "Choose how it’s going", "Saved a little")
	c.post("/vision/month", url.Values{"month": {now.Format("2006-01")}, "status-" + id: {"closer"}, "did-" + id: {"Saved a little"}}, 200)
	hasNot(t, c.get("/command-centre", 200), "follow-up is waiting")
	has(t, c.get("/vision", 200), "Moving closer")
	hasNot(t, c.get("/vision/month?month="+before, 200), "Saved a little")
	has(t, c.get("/vision/month?month=2001-01", 200), "There were no pictures")
	c.post("/vision/month", url.Values{"month": {now.Format("2006-01")}}, 200)
	has(t, c.get("/command-centre", 200), "follow-up is waiting")
}

func TestVisionRefusesLinksThatAreNotPins(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	for _, link := range []string{"", "https://example.com/pin/42/", "http://127.0.0.1/pin/42", "https://www.pinterest.com/someone/dream-home/"} {
		if res, body := c.do("POST", "/vision/pins", url.Values{"link": {link}}, map[string]string{"HX-Request": "true"}); res.StatusCode != 422 {
			t.Errorf("%s: %d %s", link, res.StatusCode, body)
		}
	}
}
