package telegram

import (
	"errors"
	"testing"
	"time"
)

func TestDialogStoreExpiresAfterThirtyMinutesOfInactivity(t *testing.T) {
	now := time.Date(2026, time.December, 4, 10, 0, 0, 0, time.UTC)
	store := newDialogStoreWithClock[string](dialogTTL, func() time.Time { return now })

	store.Start(100, "active dialog")
	now = now.Add(20 * time.Minute)
	if err := store.Update(100, func(value string) (string, error) {
		return value, nil
	}); err != nil {
		t.Fatalf("Update() before expiration: %v", err)
	}

	now = now.Add(29 * time.Minute)
	if got, err := store.Get(100); err != nil || got != "active dialog" {
		t.Fatalf("Get() before refreshed expiration = %q, %v", got, err)
	}

	now = now.Add(time.Minute)
	if _, err := store.Get(100); !errors.Is(err, ErrDialogNotFound) {
		t.Fatalf("Get() after expiration error = %v, want %v", err, ErrDialogNotFound)
	}
}

func TestDialogStoreUpdateDoesNotReviveExpiredDialog(t *testing.T) {
	now := time.Date(2026, time.December, 4, 10, 0, 0, 0, time.UTC)
	store := newDialogStoreWithClock[string](dialogTTL, func() time.Time { return now })
	store.Start(100, "active dialog")

	now = now.Add(dialogTTL)
	if err := store.Update(100, func(value string) (string, error) {
		return "updated", nil
	}); !errors.Is(err, ErrDialogNotFound) {
		t.Fatalf("Update() expired dialog error = %v, want %v", err, ErrDialogNotFound)
	}
}
