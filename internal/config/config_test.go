package config

import (
	"os"
	"strings"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	clearConfigEnv(t)

	writeEnvFile(t, `
TELEGRAM_BOT_TOKEN=test-token
ADMIN_TELEGRAM_ID=123456789
DATABASE_URL=postgres://user:password@localhost:5432/english_bot
TIME_ZONE=UTC
`)

	got, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if got.Token != "test-token" {
		t.Errorf("Token = %q, want %q", got.Token, "test-token")
	}

	if got.AdminTelegramID != 123456789 {
		t.Errorf("AdminTelegramID = %d, want %d", got.AdminTelegramID, 123456789)
	}

	if got.DatabaseURL != "postgres://user:password@localhost:5432/english_bot" {
		t.Errorf("DatabaseURL = %q", got.DatabaseURL)
	}

	if got.TimeZone.String() != "UTC" {
		t.Errorf("TimeZone = %q, want %q", got.TimeZone.String(), "UTC")
	}
}

func TestLoadConfigWithoutEnvFile(t *testing.T) {
	t.Chdir(t.TempDir())
	clearConfigEnv(t)
	setValidConfigEnv(t)

	got, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if got.Token != "test-token" {
		t.Errorf("Token = %q, want %q", got.Token, "test-token")
	}

	if got.AdminTelegramID != 123456789 {
		t.Errorf("AdminTelegramID = %d, want %d", got.AdminTelegramID, 123456789)
	}

	if got.DatabaseURL != "postgres://user:password@localhost:5432/english_bot" {
		t.Errorf("DatabaseURL = %q", got.DatabaseURL)
	}
}

func TestLoadConfigEnvironmentTakesPrecedence(t *testing.T) {
	t.Chdir(t.TempDir())
	clearConfigEnv(t)

	writeEnvFile(t, `
TELEGRAM_BOT_TOKEN=dotenv-token
ADMIN_TELEGRAM_ID=111111
DATABASE_URL=postgres://dotenv:password@localhost:5432/dotenv
TIME_ZONE=Europe/Moscow
`)

	setValidConfigEnv(t)
	t.Setenv("TIME_ZONE", "UTC")

	got, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if got.Token != "test-token" {
		t.Errorf("Token = %q, want OS environment value", got.Token)
	}

	if got.AdminTelegramID != 123456789 {
		t.Errorf("AdminTelegramID = %d, want OS environment value", got.AdminTelegramID)
	}

	if got.DatabaseURL != "postgres://user:password@localhost:5432/english_bot" {
		t.Errorf("DatabaseURL = %q, want OS environment value", got.DatabaseURL)
	}

	if got.TimeZone.String() != "UTC" {
		t.Errorf("TimeZone = %q, want OS environment value UTC", got.TimeZone.String())
	}
}

func TestLoadConfigTrimsWhitespace(t *testing.T) {
	t.Chdir(t.TempDir())
	clearConfigEnv(t)

	t.Setenv("TELEGRAM_BOT_TOKEN", "  test-token  ")
	t.Setenv("ADMIN_TELEGRAM_ID", "  123456789  ")
	t.Setenv("DATABASE_URL", "  postgres://user:password@localhost:5432/english_bot  ")
	t.Setenv("TIME_ZONE", "  UTC  ")

	got, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if got.Token != "test-token" {
		t.Errorf("Token = %q, want %q", got.Token, "test-token")
	}

	if got.AdminTelegramID != 123456789 {
		t.Errorf("AdminTelegramID = %d, want %d", got.AdminTelegramID, 123456789)
	}

	if got.DatabaseURL != "postgres://user:password@localhost:5432/english_bot" {
		t.Errorf("DatabaseURL = %q", got.DatabaseURL)
	}

	if got.TimeZone.String() != "UTC" {
		t.Errorf("TimeZone = %q, want %q", got.TimeZone.String(), "UTC")
	}
}

