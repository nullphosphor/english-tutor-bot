package telegram

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

func hasPendingRegistrationForTelegramID(
	ctx context.Context,
	inviteService *service.StudentInviteService,
	telegramID int64,
) (bool, error) {
	pending, err := inviteService.HasPendingRegistration(ctx, telegramID)
	if err != nil {
		return false, fmt.Errorf("check pending registration: %w", err)
	}
	return pending, nil
}

func (b *Bot) StartHandler(
	ctx context.Context,
	studentService *service.StudentService,
	studentInviteService *service.StudentInviteService,
	adminTelegramID int64,
) {
	b.Handle("/start", func(c tele.Context) error {
		id := c.Sender().ID
		firstName := c.Sender().FirstName
		if firstName == "" {
			firstName = "admin"
		}

		welcomeMsg := fmt.Sprintf(
			"Welcome, %s! Choose an action.",
			firstName,
		)

		if id == adminTelegramID {
			menu := buildAdminMainMenu()
			return c.Send(welcomeMsg, menu)
		}

		student, err := studentService.GetStudentByTelegramID(ctx, id)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				pending, pendingErr := hasPendingRegistrationForTelegramID(ctx, studentInviteService, id)
				if pendingErr != nil {
					return pendingErr
				}
				if pending {
					return c.Send("Your registration request is awaiting tutor approval. You will receive a message when it has been reviewed.")
				}
				payload := c.Message().Payload
				if payload == "" {
					return c.Send("Welcome! It seems you are not registered. Please contact the admin to get an invitation link.")
				}

				studentInvite, errInvite := studentInviteService.RequestRegistration(
					ctx,
					payload,
					id,
				)
				if errInvite != nil {
					if errors.Is(errInvite, domain.ErrRegistrationPending) {
						return c.Send("Your registration request is already awaiting tutor approval.")
					}
					if errors.Is(errInvite, domain.ErrInviteUnavailable) {
						pending, pendingErr := hasPendingRegistrationForTelegramID(ctx, studentInviteService, id)
						if pendingErr != nil {
							return pendingErr
						}
						if pending {
							return c.Send("Your registration request is already awaiting tutor approval.")
						}
						return c.Send("Link invite unavailable. Please contact the admin to get an invitation link.")
					}
					return fmt.Errorf("request registration: %w", errInvite)
				}

				studentInviteString := strconv.FormatInt(studentInvite.ID, 10)

				menu := &tele.ReplyMarkup{}

				approveBtn := menu.Data("Approve", "student_invite_approve", studentInviteString)
				rejectBtn := menu.Data("Reject", "student_invite_reject", studentInviteString)

				menu.Inline(
					menu.Row(approveBtn, rejectBtn),
				)

				if _, errSend := b.Send(tele.ChatID(adminTelegramID), "New student registration request:\n\n"+
					fmt.Sprintf("Telegram ID: %d\nInvite ID: %d\nName: %s\nUsername: @%s",
						id, studentInvite.ID, studentInvite.StudentName, c.Sender().Username), menu); errSend != nil {
					return fmt.Errorf("cannot send info about student: %w", errSend)
				}

				return c.Send("The registration application has been successfully submitted and is awaiting approval.")
			}

			return fmt.Errorf("get student by telegram id: %w", err)
		}

		if !student.IsActive {
			return c.Send("Your account is inactive. Please contact the admin for assistance.")
		}

		menu := &tele.ReplyMarkup{}

		lessonBtn := menu.Data("My lessons", "my_lesson")
		homeworkBtn := menu.Data("My homework", "my_homework")
		progressBtn := menu.Data("My progress", "my_progress")
		menu.Inline(
			menu.Row(lessonBtn, homeworkBtn),
			menu.Row(progressBtn),
		)

		message := fmt.Sprintf(
			"Hello, %s. Choose an action",
			student.Name,
		)

		return c.Send(message, menu)
	})
}

func buildAdminMainMenu() *tele.ReplyMarkup {
	menu := &tele.ReplyMarkup{}

	createLessonBtn := menu.Data("Create lesson", "create_lesson")
	createHomeworkBtn := menu.Data("Create homework", "create_homework")
	studentsBtn := menu.Data("Students", "students_list")
	inactiveStudentsBtn := menu.Data("Inactive students", "inactive_students_list")
	addStudentBtn := menu.Data("Add student", "add_student")
	todayLessonsBtn := menu.Data("Today's lessons", "today_lessons")
	weekLessonsBtn := menu.Data("Upcoming week", "week_lessons")
	manageHomeworkBtn := menu.Data("Manage homework", "manage_homework")
	pendingInvitesBtn := menu.Data("Pending registrations", "pending_invites")
	statsBtn := menu.Data("Tutor statistics", "tutor_stats")
	menu.Inline(
		menu.Row(createLessonBtn, createHomeworkBtn),
		menu.Row(studentsBtn, inactiveStudentsBtn),
		menu.Row(addStudentBtn, todayLessonsBtn),
		menu.Row(weekLessonsBtn),
		menu.Row(manageHomeworkBtn, pendingInvitesBtn),
		menu.Row(statsBtn),
	)

	return menu
}
