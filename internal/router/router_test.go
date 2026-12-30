package router

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/Darlene-13/arete"
	"github.com/Darlene-13/arete/internal/config"
	"github.com/Darlene-13/arete/internal/postgres"
	"github.com/Darlene-13/arete/internal/testsupport"
)

type client struct {
	t     *testing.T
	base  string
	http  *http.Client
	store *postgres.Store
	logs  *lockedBuffer
}

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}
func (l *lockedBuffer) String() string { l.mu.Lock(); defer l.mu.Unlock(); return l.b.String() }

func start(t *testing.T) *client {
	t.Helper()
	store := testsupport.Open(t)
	public, err := fs.Sub(arete.Public, "public")
	if err != nil {
		t.Fatal(err)
	}
	logs := &lockedBuffer{}
	srv := httptest.NewServer(New(config.Config{Development: true},
		slog.New(slog.NewTextHandler(logs, nil)), store, public))
	t.Cleanup(srv.Close)
	jar, _ := cookiejar.New(nil)
	return &client{t, srv.URL, &http.Client{Jar: jar}, store, logs}
}

func newClient(t *testing.T) *client {
	c := start(t)
	c.post("/settings/profile", url.Values{"name": {"Ada"}, "timezone": {"Africa/Nairobi"}, "day_starts_at": {"0"}}, 200)
	return c
}

func (c *client) do(method, path string, form url.Values, header map[string]string) (*http.Response, string) {
	c.t.Helper()
	req, err := http.NewRequest(method, c.base+path, strings.NewReader(form.Encode()))
	if err != nil {
		c.t.Fatal(err)
	}
	if method == "POST" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	return res, string(b)
}

func (c *client) get(path string, status int) string {
	c.t.Helper()
	res, body := c.do("GET", path, nil, nil)
	if res.StatusCode != status {
		c.t.Fatalf("GET %s: %d, want %d\n%s", path, res.StatusCode, status, body)
	}
	return body
}

func (c *client) post(path string, form url.Values, status int) (string, string) {
	c.t.Helper()
	res, body := c.do("POST", path, form, nil)
	if res.StatusCode != status {
		c.t.Fatalf("POST %s: %d, want %d\n%s", path, res.StatusCode, status, body)
	}
	return res.Request.URL.Path, body
}

func (c *client) autosave(id string, form url.Values) (int, int) {
	c.t.Helper()
	res, body := c.do("POST", "/journal/"+id, form, map[string]string{"Accept": "application/json"})
	var reply struct{ Version int }
	if err := json.Unmarshal([]byte(body), &reply); err != nil {
		c.t.Fatalf("%d %s", res.StatusCode, body)
	}
	return res.StatusCode, reply.Version
}

func has(t *testing.T, body string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(body, w) {
			t.Errorf("page is missing %q", w)
		}
	}
}

func hasNot(t *testing.T, body string, unwanted ...string) {
	t.Helper()
	for _, w := range unwanted {
		if strings.Contains(body, w) {
			t.Errorf("page should not contain %q", w)
		}
	}
}

func find(t *testing.T, body, pattern string) string {
	t.Helper()
	m := regexp.MustCompile(pattern).FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("no match for %s", pattern)
	}
	return m[1]
}

func TestOpensStraightToHome(t *testing.T) {
	t.Parallel()
	c := start(t)
	has(t, c.get("/command-centre", 200), `href="/settings"`, "setting your name and timezone")
	has(t, c.get("/settings", 200), "data-detect-zone")
	for _, gone := range []string{"/login", "/setup"} {
		c.get(gone, 404)
	}
	c.post("/settings/profile", url.Values{"name": {"Ada"}, "timezone": {"Africa/Nairobi"}, "day_starts_at": {"0"}}, 200)
	home := c.get("/command-centre", 200)
	has(t, home, ", Ada")
	hasNot(t, home, "setting your name and timezone")
}

func TestLandingLeadsToTheCommandCentre(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	page := c.get("/", 200)
	has(t, page, `href="/command-centre"`, "url(#petal-now)", "ἀρετή", "Step into today")
	hasNot(t, page, "url(#petal-lived)")
	has(t, c.get("/command-centre", 200), `aria-current="page"`, `data-set-mode="light"`, `data-set-mode="dark"`, `data-set-mode="auto"`, "/static/js/theme.js")
}

