package env

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadKeepsAmpersandsAndNeverOverrides(t *testing.T) {
	dir := t.TempDir()
	content := "ARETE_TEST_FILE=postgres://u:p@host/db?sslmode=require&channel_binding=require\nARETE_TEST_SET=from-file\nARETE_TEST_EMPTY=from-file\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	t.Setenv("ARETE_TEST_FILE", "")
	if err := os.Unsetenv("ARETE_TEST_FILE"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ARETE_TEST_SET", "from-environment")
	t.Setenv("ARETE_TEST_EMPTY", "")
	Load()
	for key, want := range map[string]string{
		"ARETE_TEST_FILE":  "postgres://u:p@host/db?sslmode=require&channel_binding=require",
		"ARETE_TEST_SET":   "from-environment",
		"ARETE_TEST_EMPTY": "",
	} {
		if got := Get(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}
