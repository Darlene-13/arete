package router

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func last(path string) string { return path[strings.LastIndex(path, "/")+1:] }

func (c *client) upload(path, content string) string {
	c.t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	f, err := w.CreateFormFile("file", "import.json")
	if err != nil {
		c.t.Fatal(err)
	}
	if _, err := io.WriteString(f, content); err != nil {
		c.t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		c.t.Fatal(err)
	}
	res, err := c.http.Post(c.base+path, w.FormDataContentType(), &b)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	page, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != http.StatusOK {
		c.t.Fatalf("%d %v", res.StatusCode, err)
	}
	return string(page)
}

func TestGlobalRecordsConnect(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	soon := time.Now().AddDate(0, 0, 8).Format("2006-01-02")
	has(t, c.get("/global", 200), "Start with", "/global/countries")
	programme, page := c.post("/global/programmes", url.Values{"title": {"MSc Systems"}, "university": {"Uni of Oulu"}, "degree_type": {"masters"},
		"tuition": {"12,000"}, "living": {"9000"}, "months": {"24"}, "deadline": {soon}, "tags": {"nordic"}}, 200)
	has(t, page, "Uni of Oulu", "No funding route yet", "21,000 a year", "42,000 for the whole programme", "nordic")

	uni := find(t, page, `href="/global/universities/([0-9a-f-]{36})"`)
	c.post("/global/universities/"+uni, url.Values{"title": {"Uni of Oulu"}, "country": {"Finland"}, "version": {"1"}}, 200)
	countries := c.get("/global/countries", 200)
	has(t, countries, "Finland", "1 university")
	finland := find(t, countries, `href="/global/countries/([0-9a-f-]{36})"`)
	c.post("/global/countries/"+finland, url.Values{"title": {"Finland"}, "role": {"secondary"}, "currency": {"eur"}, "usd_rate": {"1.1"}, "version": {"1"}}, 200)
	has(t, c.get(programme, 200), "EUR 21,000 a year, about USD 23,100", "Finland")

	_, page = c.post("/global/countries", url.Values{"title": {"finland"}}, 422)
	has(t, page, "You already have a country called Finland.")
	c.post("/global/countries", url.Values{"title": {"Canada"}}, 200)
	canada := find(t, c.get("/global/countries", 200), `href="/global/countries/([0-9a-f-]{36})">Canada`)
	has(t, c.get("/global/programmes?country="+finland, 200), "MSc Systems")
	hasNot(t, c.get("/global/programmes?country="+canada, 200), "MSc Systems")

	id := last(programme)
	fund, page := c.post("/global/funding", url.Values{"title": {"Nordic Award"}, "type": {"research_assistantship"}, "programmes": {id}}, 200)
	has(t, page, "Discovered", "Not yet verified")
	has(t, c.get(programme, 200), "Possible funding", "Nordic Award")
	has(t, c.get("/global/programmes?funding=possible_funding", 200), "MSc Systems")
	hasNot(t, c.get("/global/programmes?funding=funded", 200), "MSc Systems")
	_, page = c.post(fund+"/status", url.Values{"status": {"awarded"}}, 200)
	has(t, page, "Mark the money as confirmed")
	_, page = c.post(fund+"/status", url.Values{"status": {"preparing"}}, 200)
	has(t, page, "Stage updated.", "Preparing application")

	has(t, c.get("/command-centre", 200), "MSc Systems", "Programme due")
	has(t, c.get("/global", 200), "Your programme has a possible funding route", "MSc Systems, Uni of Oulu")
	has(t, c.get("/search?q=oulu", 200), "/global/universities/"+uni)
	c.post("/entities/"+uni+"/trash", nil, 200)
	hasNot(t, c.get(programme, 200), "Uni of Oulu")
	c.post("/entities/"+uni+"/restore", nil, 200)
	has(t, c.get(programme, 200), "Uni of Oulu")
	if s := c.logs.String(); strings.Contains(s, "level=ERROR") {
		t.Error(s)
	}
}

func TestGlobalEditsAndRefusals(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	path, _ := c.post("/global/pathways", url.Values{"title": {"PhD"}, "type": {"phd"}, "eligibility_rating": {"2"}, "eligibility_note": {"Needs research experience"}}, 200)
	other, _ := c.post("/global/pathways", url.Values{"title": {"Conversion"}, "type": {"conversion_masters"}}, 200)
	page := c.get("/global/pathways/compare?id="+last(path)+"&id="+last(other), 200)
	has(t, page, "Needs research experience", "1 of 10 rated", "Not recorded")
	has(t, c.get("/global/pathways/compare?id="+last(path), 200), "Choose between two and 6")
	c.get("/global/universities/compare", 404)
	c.get("/global/nowhere", 404)
	c.get("/global/countries/"+last(path), 404)
	c.post("/global/pathways/"+last(path)+"/status", url.Values{"status": {"awarded"}}, 404)

	c.post(path, url.Values{"title": {"PhD, funded"}, "version": {"1"}}, 200)
	_, page = c.post(path, url.Values{"title": {"Stale"}, "summary": {"my words"}, "version": {"1"}}, 409)
	has(t, page, "changed elsewhere", "my words")
	c.post(path, url.Values{"title": {"No version"}}, 409)
	_, page = c.post("/global/programmes", url.Values{"title": {"P"}, "eligibility": {"eligible"}, "website": {"javascript:alert(1)"}}, 422)
	has(t, page, "Say why you chose that eligibility.", "full web address")
	hasNot(t, page, `href="javascript`)
	c.post("/global/programmes", url.Values{"title": {"P"}, "pathways": {last(path), "not-an-id"}}, 422)
	country, _ := c.post("/global/countries", url.Values{"title": {"Kenya"}}, 200)
	c.post("/global/programmes", url.Values{"title": {"P"}, "pathways": {last(country)}}, 422)
}

func TestGlobalProfileIsKeptOnce(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	has(t, c.get("/global/profile", 200), "Leave this empty until you have the real figure")
	form := url.Values{"title": {"My profile"}, "city": {"Kisumu"}, "version": {"0"}}
	c.post("/global/profile", form, 200)
	page := c.get("/global/profile", 200)
	has(t, page, "Kisumu", `name="version" value="1"`)
	form.Set("city", "Mombasa")
	c.post("/global/profile", form, 409)
	form.Set("version", "1")
	c.post("/global/profile", form, 200)
	var n int
	if err := c.store.Pool.QueryRow(context.Background(), "SELECT count(*) FROM global_records WHERE kind = 'global_profile'").Scan(&n); err != nil || n != 1 {
		t.Errorf("%d profiles, %v", n, err)
	}
}

func TestGlobalImportIsAllOrNothing(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	good := `[{"section":"countries","title":"Japan","data":{"currency":"JPY"}},
		{"section":"funding","title":"Prize","data":{"type":"fellowship"},"refs":{"countries":["japan"]},"tags":["asia"]}]`
	has(t, c.upload("/global/import", good), "2 records added.")
	has(t, c.upload("/global/import", good), "0 records added.", "2 were already here")
	has(t, c.get("/global/funding", 200), "Prize", "Japan")
	bad := `[{"section":"countries","title":"Peru"},{"section":"funding","title":"Lost","refs":{"countries":["Atlantis"]}}]`
	has(t, c.upload("/global/import", bad), "Atlantis", "nothing was added")
	hasNot(t, c.get("/global/countries", 200), "Peru")
	has(t, c.upload("/global/import", "not json"), "an ARETÉ import file")
}
