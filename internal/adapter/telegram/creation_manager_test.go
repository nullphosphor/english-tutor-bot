package telegram

import (
	"errors"
	"testing"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

func TestLessonCreationManagerLifecycle(t *testing.T) {
	manager := NewLessonCreationManager()
	const adminID int64 = 100

	if _, err := manager.GetState(adminID); !errors.Is(err, ErrDialogNotFound) {
		t.Fatalf("GetState() error = %v, want %v", err, ErrDialogNotFound)
	}

	manager.Start(adminID)
	state, err := manager.GetState(adminID)
	if err != nil {
		t.Fatalf("GetState() error = %v", err)
	}
	if state.Step != LessonStepWaitingStudentID {
		t.Fatalf("step = %q, want %q", state.Step, LessonStepWaitingStudentID)
	}

	if err := manager.UpdateDate(adminID, time.Now(), LessonStepWaitingPlatform); !errors.Is(err, ErrInvalidDialogStep) {
		t.Fatalf("UpdateDate() from wrong step error = %v, want %v", err, ErrInvalidDialogStep)
	}

	if err := manager.UpdateState(adminID, 42, LessonStepWaitingDate); err != nil {
		t.Fatalf("UpdateState() error = %v", err)
	}
	date := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	if err := manager.UpdateDate(adminID, date, LessonStepWaitingPlatform); err != nil {
		t.Fatalf("UpdateDate() error = %v", err)
	}
	if err := manager.UpdatePlatform(adminID, "Zoom", LessonStepWaitingURL); err != nil {
		t.Fatalf("UpdatePlatform() error = %v", err)
	}
	if err := manager.UpdateURL(adminID, "https://zoom.us/j/123", LessonStepWaitingConfirm); err != nil {
		t.Fatalf("UpdateURL() error = %v", err)
	}

	state, err = manager.BeginCreation(adminID)
	if err != nil {
		t.Fatalf("BeginCreation() error = %v", err)
	}
	if state.Step != LessonStepCreating {
		t.Fatalf("step = %q, want %q", state.Step, LessonStepCreating)
	}
	if err := manager.CancelDialog(adminID); !errors.Is(err, ErrInvalidDialogStep) {
		t.Fatalf("CancelDialog() while creating error = %v, want %v", err, ErrInvalidDialogStep)
	}
	if err := manager.ReturnToConfirmation(adminID); err != nil {
		t.Fatalf("ReturnToConfirmation() error = %v", err)
	}
	if err := manager.CancelDialog(adminID); err != nil {
		t.Fatalf("CancelDialog() error = %v", err)
	}
	if _, err := manager.GetState(adminID); !errors.Is(err, ErrDialogNotFound) {
		t.Fatalf("GetState() after cancellation error = %v, want %v", err, ErrDialogNotFound)
	}
}

func TestLessonCreationManagerOperationsForUnknownDialog(t *testing.T) {
	manager := NewLessonCreationManager()
	const adminID int64 = 100

	if err := manager.UpdateState(adminID, 1, LessonStepWaitingDate); !errors.Is(err, ErrDialogNotFound) {
		t.Fatalf("UpdateState() error = %v, want %v", err, ErrDialogNotFound)
	}
	if _, err := manager.BeginCreation(adminID); !errors.Is(err, ErrDialogNotFound) {
		t.Fatalf("BeginCreation() error = %v, want %v", err, ErrDialogNotFound)
	}
	if err := manager.ReturnToConfirmation(adminID); !errors.Is(err, ErrDialogNotFound) {
		t.Fatalf("ReturnToConfirmation() error = %v, want %v", err, ErrDialogNotFound)
	}
	if err := manager.CancelDialog(adminID); !errors.Is(err, ErrDialogNotFound) {
		t.Fatalf("CancelDialog() error = %v, want %v", err, ErrDialogNotFound)
	}
}

func TestHomeworkCreationManagerCreateFlow(t *testing.T) {
	manager := NewHomeworkCreationManager()
	const adminID int64 = 200

	manager.Start(adminID)
	if err := manager.UpdateStudentID(adminID, 15); err != nil {
		t.Fatalf("UpdateStudentID() error = %v", err)
	}
	if err := manager.UpdateTitle(adminID, "Unit 1"); err != nil {
		t.Fatalf("UpdateTitle() error = %v", err)
	}
	if err := manager.UpdateDescription(adminID, "Complete exercises"); err != nil {
		t.Fatalf("UpdateDescription() error = %v", err)
	}
	dueAt := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	if err := manager.UpdateDueAt(adminID, &dueAt); err != nil {
		t.Fatalf("UpdateDueAt() error = %v", err)
	}

	state, err := manager.GetState(adminID)
	if err != nil {
		t.Fatalf("GetState() error = %v", err)
	}
	if state.Step != HomeworkStepWaitingConfirm {
		t.Fatalf("step = %q, want %q", state.Step, HomeworkStepWaitingConfirm)
	}
	if state.StudentID != 15 || state.Title != "Unit 1" || state.Description != "Complete exercises" {
		t.Fatalf("unexpected state: %#v", state)
	}

	state, err = manager.BeginCreation(adminID)
	if err != nil {
		t.Fatalf("BeginCreation() error = %v", err)
	}
	if state.Step != HomeworkStepCreating {
		t.Fatalf("step = %q, want %q", state.Step, HomeworkStepCreating)
	}
	if err := manager.ReturnToConfirmation(adminID); err != nil {
		t.Fatalf("ReturnToConfirmation() error = %v", err)
	}
	if err := manager.CancelDialog(adminID); err != nil {
		t.Fatalf("CancelDialog() error = %v", err)
	}
	if _, err := manager.GetState(adminID); !errors.Is(err, ErrDialogNotFound) {
		t.Fatalf("GetState() after cancellation error = %v, want %v", err, ErrDialogNotFound)
	}
}

func TestHomeworkCreationManagerEditFlow(t *testing.T) {
	manager := NewHomeworkCreationManager()
	const adminID int64 = 201

	dueAt := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	homework := domain.Homework{
		ID:          7,
		StudentID:   15,
		Version:     2,
		Title:       "Unit 1",
		Description: "Complete exercises",
		DueAt:       &dueAt,
	}
	manager.StartEdit(adminID, homework)

	if err := manager.StartEditingField(adminID, HomeworkStepWaitingTitle); err != nil {
		t.Fatalf("StartEditingField() error = %v", err)
	}
	if err := manager.UpdateTitle(adminID, "Unit 2"); err != nil {
		t.Fatalf("UpdateTitle() error = %v", err)
	}
	if err := manager.BeginEditConfirmation(adminID); err != nil {
		t.Fatalf("BeginEditConfirmation() error = %v", err)
	}

	state, err := manager.GetState(adminID)
	if err != nil {
		t.Fatalf("GetState() error = %v", err)
	}
	if !state.IsEditing || state.Step != HomeworkStepEditingConfirm {
		t.Fatalf("unexpected edit state: %#v", state)
	}

	state, err = manager.BeginUpdate(adminID)
	if err != nil {
		t.Fatalf("BeginUpdate() error = %v", err)
	}
	if state.Step != HomeworkStepCreating {
		t.Fatalf("step = %q, want %q", state.Step, HomeworkStepCreating)
	}
	if err := manager.ReturnToEditConfirmation(adminID); err != nil {
		t.Fatalf("ReturnToEditConfirmation() error = %v", err)
	}
	manager.FinishCreation(adminID)

	if _, err := manager.GetState(adminID); !errors.Is(err, ErrDialogNotFound) {
		t.Fatalf("GetState() after finish error = %v, want %v", err, ErrDialogNotFound)
	}
}

func TestHomeworkCreationManagerRejectsInvalidTransitions(t *testing.T) {
	manager := NewHomeworkCreationManager()
	const adminID int64 = 202

	manager.Start(adminID)

	if err := manager.UpdateDescription(adminID, "description"); !errors.Is(err, ErrInvalidDialogStep) {
		t.Fatalf("UpdateDescription() from wrong step error = %v, want %v", err, ErrInvalidDialogStep)
	}
	if _, err := manager.BeginCreation(adminID); !errors.Is(err, ErrInvalidDialogStep) {
		t.Fatalf("BeginCreation() from wrong step error = %v, want %v", err, ErrInvalidDialogStep)
	}
	if err := manager.StartEditingField(adminID, HomeworkStepWaitingTitle); !errors.Is(err, ErrNotEditing) {
		t.Fatalf("StartEditingField() outside edit mode error = %v, want %v", err, ErrNotEditing)
	}
}

func TestStudentInviteCreationManager(t *testing.T) {
	manager := NewStudentInviteCreationManager()
	const adminID int64 = 300

	if manager.IsActive(adminID) {
		t.Fatal("new invitation manager must be inactive")
	}

	manager.Start(adminID)
	if !manager.IsActive(adminID) {
		t.Fatal("manager must be active after Start")
	}

	manager.Finish(adminID)
	if manager.IsActive(adminID) {
		t.Fatal("manager must be inactive after Finish")
	}
}

func TestDialogStateStoreExpiresAbandonedState(t *testing.T) {
	store := newDialogStateStore[string]()
	store.start(100, "in progress")

	store.mu.Lock()
	entry := store.states[100]
	entry.lastActivity = time.Now().Add(-dialogStateTTL - time.Second)
	store.states[100] = entry
	store.mu.Unlock()

	if _, err := store.get(100); !errors.Is(err, ErrDialogNotFound) {
		t.Fatalf("get expired dialog error = %v, want %v", err, ErrDialogNotFound)
	}
	if store.active(100) {
		t.Fatal("expired dialog must not remain active")
	}
}
