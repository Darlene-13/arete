package markdown

import (
	"strings"
	"testing"
)

func TestExcerptIsPlainText(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"# Title\n\n**Bold** and _soft_":               "Title Bold and soft",
		"> quoted\n\n- one\n- two":                     "quoted one two",
		"see [the docs](https://x.example/a_b)":        "see the docs",
		"snake_case_name & 1 < 2":                      "snake_case_name & 1 < 2",
		"kept <b>words</b> <script>x</script>":         "kept words x",
		"<div>\nraw HTML blocks are not shown\n</div>": "",
	} {
		if got := Excerpt(in, 200); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
	if got := Excerpt("wonderful wonderful days", 14); got != "wonderful…" {
		t.Errorf("cut mid-word: %q", got)
	}
}

func TestRenderIsSanitised(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"<script>x</script>", "<img src=x onerror=alert(1)>", "[a](javascript:alert(1))", "[a](data:text/html,x)", "<iframe src=//evil.example></iframe>", "<p style='position:fixed'>x</p>"} {
		out, err := Render(in)
		if err != nil {
			t.Fatal(err)
		}
		for _, bad := range []string{"<script", "onerror", "javascript:", "data:", "<iframe", "style="} {
			if strings.Contains(out, bad) {
				t.Errorf("%q rendered as %q", in, out)
			}
		}
	}
}
