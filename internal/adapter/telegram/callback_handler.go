package telegram

import (
	"context"
	"fmt"
	"strings"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

func (b *Bot) CallbackHandler(
	ctx context.Context,
	lessonCreationManager *LessonCreationManager,
	lessonService *service.LessonService,
	studentService *service.StudentService,
	studentInviteService *service.StudentInviteService,
	inviteManager *StudentInviteCreationManager,
	homeworkCreationManager *HomeworkCreationManager,
	homeworkService *service.HomeworkService,
	cfg config.Config,
	adminTelegramID int64,
) {
	b.Handle(tele.OnCallback, func(c tele.Context) error {
		callbackPayload := ""
		callbackPayload2 := ""
		callbackPayload3 := ""
		args := c.Args()

		if len(args) < 1 {
			return c.Send("cannot get args")
		}
		if len(args) >= 2 {
			callbackPayload = args[1]
		}
		if len(args) >= 3 {
			callbackPayload2 = args[2]
		}
		if len(args) >= 4 {
			callbackPayload3 = args[3]
		}

		args[0] = strings.TrimPrefix(args[0], "\f")
		args[0] = strings.TrimSpace(args[0])
		button := args[0]

		if err := c.Respond(); err != nil {
			return fmt.Errorf("respond to callback: %w", err)
		}

		id := c.Callback().Sender.ID
		if id == adminTelegramID {
			return b.handleAdminCallback(
				ctx, c, lessonCreationManager, lessonService, studentService,
				studentInviteService, inviteManager, homeworkCreationManager,
				homeworkService, cfg, adminTelegramID,
				button, callbackPayload, callbackPayload2, callbackPayload3,
			)
		}
		return b.handleStudentCallback(
			ctx, c, lessonCreationManager, lessonService, studentService,
			studentInviteService, inviteManager, homeworkCreationManager,
			homeworkService, cfg, adminTelegramID,
			button, callbackPayload, callbackPayload2, callbackPayload3,
		)
	})
}
