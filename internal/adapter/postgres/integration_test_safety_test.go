package postgres_test

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
)

const destructiveTestDatabaseOptIn = "ALLOW_DESTRUCTIVE_TEST_DATABASE"

type postgresDatabaseTarget struct {
	host     string
	port     string
	database string
}

// integrationTestDatabaseURL returns the dedicated database URL used by
// PostgreSQL integration tests. The tests drop and recreate application tables,
// so they require an explicit opt-in and a database name ending in "_test".
func integrationTestDatabaseURL(t *testing.T) string {
	t.Helper()

	databaseURL := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}

	allowDestructive := os.Getenv(destructiveTestDatabaseOptIn) == "1"
	if err := validateIntegrationDatabaseURL(
		databaseURL,
		os.Getenv("DATABASE_URL"),
		allowDestructive,
	); err != nil {
		t.Fatalf("refusing to run destructive PostgreSQL integration tests: %v", err)
	}

	return databaseURL
}

func validateIntegrationDatabaseURL(
	testDatabaseURL string,
	applicationDatabaseURL string,
	allowDestructive bool,
) error {
	testTarget, err := parsePostgresDatabaseTarget(testDatabaseURL)
	if err != nil {
		return fmt.Errorf("invalid TEST_DATABASE_URL: %w", err)
	}

	if !strings.HasSuffix(strings.ToLower(testTarget.database), "_test") {
		return fmt.Errorf(
			"the TEST_DATABASE_URL database name %q must end with _test",
			testTarget.database,
		)
	}

	if strings.TrimSpace(applicationDatabaseURL) != "" {
		applicationTarget, err := parsePostgresDatabaseTarget(applicationDatabaseURL)
		if err != nil {
			return fmt.Errorf("cannot verify TEST_DATABASE_URL against DATABASE_URL: %w", err)
		}

		if testTarget == applicationTarget {
			return errors.New("TEST_DATABASE_URL points to the same PostgreSQL host, port, and database as DATABASE_URL")
		}
	}

	if !allowDestructive {
		return fmt.Errorf(
			"set %s=1 only when TEST_DATABASE_URL points to a disposable database; the integration tests drop and recreate public application tables",
			destructiveTestDatabaseOptIn,
		)
	}

	return nil
}

func parsePostgresDatabaseTarget(rawURL string) (postgresDatabaseTarget, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return postgresDatabaseTarget{}, fmt.Errorf("parse PostgreSQL URL: %w", err)
	}

	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "postgres" && scheme != "postgresql" {
		return postgresDatabaseTarget{}, errors.New("URL scheme must be postgres or postgresql")
	}

	host := strings.ToLower(parsed.Hostname())
	if host == "" {
		return postgresDatabaseTarget{}, errors.New("URL must specify a PostgreSQL host")
	}

	database := strings.TrimPrefix(parsed.Path, "/")
	if database == "" || strings.Contains(database, "/") {
		return postgresDatabaseTarget{}, errors.New("URL must specify exactly one database name")
	}

	port := parsed.Port()
	if port == "" {
		port = "5432"
	}

	return postgresDatabaseTarget{
		host:     host,
		port:     port,
		database: database,
	}, nil
}

func TestValidateIntegrationDatabaseURL(t *testing.T) {
	const safeTestURL = "postgres://tester:secret@127.0.0.1:5432/english_tutor_test?sslmode=disable"
	const applicationURL = "postgres://app:secret@127.0.0.1:5432/english_tutor?sslmode=disable"

	tests := []struct {
		name                   string
		testDatabaseURL        string
		applicationDatabaseURL string
		allowDestructive       bool
		wantErr                bool
	}{
		{
			name:                   "dedicated test database with explicit opt-in",
			testDatabaseURL:        safeTestURL,
			applicationDatabaseURL: applicationURL,
			allowDestructive:       true,
		},
		{
			name:            "explicit opt-in is required",
			testDatabaseURL: safeTestURL,
			wantErr:         true,
		},
		{
			name:             "database name must end in test",
			testDatabaseURL:  "postgres://tester:secret@127.0.0.1:5432/english_tutor?sslmode=disable",
			allowDestructive: true,
			wantErr:          true,
		},
		{
			name:                   "application database cannot be reused",
			testDatabaseURL:        safeTestURL,
			applicationDatabaseURL: "postgres://app:other-secret@127.0.0.1:5432/english_tutor_test",
			allowDestructive:       true,
			wantErr:                true,
		},
		{
			name:             "only PostgreSQL URLs are accepted",
			testDatabaseURL:  "mysql://tester:secret@127.0.0.1:3306/english_tutor_test",
			allowDestructive: true,
			wantErr:          true,
		},
		{
			name:             "database host is required",
			testDatabaseURL:  "postgres:///english_tutor_test",
			allowDestructive: true,
			wantErr:          true,
		},
		{
			name:             "database name is required",
			testDatabaseURL:  "postgres://tester:secret@127.0.0.1:5432/",
			allowDestructive: true,
			wantErr:          true,
		},
		{
			name:             "test database can use a non-default port",
			testDatabaseURL:  "postgres://tester:secret@127.0.0.1:5544/english_tutor_test",
			allowDestructive: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateIntegrationDatabaseURL(
				tt.testDatabaseURL,
				tt.applicationDatabaseURL,
				tt.allowDestructive,
			)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateIntegrationDatabaseURL() error = %v, wantErr %t", err, tt.wantErr)
			}
		})
	}
}
