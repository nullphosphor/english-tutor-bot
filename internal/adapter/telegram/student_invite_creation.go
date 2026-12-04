package telegram

type StudentInviteCreationManager struct {
	dialogs *dialogStore[struct{}]
}

func NewStudentInviteCreationManager() *StudentInviteCreationManager {
	return &StudentInviteCreationManager{dialogs: newDialogStore[struct{}]()}
}

func (m *StudentInviteCreationManager) Start(adminTelegramID int64) {
	m.dialogs.Start(adminTelegramID, struct{}{})
}

func (m *StudentInviteCreationManager) IsActive(adminTelegramID int64) bool {
	return m.dialogs.IsActive(adminTelegramID)
}

func (m *StudentInviteCreationManager) Finish(adminTelegramID int64) {
	m.dialogs.Delete(adminTelegramID)
}