func TestRequestsFromOtherSitesAreRefused(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	for _, h := range []map[string]string{{"Sec-Fetch-Site": "cross-site"}, {"Sec-Fetch-Site": "same-site"}, {"Origin": "https://evil.example"}} {
		if res, _ := c.do("POST", "/tasks", url.Values{"title": {"forged"}}, h); res.StatusCode != http.StatusForbidden {
			t.Errorf("%v: %d", h, res.StatusCode)
		}
	}
	hasNot(t, c.get("/tasks", 200), "forged")
}

func TestSecurityHeadersAndAssets(t *testing.T) {
	t.Parallel()
	c := start(t)
	res, body := c.do("GET", "/", nil, nil)
	csp := res.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self';") || strings.Contains(csp, "unsafe") || res.Header.Get("Cache-Control") != "private, no-store" {
		t.Errorf("headers: %v", res.Header)
	}
	for _, m := range regexp.MustCompile(`(?:src|href)="(/[^"]+)"`).FindAllStringSubmatch(body, -1) {
		if strings.HasPrefix(m[1], "/static") || strings.Contains(m[1], ".") {
			c.get(m[1], 200)
		}
	}
	if regexp.MustCompile(`<[^>]+\s(style|on\w+)=`).MatchString(body) {
		t.Error("inline styles or handlers would be blocked by the content security policy")
	}
	c.get("/nothing-here", 404)
	c.get("/static/", 404)
}

func TestJournalNeverLosesWriting(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	id := find(t, c.get("/journal/new", 200), `action="/journal/([0-9a-f-]+)"`)
	c.get("/journal/"+id, 404)

	form := func(version int, body string) url.Values {
		return url.Values{"version": {fmt.Sprint(version)}, "title": {"On rivers"}, "type": {"reflection"}, "day": {"2026-12-30"}, "tags": {"Nature, nature, slow days"}, "body": {body}}
	}
	if s, v := c.autosave(id, form(0, "first draft")); s != 200 || v != 1 {
		t.Fatal(s, v)
	}
	if s, v := c.autosave(id, form(0, "first draft")); s != 200 || v != 1 {
		t.Fatalf("a retried save must not duplicate or conflict: %d v%d", s, v)
	}
	if s, v := c.autosave(id, form(1, "second draft")); s != 200 || v != 2 {
		t.Fatal(s, v)
	}
	stale := form(1, "written on the phone")
	if s, v := c.autosave(id, stale); s != http.StatusConflict || v != 2 {
		t.Fatalf("stale save: %d v%d", s, v)
	}
	has(t, c.get("/journal/"+id, 200), "second draft", "slow days")
	stale.Set("overwrite", "1")
	if s, v := c.autosave(id, stale); s != 200 || v != 3 {
		t.Fatal(s, v)
	}
	has(t, c.get("/journal/"+id, 200), "written on the phone")

	history := c.get("/journal/"+id+"/history", 200)
	has(t, history, "Replaced after a conflict")
	replaced := find(t, history, `href="(/journal/[0-9a-f-]+/history/[0-9a-f-]+)"[^<]*<[^<]*<[^>]*>[^<]*<span>Replaced after a conflict`)
	has(t, c.get(replaced, 200), "second draft")
	c.post(replaced, nil, 200)
	has(t, c.get("/journal/"+id, 200), "second draft")
	has(t, c.get("/journal/"+id+"/history", 200), "Replaced by a restored version")

	_, page := c.post("/journal/"+id, form(1, "typed without scripts"), http.StatusConflict)
	has(t, page, "typed without scripts", `name="overwrite" value="1"`)

	has(t, c.get("/search?q=draft", 200), "On rivers")
	has(t, c.get("/journal?tag=nature", 200), "On rivers")
	hasNot(t, c.get("/journal?type=gratitude", 200), "On rivers")

	c.post("/entities/"+id+"/trash", nil, 200)
	c.get("/journal/"+id, 404)
	hasNot(t, c.get("/search?q=draft", 200), "On rivers")
	if s, _ := c.autosave(id, form(4, "ghost")); s != http.StatusNotFound {
		t.Errorf("saving a trashed entry: %d", s)
	}
	c.post("/entities/"+id+"/restore", nil, 200)
	has(t, c.get("/journal/"+id, 200), "second draft")
}

