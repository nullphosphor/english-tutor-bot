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
	states dialogStateStore[LessonCreationState]
}

func NewLessonCreationManager() *LessonCreationManager {
	return &LessonCreationManager{states: newDialogStateStore[LessonCreationState]()}
}

func (l *LessonCreationManager) Start(adminTelegramID int64) {
	l.states.start(adminTelegramID, LessonCreationState{Step: LessonStepWaitingStudentID})
}

func (l *LessonCreationManager) GetState(adminTelegramID int64) (LessonCreationState, error) {
	return l.states.get(adminTelegramID)
}

func (l *LessonCreationManager) UpdateState(
	adminTelegramID, studentID int64,
	nextStep LessonCreationStep,
) error {
	_, err := l.states.update(adminTelegramID, func(state *LessonCreationState) error {
		if state.Step != LessonStepWaitingStudentID {
			return ErrInvalidDialogStep
		}
		state.StudentID = studentID
		state.Step = nextStep
		return nil
	})
	return err
}

func (l *LessonCreationManager) UpdateDate(
	adminTelegramID int64,
	date time.Time,
	nextStep LessonCreationStep,
) error {
	_, err := l.states.update(adminTelegramID, func(state *LessonCreationState) error {
		if state.Step != LessonStepWaitingDate {
			return ErrInvalidDialogStep
		}
		state.Date = date
		state.Step = nextStep
		return nil
	})
	return err
}

func (l *LessonCreationManager) UpdatePlatform(
	adminTelegramID int64,
	platform string,
	nextStep LessonCreationStep,
) error {
	_, err := l.states.update(adminTelegramID, func(state *LessonCreationState) error {
		if state.Step != LessonStepWaitingPlatform {
			return ErrInvalidDialogStep
		}
		state.Platform = platform
		state.Step = nextStep
		return nil
	})
	return err
}

func (l *LessonCreationManager) UpdateURL(
	adminTelegramID int64,
	url string,
	nextStep LessonCreationStep,
) error {
	_, err := l.states.update(adminTelegramID, func(state *LessonCreationState) error {
		if state.Step != LessonStepWaitingURL {
			return ErrInvalidDialogStep
		}
		state.URL = url
		state.Step = nextStep
		return nil
	})
	return err
}

func (l *LessonCreationManager) LessonFinish(adminTelegramID int64) {
	l.states.finish(adminTelegramID)
}

func (l *LessonCreationManager) BeginCreation(adminTelegramID int64) (LessonCreationState, error) {
	return l.states.update(adminTelegramID, func(state *LessonCreationState) error {
		if state.Step != LessonStepWaitingConfirm {
			return ErrInvalidDialogStep
		}
		state.Step = LessonStepCreating
		return nil
	})
}

func (l *LessonCreationManager) ReturnToConfirmation(adminTelegramID int64) error {
	_, err := l.states.update(adminTelegramID, func(state *LessonCreationState) error {
		if state.Step != LessonStepCreating {
			return ErrInvalidDialogStep
		}
		state.Step = LessonStepWaitingConfirm
		return nil
	})
	return err
}

func (l *LessonCreationManager) CancelDialog(adminTelegramID int64) error {
	return l.states.cancel(adminTelegramID, func(state LessonCreationState) bool {
		return state.Step != LessonStepCreating
	})
}
