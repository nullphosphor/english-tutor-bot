package telegram

import (
	"errors"
	"fmt"

	tele "gopkg.in/telebot.v4"
)

func (b *Bot) CancelDialogHandler(
	lessonManager *LessonCreationManager,
	homeworkManager *HomeworkCreationManager,
	inviteManager *StudentInviteCreationManager,
	adminTelegramID int64,
) {
	b.Handle("/cancel", func(c tele.Context) error {
		if c.Sender().ID != adminTelegramID {
			return c.Send("You aren't authorized to use this command.")
		}

		if _, err := lessonManager.GetState(adminTelegramID); err == nil {
			if err := lessonManager.CancelDialog(adminTelegramID); err != nil {
				if errors.Is(err, ErrInvalidDialogStep) {
					return c.Send("The lesson is already being created and cannot be cancelled.")
				}
				return fmt.Errorf("cancel lesson dialog: %w", err)
			}
			return c.Send("Lesson creation was cancelled.")
		} else if !errors.Is(err, ErrDialogNotFound) {
			return fmt.Errorf("get lesson dialog: %w", err)
		}

		if _, err := homeworkManager.GetState(adminTelegramID); err == nil {
			if err := homeworkManager.CancelDialog(adminTelegramID); err != nil {
				if errors.Is(err, ErrInvalidDialogStep) {
					return c.Send("The homework operation is already being processed and cannot be cancelled.")
				}
				return fmt.Errorf("cancel homework dialog: %w", err)
			}
			return c.Send("The homework operation was cancelled.")
		} else if !errors.Is(err, ErrDialogNotFound) {
			return fmt.Errorf("get homework dialog: %w", err)
		}

		if inviteManager.IsActive(adminTelegramID) {
			inviteManager.Finish(adminTelegramID)
			return c.Send("Student invitation creation was cancelled.")
		}

		return c.Send("There is no active operation to cancel.")
	})
}