func TestWritingIsSanitised(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	id := uuid.NewV7().String()
	evil := "**bold** <script>alert(1)</script> <img src=x onerror=alert(2)> [x](javascript:alert(3)) <a href='https://ok.example' onclick='alert(4)'>ok</a>"
	c.autosave(id, url.Values{"version": {"0"}, "title": {"<b>t</b>"}, "type": {"free"}, "day": {"2026-12-30"}, "body": {evil}})
	page := c.get("/journal/"+id, 200)
	has(t, page, "<strong>bold</strong>", "&lt;b&gt;t&lt;/b&gt;", "ok")
	hasNot(t, page, "<script>alert", "onerror=", "onclick=", `href="javascript:`, "ok.example")
}

func TestGoalsTasksAndHabits(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	goal, page := c.post("/goals", url.Values{"title": {"Understand databases"}, "description": {"So I can build one."}, "target": {"2027-06-01"}, "tags": {"craft"}}, 200)
	has(t, page, "Understand databases", "Target 1 Jun 2027")
	id := strings.TrimPrefix(goal, "/goals/")
	c.post(goal+"/milestones", url.Values{"title": {"Write a B-tree"}, "due": {"2027-02-01"}}, 200)
	c.post("/tasks", url.Values{"title": {"Read chapter one"}, "goal_id": {id}, "today": {"1"}}, 200)
	home := c.get("/command-centre", 200)
	has(t, home, "Read chapter one", "0 of 1 milestone")
	task := find(t, home, `action="/tasks/([0-9a-f-]+)/done"`)
	if res, _ := c.do("POST", "/tasks/"+task+"/done", url.Values{"done": {"1"}}, map[string]string{"HX-Request": "true"}); res.StatusCode != http.StatusNoContent {
		t.Fatal(res.StatusCode)
	}
	c.post("/habits", url.Values{"name": {"Walk outside"}, "goal_id": {""}}, 200)
	c.post("/milestones/"+find(t, c.get(goal, 200), `action="/milestones/([0-9a-f-]+)/toggle"`)+"/toggle", nil, 200)
	habit := find(t, c.get("/habits", 200), `action="/habits/([0-9a-f-]+)/mark"`)
	nairobi, _ := time.LoadLocation("Africa/Nairobi")
	today := time.Now().In(nairobi).Format("2006-01-02")
	c.post("/habits/"+habit+"/mark", url.Values{"day": {today}, "done": {"1"}}, 200)
	c.post("/habits/"+habit+"/mark", url.Values{"day": {today}, "done": {"1"}}, 200)
	day := c.get("/chronicle/day/"+today, 200)
	has(t, day, "Read chapter one", "Walk outside")
	has(t, c.get("/command-centre", 200), "1 of 1 milestone", "recorded something on 1 day this year")

	_, page = c.post(goal, url.Values{"version": {"1"}, "title": {""}, "status": {"active"}, "description": {"kept text"}}, http.StatusUnprocessableEntity)
	has(t, page, "Give this a title.", "kept text")
	_, page = c.post(goal, url.Values{"version": {"0"}, "title": {"Changed"}, "status": {"active"}}, http.StatusConflict)
	has(t, page, "changed elsewhere", `name="version" value="1"`)
	c.post(goal, url.Values{"version": {"1"}, "title": {"Understand databases"}, "status": {"achieved"}}, 200)
	hasNot(t, c.get("/command-centre", 200), "1 of 1 milestone")
}

