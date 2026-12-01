package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type studentInviteRepositoryStub struct {
	invite             domain.StudentInvite
	pending            []domain.StudentInvite
	student            domain.Student
	createErr          error
	requestErr         error
	pendingErr         error
	approveErr         error
	rejectErr          error
	createCalls        int
	requestCalls       int
	pendingCalls       int
	approveCalls       int
	rejectCalls        int
	lastTokenHash      string
	lastTelegramID     int64
	lastInviteID       int64
}

func (r *studentInviteRepositoryStub) CreateInvite(_ context.Context, invite domain.StudentInvite) (domain.StudentInvite, error) {
	r.createCalls++
	r.invite = invite
	if r.createErr != nil {
		return domain.StudentInvite{}, r.createErr
	}
	invite.ID = 1
	return invite, nil
}

func (r *studentInviteRepositoryStub) RequestRegistration(_ context.Context, tokenHash string, telegramID int64) (domain.StudentInvite, error) {
	r.requestCalls++
	r.lastTokenHash, r.lastTelegramID = tokenHash, telegramID
	return r.invite, r.requestErr
}

func (r *studentInviteRepositoryStub) GetPendingInvites(_ context.Context) ([]domain.StudentInvite, error) {
	r.pendingCalls++
	return r.pending, r.pendingErr
}

func (r *studentInviteRepositoryStub) ApproveInvite(_ context.Context, inviteID int64) (domain.Student, error) {
	r.approveCalls++
	r.lastInviteID = inviteID
	return r.student, r.approveErr
}

func (r *studentInviteRepositoryStub) RejectInvite(_ context.Context, inviteID int64) (domain.StudentInvite, error) {
	r.rejectCalls++
	r.lastInviteID = inviteID
	return r.invite, r.rejectErr
}

func TestStudentInviteServiceCreateInvite(t *testing.T) {
	repo := &studentInviteRepositoryStub{}
	service := NewStudentInviteService(repo)

	before := time.Now()
	invite, token, err := service.CreateInvite(context.Background(), domain.StudentInvite{
		StudentName: "  Alex  ",
	})
	after := time.Now()

	if err != nil {
		t.Fatalf("CreateInvite() error = %v", err)
	}
	if token == "" {
		t.Fatal("CreateInvite() returned an empty token")
	}
	if repo.createCalls != 1 {
		t.Fatalf("CreateInvite repository calls = %d, want 1", repo.createCalls)
	}

	hash := sha256.Sum256([]byte(token))
	wantHash := hex.EncodeToString(hash[:])
	if repo.invite.TokenHash != wantHash {
		t.Fatalf("stored token hash = %q, want %q", repo.invite.TokenHash, wantHash)
	}
	if repo.invite.TokenHash == token {
		t.Fatal("repository must receive a hash, not the raw token")
	}
	if invite.StudentName != "Alex" {
		t.Fatalf("student name = %q, want Alex", invite.StudentName)
	}
	if invite.Status != domain.StudentInviteStatusIssued {
		t.Fatalf("status = %q, want %q", invite.Status, domain.StudentInviteStatusIssued)
	}
	if invite.ExpiresAt.Before(before.Add(24*time.Hour)) || invite.ExpiresAt.After(after.Add(24*time.Hour)) {
		t.Fatalf("unexpected expiration time: %v", invite.ExpiresAt)
	}
}

func TestStudentInviteServiceCreateInviteRejectsInvalidName(t *testing.T) {
	repo := &studentInviteRepositoryStub{}
	service := NewStudentInviteService(repo)

	_, token, err := service.CreateInvite(context.Background(), domain.StudentInvite{
		StudentName: " ",
	})
	if !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("CreateInvite() error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if token != "" {
		t.Fatalf("token = %q, want empty token", token)
	}
	if repo.createCalls != 0 {
		t.Fatal("repository must not be called for invalid invitation")
	}
}

func TestStudentInviteServiceRequestRegistration(t *testing.T) {
	repo := &studentInviteRepositoryStub{}
	service := NewStudentInviteService(repo)
	ctx := context.Background()
	rawToken := "one-time-token"

	if _, err := service.RequestRegistration(ctx, rawToken, 0); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("invalid Telegram ID error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if _, err := service.RequestRegistration(ctx, "", 123); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("empty token error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repo.requestCalls != 0 {
		t.Fatal("repository must not be called for invalid request")
	}

	_, err := service.RequestRegistration(ctx, rawToken, 123)
	if err != nil {
		t.Fatalf("RequestRegistration() error = %v", err)
	}
	hash := sha256.Sum256([]byte(rawToken))
	if repo.lastTokenHash != hex.EncodeToString(hash[:]) {
		t.Fatal("repository did not receive the SHA-256 hash of the token")
	}
	if repo.lastTelegramID != 123 {
		t.Fatalf("Telegram ID = %d, want 123", repo.lastTelegramID)
	}
}

func TestStudentInviteServiceApproveAndRejectValidateIDs(t *testing.T) {
	repo := &studentInviteRepositoryStub{}
	service := NewStudentInviteService(repo)
	ctx := context.Background()

	if _, err := service.ApproveInvite(ctx, 0); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("ApproveInvite() error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if _, err := service.RejectInvite(ctx, -1); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("RejectInvite() error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if repo.approveCalls != 0 || repo.rejectCalls != 0 {
		t.Fatal("repository must not be called for invalid invitation IDs")
	}

	if _, err := service.ApproveInvite(ctx, 5); err != nil {
		t.Fatalf("ApproveInvite() error = %v", err)
	}
	if _, err := service.RejectInvite(ctx, 6); err != nil {
		t.Fatalf("RejectInvite() error = %v", err)
	}
	if repo.approveCalls != 1 || repo.rejectCalls != 1 {
		t.Fatalf("repository calls: approve=%d reject=%d, want 1 each", repo.approveCalls, repo.rejectCalls)
	}
}
