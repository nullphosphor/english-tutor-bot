package telegram

import "time"

type LessonCreationStep string

const (
	LessonStepWaitingStudentID LessonCreationStep = "waiting_student_id"
	LessonStepWaitingDate      LessonCreationStep = "waiting_date"
	LessonStepWaitingPlatform  LessonCreationStep = "waiting_platform"
	LessonStepWaitingURL       LessonCreationStep = "waiting_url"
	LessonStepWaitingConfirm   LessonCreationStep = "waiting_confirm"
	LessonStepCreating         LessonCreationStep = "creating"
)

type LessonCreationState struct {
	Step      LessonCreationStep
	StudentID int64
	Date      time.Time
	Platform  string
	URL       string
}

type LessonCreationManager struct {
	dialogs *dialogStore[LessonCreationState]
}

func NewLessonCreationManager() *LessonCreationManager {
	return &LessonCreationManager{dialogs: newDialogStore[LessonCreationState]()}
}

func (m *LessonCreationManager) Start(adminTelegramID int64) {
	m.dialogs.Start(adminTelegramID, LessonCreationState{Step: LessonStepWaitingStudentID})
}

func (m *LessonCreationManager) GetState(adminTelegramID int64) (LessonCreationState, error) {
	return m.dialogs.Get(adminTelegramID)
}

func (m *LessonCreationManager) UpdateState(adminTelegramID, studentID int64, nextStep LessonCreationStep) error {
	return m.dialogs.Update(adminTelegramID, func(state LessonCreationState) (LessonCreationState, error) {
		if state.Step != LessonStepWaitingStudentID {
			return state, ErrInvalidDialogStep
		}
		state.StudentID, state.Step = studentID, nextStep
		return state, nil
	})
}

func (m *LessonCreationManager) UpdateDate(adminTelegramID int64, date time.Time, nextStep LessonCreationStep) error {
	return m.dialogs.Update(adminTelegramID, func(state LessonCreationState) (LessonCreationState, error) {
		if state.Step != LessonStepWaitingDate {
			return state, ErrInvalidDialogStep
		}
		state.Date, state.Step = date, nextStep
		return state, nil
	})
}

func (m *LessonCreationManager) UpdatePlatform(adminTelegramID int64, platform string, nextStep LessonCreationStep) error {
	return m.dialogs.Update(adminTelegramID, func(state LessonCreationState) (LessonCreationState, error) {
		if state.Step != LessonStepWaitingPlatform {
			return state, ErrInvalidDialogStep
		}
		state.Platform, state.Step = platform, nextStep
		return state, nil
	})
}

func (m *LessonCreationManager) UpdateURL(adminTelegramID int64, url string, nextStep LessonCreationStep) error {
	return m.dialogs.Update(adminTelegramID, func(state LessonCreationState) (LessonCreationState, error) {
		if state.Step != LessonStepWaitingURL {
			return state, ErrInvalidDialogStep
		}
		state.URL, state.Step = url, nextStep
		return state, nil
	})
}

func (m *LessonCreationManager) LessonFinish(adminTelegramID int64) {
	m.dialogs.Delete(adminTelegramID)
}

func (m *LessonCreationManager) BeginCreation(adminTelegramID int64) (LessonCreationState, error) {
	var result LessonCreationState
	err := m.dialogs.Update(adminTelegramID, func(state LessonCreationState) (LessonCreationState, error) {
		if state.Step != LessonStepWaitingConfirm {
			return state, ErrInvalidDialogStep
		}
		state.Step = LessonStepCreating
		result = state
		return state, nil
	})
	return result, err
}

func (m *LessonCreationManager) ReturnToConfirmation(adminTelegramID int64) error {
	return m.dialogs.Update(adminTelegramID, func(state LessonCreationState) (LessonCreationState, error) {
		if state.Step != LessonStepCreating {
			return state, ErrInvalidDialogStep
		}
		state.Step = LessonStepWaitingConfirm
		return state, nil
	})
}

func (m *LessonCreationManager) CancelDialog(adminTelegramID int64) error {
	return m.dialogs.DeleteIf(adminTelegramID, func(state LessonCreationState) error {
		if state.Step == LessonStepCreating {
			return ErrInvalidDialogStep
		}
		return nil
	})
}
