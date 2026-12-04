package telegram

type StudentInviteCreationManager struct {
	states dialogStateStore[struct{}]
}

func NewStudentInviteCreationManager() *StudentInviteCreationManager {
	return &StudentInviteCreationManager{states: newDialogStateStore[struct{}]()}
}

func (si *StudentInviteCreationManager) Start(adminTelegramID int64) {
	si.states.start(adminTelegramID, struct{}{})
}

func (si *StudentInviteCreationManager) IsActive(adminTelegramID int64) bool {
	return si.states.active(adminTelegramID)
}

func (si *StudentInviteCreationManager) Finish(adminTelegramID int64) {
	si.states.finish(adminTelegramID)
}
