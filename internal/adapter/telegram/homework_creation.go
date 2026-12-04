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

	HomeworkID int64
	Version    int64
	IsEditing  bool
}

type HomeworkCreationManager struct {
	dialogs *dialogStore[HomeworkCreationState]
}

func NewHomeworkCreationManager() *HomeworkCreationManager {
	return &HomeworkCreationManager{dialogs: newDialogStore[HomeworkCreationState]()}
}

func (m *HomeworkCreationManager) Start(adminTelegramID int64) {
	m.dialogs.Start(adminTelegramID, HomeworkCreationState{Step: HomeworkStepWaitingStudentID})
}

func (m *HomeworkCreationManager) GetState(adminTelegramID int64) (HomeworkCreationState, error) {
	return m.dialogs.Get(adminTelegramID)
}

func (m *HomeworkCreationManager) UpdateStudentID(adminTelegramID, studentID int64) error {
	return m.dialogs.Update(adminTelegramID, func(state HomeworkCreationState) (HomeworkCreationState, error) {
		if state.Step != HomeworkStepWaitingStudentID {
			return state, ErrInvalidDialogStep
		}
		state.StudentID, state.Step = studentID, HomeworkStepWaitingTitle
		return state, nil
	})
}

func (m *HomeworkCreationManager) UpdateTitle(adminTelegramID int64, title string) error {
	return m.dialogs.Update(adminTelegramID, func(state HomeworkCreationState) (HomeworkCreationState, error) {
		if state.Step != HomeworkStepWaitingTitle {
			return state, ErrInvalidDialogStep
		}
		state.Title = title
		if state.IsEditing {
			state.Step = HomeworkStepEditingMenu
		} else {
			state.Step = HomeworkStepWaitingDescription
		}
		return state, nil
	})
}

func (m *HomeworkCreationManager) UpdateDescription(adminTelegramID int64, description string) error {
	return m.dialogs.Update(adminTelegramID, func(state HomeworkCreationState) (HomeworkCreationState, error) {
		if state.Step != HomeworkStepWaitingDescription {
			return state, ErrInvalidDialogStep
		}
		state.Description = description
		if state.IsEditing {
			state.Step = HomeworkStepEditingMenu
		} else {
			state.Step = HomeworkStepWaitingDue
		}
		return state, nil
	})
}

func (m *HomeworkCreationManager) UpdateDueAt(adminTelegramID int64, dueAt *time.Time) error {
	return m.dialogs.Update(adminTelegramID, func(state HomeworkCreationState) (HomeworkCreationState, error) {
		if state.Step != HomeworkStepWaitingDue {
			return state, ErrInvalidDialogStep
		}
		state.DueAt = dueAt
		if state.IsEditing {
			state.Step = HomeworkStepEditingMenu
		} else {
			state.Step = HomeworkStepWaitingConfirm
		}
		return state, nil
	})
}

func (m *HomeworkCreationManager) BeginCreation(adminTelegramID int64) (HomeworkCreationState, error) {
	return m.begin(adminTelegramID, false)
}

func (m *HomeworkCreationManager) BeginUpdate(adminTelegramID int64) (HomeworkCreationState, error) {
	return m.begin(adminTelegramID, true)
}

func (m *HomeworkCreationManager) begin(adminTelegramID int64, editing bool) (HomeworkCreationState, error) {
	var result HomeworkCreationState
	err := m.dialogs.Update(adminTelegramID, func(state HomeworkCreationState) (HomeworkCreationState, error) {
		if state.IsEditing != editing {
			if editing {
				return state, ErrNotEditing
			}
			return state, ErrInvalidDialogStep
		}
		expected := HomeworkStepWaitingConfirm
		if editing {
			expected = HomeworkStepEditingConfirm
		}
		if state.Step != expected {
			return state, ErrInvalidDialogStep
		}
		state.Step = HomeworkStepCreating
		result = state
		return state, nil
	})
	return result, err
}

func (m *HomeworkCreationManager) ReturnToEditConfirmation(adminTelegramID int64) error {
	return m.dialogs.Update(adminTelegramID, func(state HomeworkCreationState) (HomeworkCreationState, error) {
		if !state.IsEditing {
			return state, ErrInvalidDialogStep
		}
		if state.Step != HomeworkStepCreating {
			return state, ErrInvalidDialogStep
		}
		state.Step = HomeworkStepEditingConfirm
		return state, nil
	})
}

func (m *HomeworkCreationManager) ReturnToConfirmation(adminTelegramID int64) error {
	return m.dialogs.Update(adminTelegramID, func(state HomeworkCreationState) (HomeworkCreationState, error) {
		if state.Step != HomeworkStepCreating {
			return state, ErrInvalidDialogStep
		}
		state.Step = HomeworkStepWaitingConfirm
		return state, nil
	})
}

func (m *HomeworkCreationManager) CancelDialog(adminTelegramID int64) error {
	return m.dialogs.DeleteIf(adminTelegramID, func(state HomeworkCreationState) error {
		if state.Step == HomeworkStepCreating {
			return ErrInvalidDialogStep
		}
		return nil
	})
}

func (m *HomeworkCreationManager) FinishCreation(adminTelegramID int64) {
	m.dialogs.Delete(adminTelegramID)
}

func (m *HomeworkCreationManager) StartEdit(adminTelegramID int64, homework domain.Homework) {
	m.dialogs.Start(adminTelegramID, HomeworkCreationState{
		HomeworkID: homework.ID,
		StudentID: homework.StudentID,
		Version: homework.Version,
		Title: homework.Title,
		Description: homework.Description,
		DueAt: homework.DueAt,
		IsEditing: true,
		Step: HomeworkStepEditingMenu,
	})
}

func (m *HomeworkCreationManager) StartEditingField(adminTelegramID int64, targetStep HomeworkCreationStep) error {
	return m.dialogs.Update(adminTelegramID, func(state HomeworkCreationState) (HomeworkCreationState, error) {
		if !state.IsEditing {
			return state, ErrNotEditing
		}
		if state.Step != HomeworkStepEditingMenu {
			return state, ErrInvalidDialogStep
		}
		switch targetStep {
		case HomeworkStepWaitingTitle, HomeworkStepWaitingDescription, HomeworkStepWaitingDue:
			state.Step = targetStep
		default:
			return state, ErrInvalidDialogStep
		}
		return state, nil
	})
}

func (m *HomeworkCreationManager) BeginEditConfirmation(adminTelegramID int64) error {
	return m.dialogs.Update(adminTelegramID, func(state HomeworkCreationState) (HomeworkCreationState, error) {
		if !state.IsEditing {
			return state, ErrNotEditing
		}
		if state.Step != HomeworkStepEditingMenu {
			return state, ErrInvalidDialogStep
		}
		state.Step = HomeworkStepEditingConfirm
		return state, nil
	})
}
