package config

import "testing"

func TestOnlyProductionLeavesThisComputer(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/arete")
	for mode, development := range map[string]bool{"": true, "development": true, "prod": true, "production": false} {
		t.Setenv("APP_ENV", mode)
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Development != development {
			t.Errorf("APP_ENV=%q: Development = %v, want %v", mode, cfg.Development, development)
		}
	}
}

func TestDatabaseURLIsRequired(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Error("expected an error without DATABASE_URL")
	}
}
