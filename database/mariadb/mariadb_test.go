package mariadb

import (
	"testing"

	"github.com/go-sql-driver/mysql"
)

// A DSN without parseTime=true makes the driver return DATETIME columns as
// []uint8, which cannot be scanned into the history row's time.Time.
func TestWithParseTimeForcesParseTime(t *testing.T) {
	cases := []string{
		"user:pass@tcp(localhost:3306)/app",
		"user:pass@tcp(localhost:3306)/app?parseTime=false&charset=utf8mb4",
		"user:pass@tcp(localhost:3306)/app?parseTime=true",
	}
	for _, dsn := range cases {
		got, err := withParseTime(dsn)
		if err != nil {
			t.Fatalf("withParseTime(%q): %v", dsn, err)
		}
		cfg, err := mysql.ParseDSN(got)
		if err != nil {
			t.Fatalf("ParseDSN(%q): %v", got, err)
		}
		if !cfg.ParseTime {
			t.Errorf("withParseTime(%q) = %q: parseTime not enabled", dsn, got)
		}
		if cfg.DBName != "app" || cfg.User != "user" || cfg.Passwd != "pass" {
			t.Errorf("withParseTime(%q) = %q: lost connection settings", dsn, got)
		}
	}
}

func TestWithParseTimeRejectsInvalidDSN(t *testing.T) {
	if _, err := withParseTime("invalid-dsn-that-does-not-resolve"); err == nil {
		t.Fatal("expected an error for an invalid DSN")
	}
}
