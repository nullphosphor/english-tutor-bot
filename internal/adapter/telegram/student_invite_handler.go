package telegram

import (
	"context"
	"errors"
	"fmt"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

func (b *Bot) createStudentInviteLink(
	ctx context.Context,
	inviteService *service.StudentInviteService,
	studentName string,
) (string, error) {
	_, token, err := inviteService.CreateInvite(ctx, domain.StudentInvite{StudentName: studentName})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("https://t.me/%s?start=%s", b.Me.Username, token), nil
}

func inviteCreationErrorMessage(err error) string {
	switch {
	case errors.Is(err, domain.ErrInvalidArgument):
		return "Invalid student name."
	case errors.Is(err, domain.ErrAlreadyExists):
		return "Can't create a unique link. Please try again."
	default:
		return ""
	}
}

func (b *Bot) CreateInviteHandler(
	ctx context.Context,
	studentInviteService *service.StudentInviteService,
	adminTelegramID int64,
) {
	b.Handle("/create_invite", func(c tele.Context) error {
		if c.Sender().ID != adminTelegramID {
			return c.Send("You aren't authorized to use this command.")
		}

		payload := c.Message().Payload
		if payload == "" {
			return c.Send("Empty student name.")
		}

		link, err := b.createStudentInviteLink(ctx, studentInviteService, payload)
		if err != nil {
			if message := inviteCreationErrorMessage(err); message != "" {
				return c.Send(message)
			}
			return fmt.Errorf("create invite: %w", err)
		}
		return c.Send(link)
	})
}