func TestLibraryAndConnections(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	book, _ := c.post("/library", url.Values{"title": {"Middlemarch"}, "author": {"George Eliot"}, "category": {"Literature"}, "status": {"want_to_read"}, "pages": {"800"}}, 200)
	today := time.Now().UTC().Format("2006-01-02")
	c.post(book+"/sessions", url.Values{"day": {today}, "page": {"200"}, "minutes": {"45"}}, 200)
	page := c.get(book, 200)
	has(t, page, "Currently reading", "Page 200 of 800", `value="25"`)
	_, page = c.post(book+"/sessions", url.Values{"day": {today}, "page": {"900"}}, 200)
	has(t, page, "outside this book")
	_, page = c.post("/thinking", url.Values{"type": {"passage"}, "body": {"The growing good of the world"}, "locator": {"p. 838"}, "about": {strings.TrimPrefix(book, "/library/")}}, 200)
	has(t, page, "The growing good of the world", "p. 838", "Note added.")

	goal, _ := c.post("/goals", url.Values{"title": {"Read deeply"}}, 200)
	bookID, goalID := strings.TrimPrefix(book, "/library/"), strings.TrimPrefix(goal, "/goals/")
	hx := map[string]string{"HX-Request": "true"}
	_, results := c.do("GET", "/entities/"+goalID+"/links?q=middle", nil, hx)
	has(t, results, "Middlemarch")
	_, panel := c.do("POST", "/entities/"+goalID+"/links", url.Values{"other": {bookID}}, hx)
	has(t, panel, "Middlemarch", "Unlink")
	has(t, c.get(book, 200), "Read deeply")
	_, results = c.do("GET", "/entities/"+goalID+"/links?q=middle", nil, hx)
	hasNot(t, results, `name="other"`)
	c.do("POST", "/entities/"+bookID+"/links/"+goalID+"/delete", nil, hx)
	hasNot(t, c.get(goal, 200), "Middlemarch")
}

func TestLearningNeedsEvidence(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	path, _ := c.post("/learning", url.Values{"title": {"Operating Systems"}, "objectives": {"Write a scheduler."}}, 200)
	c.post(path+"/topics", url.Values{"title": {"Virtual memory"}}, 200)
	topic := "/topics/" + find(t, c.get(path, 200), `href="/topics/([0-9a-f-]+)"`)
	today := time.Now().UTC().Format("2006-01-02")
	c.post(topic+"/sessions", url.Values{"day": {today}, "minutes": {"90"}, "activity": {"watch"}}, 200)
	has(t, c.get(topic, 200), "Not started", "1 h 30 min")
	_, page := c.do("POST", topic+"/levels", url.Values{"level": {"4"}, "day": {today}}, map[string]string{"Referer": c.base + topic})
	has(t, page, "note what shows it", "Not started")
	_, page = c.post(topic+"/levels", url.Values{"level": {"4"}, "day": {today}, "evidence": {"Wrote a page-table walker"}}, 200)
	has(t, page, "Level 4 of 5", "Wrote a page-table walker")
	c.post(topic+"/review", url.Values{"day": {today}}, 200)
	has(t, c.get("/command-centre", 200), "Review Virtual memory")

	id := strings.TrimPrefix(path, "/learning/")
	c.post("/entities/"+id+"/trash", nil, 200)
	c.get(topic, 404)
	hasNot(t, c.get("/search?q=virtual", 200), "Virtual memory</a>")
	c.post("/entities/"+id+"/restore", nil, 200)
	has(t, c.get(topic, 200), "Level 4 of 5")
	c.post("/entities/"+id+"/trash", nil, 200)
	c.post("/entities/"+id+"/destroy", nil, 200)
	var left int
	if err := c.store.Pool.QueryRow(context.Background(), "SELECT count(*) FROM entities").Scan(&left); err != nil || left != 0 {
		t.Errorf("%d entities left after destroying the path (%v)", left, err)
	}
}

