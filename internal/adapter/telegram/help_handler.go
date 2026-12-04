package telegram

import (
	"context"
	"errors"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

func (b *Bot) HelpHandler(
	ctx context.Context,
	studentService *service.StudentService,
	adminTelegramID int64,
) {
	b.Handle("/help", func(c tele.Context) error {
		if c.Sender().ID == adminTelegramID {
			return c.Send(
				" Tutor commands\n\n"+
					"/create_lesson — schedule a lesson\n"+
					"/create_homework — assign homework\n"+
					"/create_invite <student name> — invite a student\n"+
					"/today — today's schedule\n"+
					"/week — next 7 days\n"+
					"/reschedule_lesson <ID> <DD-MM-YYYY HH:MM> — move a lesson\n"+
					"/rename_student <ID> <new name> — rename a student\n"+
					"/stats — view tutor statistics\n"+
					"/review_homework <ID> <feedback> — review a submitted assignment with written feedback\n"+
					"/cancel — cancel an active creation dialog\n\n"+
					"Use the inline menu for student management, homework review, and registration requests.",
			)
		}

		student, err := studentService.GetStudentByTelegramID(ctx, c.Sender().ID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return c.Send("You are not registered. Ask your tutor for an invitation link.")
			}
			return err
		}
		if !student.IsActive {
			return c.Send("Your account is inactive. Please contact your tutor.")
		}
		return c.Send(
			"Student commands\n\n"+
				"/start — open your student menu\n"+
				"/submit_homework <homework ID> <answer> — submit a written homework answer\n\n"+
				"Use the inline menu to view upcoming lessons, homework, and My progress.",
		)
	})
}
