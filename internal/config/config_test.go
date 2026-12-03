package config

import "testing"

func TestPropertyTimezone(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/bookin")
	t.Setenv("HTTP_ADDR", ":8080")
	for _, timezone := range []string{"", "Asia/Barnaul", "UTC", "not/a/timezone"} {
		t.Run(timezone, func(t *testing.T) {
			t.Setenv("PROPERTY_TIMEZONE", timezone)
			cfg, err := Load()
			if timezone == "not/a/timezone" {
				if err == nil {
					t.Fatal("invalid timezone was accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			expected := timezone
			if expected == "" {
				expected = "Asia/Barnaul"
			}
			if cfg.PropertyLocation.String() != expected {
				t.Fatalf("got %s, expected %s", cfg.PropertyLocation, expected)
			}
		})
	}
}