func TestLoadConfigDefaultsTimezoneToUTC(t *testing.T) {
	t.Chdir(t.TempDir())
	clearConfigEnv(t)
	setValidConfigEnv(t)

	got, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if got.TimeZone.String() != "UTC" {
		t.Errorf("TimeZone = %q, want %q", got.TimeZone.String(), "UTC")
	}
}

func TestLoadConfigRejectsInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]string
		wantError string
	}{
		{
			name:      "empty bot token",
			overrides: map[string]string{"TELEGRAM_BOT_TOKEN": ""},
			wantError: "empty bot token",
		},
		{
			name:      "empty admin ID",
			overrides: map[string]string{"ADMIN_TELEGRAM_ID": ""},
			wantError: "empty admin telegram ID",
		},
		{
			name:      "invalid admin ID",
			overrides: map[string]string{"ADMIN_TELEGRAM_ID": "not-a-number"},
			wantError: "parse id:",
		},
		{
			name:      "zero admin ID",
			overrides: map[string]string{"ADMIN_TELEGRAM_ID": "0"},
			wantError: "admin telegram ID must be more than zero",
		},
		{
			name:      "negative admin ID",
			overrides: map[string]string{"ADMIN_TELEGRAM_ID": "-123"},
			wantError: "admin telegram ID must be more than zero",
		},
		{
			name:      "empty database URL",
			overrides: map[string]string{"DATABASE_URL": ""},
			wantError: "empty database url",
		},
		{
			name:      "invalid timezone",
			overrides: map[string]string{"TIME_ZONE": "Not/ARealTimezone"},
			wantError: "load location:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			clearConfigEnv(t)
			setValidConfigEnv(t)

			for key, value := range tt.overrides {
				t.Setenv(key, value)
			}

			_, err := LoadConfig()
			if err == nil {
				t.Fatal("LoadConfig() expected an error, got nil")
			}

			if !strings.Contains(err.Error(), tt.wantError) {
				t.Errorf(
					"LoadConfig() error = %q, want error containing %q",
					err.Error(),
					tt.wantError,
				)
			}
		})
	}
}

func TestLoadConfigRejectsMalformedEnvFile(t *testing.T) {
	t.Chdir(t.TempDir())
	clearConfigEnv(t)
	setValidConfigEnv(t)

	writeEnvFile(t, "INVALID!KEY=value\n")

	_, err := LoadConfig()
	if err == nil {
		t.Fatal("LoadConfig() expected an error for malformed .env, got nil")
	}

	if !strings.Contains(err.Error(), "cannot load config:") {
		t.Errorf("LoadConfig() error = %q, want error about loading config", err.Error())
	}
}

func setValidConfigEnv(t *testing.T) {
	t.Helper()

	t.Setenv("TELEGRAM_BOT_TOKEN", "test-token")
	t.Setenv("ADMIN_TELEGRAM_ID", "123456789")
	t.Setenv("DATABASE_URL", "postgres://user:password@localhost:5432/english_bot")
}

func writeEnvFile(t *testing.T, content string) {
	t.Helper()

	if err := os.WriteFile(".env", []byte(content), 0600); err != nil {
		t.Fatalf("write .env: %v", err)
	}
}

func clearConfigEnv(t *testing.T) {
	t.Helper()

	keys := []string{
		"TELEGRAM_BOT_TOKEN",
		"ADMIN_TELEGRAM_ID",
		"DATABASE_URL",
		"TIME_ZONE",
	}

	for _, key := range keys {
		value, existed := os.LookupEnv(key)

		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset environment variable %s: %v", key, err)
		}

		keyToRestore := key
		valueToRestore := value
		wasSet := existed

		t.Cleanup(func() {
			var err error

			if wasSet {
				err = os.Setenv(keyToRestore, valueToRestore)
			} else {
				err = os.Unsetenv(keyToRestore)
			}

			if err != nil {
				t.Errorf("restore environment variable %s: %v", keyToRestore, err)
			}
		})
	}
}