func TestUnreadableValuesWriteNothing(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	book, _ := c.post("/library", url.Values{"title": {"Emma"}, "category": {"Literature"}, "status": {"reading"}, "pages": {"400"}}, 200)
	path, _ := c.post("/learning", url.Values{"title": {"Compilers"}}, 200)
	c.post(path+"/topics", url.Values{"title": {"Parsing"}}, 200)
	topic := "/topics/" + find(t, c.get(path, 200), `href="/topics/([0-9a-f-]+)"`)
	count := func() (n int) {
		t.Helper()
		err := c.store.Pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM entities) + (SELECT count(*) FROM tasks) + (SELECT count(*) FROM habits)
			+ (SELECT count(*) FROM reading_sessions) + (SELECT count(*) FROM study_sessions) + (SELECT count(*) FROM topic_levels) + (SELECT coalesce(sum(version), 0) FROM entities)`).Scan(&n)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := count()
	for _, r := range []struct {
		path string
		form url.Values
	}{
		{"/thinking", url.Values{"type": {"idea"}, "body": {"x"}, "about": {"not-an-id"}}},
		{"/goals", url.Values{"title": {"x"}, "target": {"31/12/2026"}}},
		{"/tasks", url.Values{"title": {"x"}, "due": {"soon"}}},
		{"/habits", url.Values{"name": {"x"}, "goal_id": {"nope"}}},
		{"/learning", url.Values{"title": {"x"}, "version": {"one"}}},
		{path, url.Values{"title": {"Changed"}, "status": {"active"}, "version": {"1.5"}}},
		{"/library", url.Values{"title": {"x"}, "category": {"Literature"}, "status": {"reading"}, "pages": {"many"}}},
		{book + "/sessions", url.Values{"day": {""}, "page": {"10"}}},
		{book + "/sessions", url.Values{"day": {"2026-12-01"}, "page": {"ten"}, "minutes": {"5"}}},
		{topic + "/sessions", url.Values{"day": {""}, "minutes": {"10"}, "activity": {"read"}}},
		{topic + "/sessions", url.Values{"day": {"2026-02-30"}, "minutes": {"10"}, "activity": {"read"}}},
		{topic + "/levels", url.Values{"level": {"2"}, "day": {""}}},
		{topic + "/levels", url.Values{"level": {"two"}, "day": {"2026-12-01"}}},
		{"/chronicle/events", url.Values{"title": {"x"}, "day": {""}}},
	} {
		if res, page := c.do("POST", r.path, r.form, nil); res.StatusCode >= 500 || !strings.Contains(page, `class="alert"`) {
			t.Errorf("%s %v: %d without an explanation", r.path, r.form, res.StatusCode)
		}
		if after := count(); after != before {
			t.Fatalf("%s %v was stored", r.path, r.form)
		}
	}
}

func TestChroniclePages(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	_, page := c.post("/chronicle/events", url.Values{"title": {"Graduation"}, "day": {"2026-11-20"}, "from": {"14:30"}, "to": {"16:00"}}, 200)
	has(t, page, "Graduation", "14:30", "16:00")
	_, page = c.post("/chronicle/events", url.Values{"title": {"Backwards"}, "day": {"2026-11-20"}, "from": {"14:30"}, "to": {"13:00"}}, http.StatusUnprocessableEntity)
	has(t, page, "The end is before the start.")
	has(t, c.get("/chronicle?month=2026-11", 200), "Graduation")
	has(t, c.get("/chronicle/year/2026", 200), "20 November: 1 record")
	c.post("/chronicle/day/2026-11-20/ratings", url.Values{"wellbeing": {"4"}, "learning": {"0"}}, 200)
	has(t, c.get("/chronicle/day/2026-11-20", 200), `name="wellbeing" value="4" checked`)
	c.post("/chronicle/day/2026-11-20/ratings", url.Values{"wellbeing": {"0"}}, 200)
	hasNot(t, c.get("/chronicle/day/2026-11-20", 200), `value="4" checked`)
	for _, bad := range []string{"/chronicle/day/2026-13-40", "/chronicle/year/abc"} {
		c.get(bad, 404)
	}
}

func TestSettingsCaptureAndExport(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	_, fragment := c.do("POST", "/capture", url.Values{"body": {"Why do we forget dreams?\nAsk someone."}}, map[string]string{"HX-Request": "true"})
	has(t, fragment, "Saved.")
	has(t, c.get("/thinking", 200), "Why do we forget dreams?")
	c.autosave(uuid.NewV7().String(), url.Values{"version": {"0"}, "title": {"Café"}, "type": {"daily"}, "day": {"2026-12-30"}, "tags": {"x"}, "body": {"private words"}})
	_, page := c.post("/settings/profile", url.Values{"name": {"Ada L"}, "timezone": {"Mars/Base"}, "day_starts_at": {"3"}}, 200)
	has(t, page, "Choose a timezone")
	c.post("/settings/profile", url.Values{"name": {"Ada L"}, "timezone": {"America/New_York"}, "day_starts_at": {"3"}}, 200)
	has(t, c.get("/command-centre", 200), "Ada L")

	res, body := c.do("GET", "/settings/export", nil, nil)
	if res.Header.Get("Content-Type") != "application/zip" {
		t.Fatal(res.Header)
	}
	z, err := zip.NewReader(strings.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	contents := map[string]string{}
	for _, f := range z.File {
		r, _ := f.Open()
		b, _ := io.ReadAll(r)
		contents[f.Name] = string(b)
	}
	has(t, contents["data/journal_entries.jsonl"], "private words", `"title": "Café"`)
	has(t, contents["data/notes.jsonl"], "forget dreams")
	found := false
	for name, text := range contents {
		if strings.HasPrefix(name, "journal/2026-12-30-café-") {
			found = strings.Contains(text, "title: \"Café\"") && strings.Contains(text, "private words")
		}
	}
	if !found {
		t.Error("the journal is missing from the export as Markdown")
	}
	if strings.Contains(c.logs.String(), "private words") || strings.Contains(c.logs.String(), "forget dreams") {
		t.Error("private text reached the logs")
	}
}

func TestEmptyPagesRender(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	for _, p := range []string{"/", "/command-centre", "/journal", "/journal/new", "/thinking", "/thinking/new", "/goals", "/goals/new", "/tasks", "/habits", "/chronicle",
		"/chronicle/year/2026", "/chronicle/day/2026-12-30", "/chronicle/events/new", "/library", "/library/new", "/learning", "/learning/new", "/engineering/backend", "/engineering/infrastructure", "/engineering/agentic", "/trash", "/search", "/settings"} {
		body := c.get(p, 200)
		if !strings.HasSuffix(strings.TrimSpace(body), "</html>") {
			t.Errorf("%s did not finish rendering", p)
		}
		if strings.Contains(body, " style=") {
			t.Errorf("%s has an inline style the content security policy would block", p)
		}
	}
}

func TestEngineeringAreasKeepTheirOwnPaths(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	c.get("/engineering/frontend", 404)
	has(t, c.get("/learning/new?area=infrastructure", 200), `value="infrastructure" selected`)
	c.post("/learning", url.Values{"title": {"x"}, "area": {"frontend"}}, 422)

	path, _ := c.post("/learning", url.Values{"title": {"Kubernetes"}, "area": {"infrastructure"}}, 200)
	back, page := c.post(path+"/topics", url.Values{"title": {"Scheduling"}, "area": {"infrastructure"}}, 200)
	if back != "/engineering/infrastructure" {
		t.Errorf("adding a topic led to %s", back)
	}
	has(t, page, "Kubernetes", "Scheduling", "0 of 1 topic you can build")
	hasNot(t, c.get("/engineering/backend", 200), "Kubernetes")
	has(t, c.get("/learning", 200), "Kubernetes")

	topic := "/topics/" + find(t, page, `href="/topics/([0-9a-f-]+)"`)
	today := time.Now().UTC().Format("2006-01-02")
	c.post(topic+"/sessions", url.Values{"day": {today}, "minutes": {"90"}, "activity": {"build"}}, 200)
	c.post(topic+"/levels", url.Values{"level": {"4"}, "day": {today}, "evidence": {"Wrote a small scheduler"}}, 200)
	has(t, c.get("/engineering/infrastructure", 200), "Wrote a small scheduler", "1 h 30 min studied", "1 of 1 topic you can build")

	version := find(t, c.get(path+"/edit", 200), `name="version" value="([0-9]+)"`)
	c.post(path, url.Values{"title": {"Kubernetes"}, "status": {"active"}, "area": {"agentic"}, "version": {version}}, 200)
	hasNot(t, c.get("/engineering/infrastructure", 200), "Kubernetes")
	has(t, c.get("/engineering/agentic", 200), "Kubernetes", "Wrote a small scheduler")

	c.post("/entities/"+strings.TrimPrefix(path, "/learning/")+"/trash", nil, 200)
	hasNot(t, c.get("/engineering/agentic", 200), "Kubernetes", "Wrote a small scheduler")
}
