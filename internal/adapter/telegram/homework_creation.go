package telegram

import (
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
)

type HomeworkCreationStep string

const (
	HomeworkStepWaitingStudentID   HomeworkCreationStep = "waiting_student_id"
	HomeworkStepWaitingTitle       HomeworkCreationStep = "waiting_title"
	HomeworkStepWaitingDescription HomeworkCreationStep = "waiting_description"
	HomeworkStepWaitingDue         HomeworkCreationStep = "waiting_due"
	HomeworkStepWaitingConfirm     HomeworkCreationStep = "waiting_confirm"
	HomeworkStepCreating           HomeworkCreationStep = "creating"
	HomeworkStepEditingMenu        HomeworkCreationStep = "editing_menu"
	HomeworkStepEditingConfirm     HomeworkCreationStep = "editing_confirm"
)

type HomeworkCreationState struct {
	Step        HomeworkCreationStep
	StudentID   int64
	Title       string
	Description string
	DueAt       *time.Time
	HomeworkID  int64
	Version     int64
	IsEditing   bool
}

type HomeworkCreationManager struct {
	states dialogStateStore[HomeworkCreationState]
}

func NewHomeworkCreationManager() *HomeworkCreationManager {
	return &HomeworkCreationManager{states: newDialogStateStore[HomeworkCreationState]()}
}

func (w *HomeworkCreationManager) Start(adminTelegramID int64) {
	w.states.start(adminTelegramID, HomeworkCreationState{Step: HomeworkStepWaitingStudentID})
}

func (w *HomeworkCreationManager) GetState(adminTelegramID int64) (HomeworkCreationState, error) {
	return w.states.get(adminTelegramID)
}

func (w *HomeworkCreationManager) UpdateStudentID(adminTelegramID, studentID int64) error {
	_, err := w.states.update(adminTelegramID, func(state *HomeworkCreationState) error {
		if state.Step != HomeworkStepWaitingStudentID {
			return ErrInvalidDialogStep
		}
		state.StudentID = studentID
		state.Step = HomeworkStepWaitingTitle
		return nil
	})
	return err
}

func (w *HomeworkCreationManager) UpdateTitle(adminTelegramID int64, title string) error {
	_, err := w.states.update(adminTelegramID, func(state *HomeworkCreationState) error {
		if state.Step != HomeworkStepWaitingTitle {
			return ErrInvalidDialogStep
		}
		state.Title = title
		if state.IsEditing {
			state.Step = HomeworkStepEditingMenu
		} else {
			state.Step = HomeworkStepWaitingDescription
		}
		return nil
	})
	return err
}

func (w *HomeworkCreationManager) UpdateDescription(adminTelegramID int64, description string) error {
	_, err := w.states.update(adminTelegramID, func(state *HomeworkCreationState) error {
		if state.Step != HomeworkStepWaitingDescription {
			return ErrInvalidDialogStep
		}
		state.Description = description
		if state.IsEditing {
			state.Step = HomeworkStepEditingMenu
		} else {
			state.Step = HomeworkStepWaitingDue
		}
		return nil
	})
	return err
}

func (w *HomeworkCreationManager) UpdateDueAt(adminTelegramID int64, dueAt *time.Time) error {
	_, err := w.states.update(adminTelegramID, func(state *HomeworkCreationState) error {
		if state.Step != HomeworkStepWaitingDue {
			return ErrInvalidDialogStep
		}
		state.DueAt = dueAt
		if state.IsEditing {
			state.Step = HomeworkStepEditingMenu
		} else {
			state.Step = HomeworkStepWaitingConfirm
		}
		return nil
	})
	return err
}

func (w *HomeworkCreationManager) BeginCreation(adminTelegramID int64) (HomeworkCreationState, error) {
	return w.states.update(adminTelegramID, func(state *HomeworkCreationState) error {
		if state.IsEditing || state.Step != HomeworkStepWaitingConfirm {
			return ErrInvalidDialogStep
		}
		state.Step = HomeworkStepCreating
		return nil
	})
}

func (w *HomeworkCreationManager) BeginUpdate(adminTelegramID int64) (HomeworkCreationState, error) {
	return w.states.update(adminTelegramID, func(state *HomeworkCreationState) error {
		if !state.IsEditing || state.Step != HomeworkStepEditingConfirm {
			return ErrInvalidDialogStep
		}
		state.Step = HomeworkStepCreating
		return nil
	})
}

func (w *HomeworkCreationManager) ReturnToEditConfirmation(adminTelegramID int64) error {
	_, err := w.states.update(adminTelegramID, func(state *HomeworkCreationState) error {
		if !state.IsEditing || state.Step != HomeworkStepCreating {
			return ErrInvalidDialogStep
		}
		state.Step = HomeworkStepEditingConfirm
		return nil
	})
	return err
}

func (w *HomeworkCreationManager) ReturnToConfirmation(adminTelegramID int64) error {
	_, err := w.states.update(adminTelegramID, func(state *HomeworkCreationState) error {
		if state.Step != HomeworkStepCreating {
			return ErrInvalidDialogStep
		}
		state.Step = HomeworkStepWaitingConfirm
		return nil
	})
	return err
}

func (w *HomeworkCreationManager) CancelDialog(adminTelegramID int64) error {
	return w.states.cancel(adminTelegramID, func(state HomeworkCreationState) bool {
		return state.Step != HomeworkStepCreating
	})
}

func (w *HomeworkCreationManager) FinishCreation(adminTelegramID int64) {
	w.states.finish(adminTelegramID)
}

func (w *HomeworkCreationManager) StartEdit(adminTelegramID int64, homework domain.Homework) {
	w.states.start(adminTelegramID, HomeworkCreationState{
		HomeworkID:  homework.ID,
		StudentID:   homework.StudentID,
		Version:     homework.Version,
		Title:       homework.Title,
		Description: homework.Description,
		DueAt:       homework.DueAt,
		IsEditing:   true,
		Step:        HomeworkStepEditingMenu,
	})
}

func (w *HomeworkCreationManager) StartEditingField(
	adminTelegramID int64,
	targetStep HomeworkCreationStep,
) error {
	_, err := w.states.update(adminTelegramID, func(state *HomeworkCreationState) error {
		if !state.IsEditing {
			return ErrNotEditing
		}
		if state.Step != HomeworkStepEditingMenu {
			return ErrInvalidDialogStep
		}
		switch targetStep {
		case HomeworkStepWaitingTitle, HomeworkStepWaitingDescription, HomeworkStepWaitingDue:
			state.Step = targetStep
		default:
			return ErrInvalidDialogStep
		}
		return nil
	})
	return err
}

func (w *HomeworkCreationManager) BeginEditConfirmation(adminTelegramID int64) error {
	_, err := w.states.update(adminTelegramID, func(state *HomeworkCreationState) error {
		if !state.IsEditing {
			return ErrNotEditing
		}
		if state.Step != HomeworkStepEditingMenu {
			return ErrInvalidDialogStep
		}
		state.Step = HomeworkStepEditingConfirm
		return nil
	})
	return err
}
