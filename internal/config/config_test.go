package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeEnvFile(t *testing.T, content string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}
	t.Chdir(filepath.Dir(path))
}

func clearConfigEnv(t *testing.T) {
	t.Helper()

	keys := []string{
		"TELEGRAM_BOT_TOKEN",
		"ADMIN_TELEGRAM_ID",
		"DATABASE_URL",
		"TIME_ZONE",
	}

	type previousValue struct {
		value   string
		present bool
	}
	previous := make(map[string]previousValue, len(keys))

	for _, key := range keys {
		value, present := os.LookupEnv(key)
		previous[key] = previousValue{value: value, present: present}
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset environment variable %s: %v", key, err)
		}
	}

	t.Cleanup(func() {
		for key, old := range previous {
			var err error
			if old.present {
				err = os.Setenv(key, old.value)
			} else {
				err = os.Unsetenv(key)
			}
			if err != nil {
				t.Errorf("restore environment variable %s: %v", key, err)
			}
		}
	})
}

func TestLoadConfig(t *testing.T) {
	clearConfigEnv(t)
	writeEnvFile(t, strings.Join([]string{
		"TELEGRAM_BOT_TOKEN=test-token",
		"ADMIN_TELEGRAM_ID=123456",
		"DATABASE_URL=postgres://user:pass@localhost:5432/testdb",
		"TIME_ZONE=Europe/Moscow",
	}, "\n"))

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.Token != "test-token" {
		t.Fatalf("Token = %q, want %q", cfg.Token, "test-token")
	}
	if cfg.AdminTelegramID != 123456 {
		t.Fatalf("AdminTelegramID = %d, want 123456", cfg.AdminTelegramID)
	}
	if cfg.DatabaseURL != "postgres://user:pass@localhost:5432/testdb" {
		t.Fatalf("DatabaseURL = %q", cfg.DatabaseURL)
	}
	if cfg.TimeZone == nil || cfg.TimeZone.String() != "Europe/Moscow" {
		t.Fatalf("TimeZone = %v, want Europe/Moscow", cfg.TimeZone)
	}
}

func TestLoadConfigDefaultsTimezoneToUTC(t *testing.T) {
	clearConfigEnv(t)
	writeEnvFile(t, strings.Join([]string{
		"TELEGRAM_BOT_TOKEN=test-token",
		"ADMIN_TELEGRAM_ID=123456",
		"DATABASE_URL=postgres://localhost/testdb",
	}, "\n"))

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.TimeZone.String() != "UTC" {
		t.Fatalf("TimeZone = %q, want UTC", cfg.TimeZone)
	}
}

func TestLoadConfigRejectsInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name    string
		env     string
		wantErr string
	}{
		{
			name: "missing token",
			env: strings.Join([]string{
				"ADMIN_TELEGRAM_ID=123",
				"DATABASE_URL=postgres://localhost/testdb",
			}, "\n"),
			wantErr: "empty bot token",
		},
		{
			name: "missing admin ID",
			env: strings.Join([]string{
				"TELEGRAM_BOT_TOKEN=test-token",
				"DATABASE_URL=postgres://localhost/testdb",
			}, "\n"),
			wantErr: "empty adminTelegramID",
		},
		{
			name: "invalid admin ID",
			env: strings.Join([]string{
				"TELEGRAM_BOT_TOKEN=test-token",
				"ADMIN_TELEGRAM_ID=not-a-number",
				"DATABASE_URL=postgres://localhost/testdb",
			}, "\n"),
			wantErr: "parse id",
		},
		{
			name: "missing database URL",
			env: strings.Join([]string{
				"TELEGRAM_BOT_TOKEN=test-token",
				"ADMIN_TELEGRAM_ID=123",
			}, "\n"),
			wantErr: "empty databaseURL",
		},
		{
			name: "invalid timezone",
			env: strings.Join([]string{
				"TELEGRAM_BOT_TOKEN=test-token",
				"ADMIN_TELEGRAM_ID=123",
				"DATABASE_URL=postgres://localhost/testdb",
				"TIME_ZONE=Invalid/Timezone",
			}, "\n"),
			wantErr: "load location",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearConfigEnv(t)
			writeEnvFile(t, tt.env)

			_, err := LoadConfig()
			if err == nil {
				t.Fatalf("LoadConfig() error = nil, want error containing %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("LoadConfig() error = %q, want substring %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoadConfigRequiresEnvFile(t *testing.T) {
	clearConfigEnv(t)
	t.Chdir(t.TempDir())

	_, err := LoadConfig()
	if err == nil {
		t.Fatal("LoadConfig() error = nil, want missing .env error")
	}
}
