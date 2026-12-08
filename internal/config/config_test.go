package config

import (
	"os"
	"testing"
)

func TestPropertyTimezone(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/bookin")
	t.Setenv("HTTP_ADDR", ":8080")
	t.Setenv("ADMIN_LOGIN", "admin")
	t.Setenv("ADMIN_PASSWORD", "password")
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

func TestAdminCredentials(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/bookin")
	t.Setenv("HTTP_ADDR", ":8080")
	t.Setenv("ADMIN_LOGIN", "  admin  ")
	t.Setenv("ADMIN_PASSWORD", "  password  ")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AdminLogin != "admin" {
		t.Fatalf("got admin login %q, want trimmed login", cfg.AdminLogin)
	}
	if cfg.AdminPassword != "  password  " {
		t.Fatal("admin password whitespace was not preserved")
	}
}

func TestAdminCredentialsRequired(t *testing.T) {
	tests := []struct {
		name      string
		login     *string
		password  *string
		wantError string
	}{
		{name: "missing login", password: stringValue("password"), wantError: "ADMIN_LOGIN is required"},
		{name: "blank login", login: stringValue("  \t"), password: stringValue("password"), wantError: "ADMIN_LOGIN is required"},
		{name: "missing password", login: stringValue("admin"), wantError: "ADMIN_PASSWORD is required"},
		{name: "blank password", login: stringValue("admin"), password: stringValue("  \t"), wantError: "ADMIN_PASSWORD is required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", "postgres://localhost/bookin")
			t.Setenv("HTTP_ADDR", ":8080")
			setOptionalEnv(t, "ADMIN_LOGIN", tt.login)
			setOptionalEnv(t, "ADMIN_PASSWORD", tt.password)

			_, err := Load()
			if err == nil || err.Error() != tt.wantError {
				t.Fatalf("Load() error = %v, want %q", err, tt.wantError)
			}
		})
	}
}

func stringValue(value string) *string {
	return &value
}

func setOptionalEnv(t *testing.T, key string, value *string) {
	t.Helper()
	if value != nil {
		t.Setenv(key, *value)
		return
	}

	previous, existed := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatalf("unset %s: %v", key, err)
	}
	t.Cleanup(func() {
		if existed {
			_ = os.Setenv(key, previous)
		} else {
			_ = os.Unsetenv(key)
		}
	})
}
