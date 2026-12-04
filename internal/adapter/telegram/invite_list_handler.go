package telegram

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	tele "gopkg.in/telebot.v4"
)

func buildPendingInvitesMessage(
	invites []domain.StudentInvite,
	cfg config.Config,
) (string, *tele.ReplyMarkup) {
	return buildPendingInvitesMessageAtPage(invites, cfg, 0)
}

func buildPendingInvitesMessageAtPage(
	invites []domain.StudentInvite,
	cfg config.Config,
	page int,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	if len(invites) == 0 {
		menu.Inline(menu.Row(menu.Data("Back to main menu", "main_menu")))
		return "There are no pending registration requests.", menu
	}

	start, end, page := studentPageBounds(len(invites), page, studentListPageSize)
	pageCount := (len(invites) + studentListPageSize - 1) / studentListPageSize
	rows := make([]tele.Row, 0, end-start+2)
	messages := make([]string, 0, end-start)

	for _, invite := range invites[start:end] {
		requesterID := int64(0)
		if invite.RequesterTelegramID != nil {
			requesterID = *invite.RequesterTelegramID
		}
		requestedAt := "Unknown"
		if invite.RequestedAt != nil {
			requestedAt = invite.RequestedAt.In(cfg.TimeZone).Format("02-01-2006 15:04")
		}
		messages = append(messages, fmt.Sprintf(
			"Request ID: %d\nStudent name: %s\nTelegram ID: %d\nRequested: %s",
			invite.ID,
			invite.StudentName,
			requesterID,
			requestedAt,
		))
		id := strconv.FormatInt(invite.ID, 10)
		rows = append(rows, menu.Row(
			menu.Data("Approve", "student_invite_approve", id),
			menu.Data("Reject", "student_invite_reject", id),
		))
	}
	rows = append(rows, addStudentPageNavigation(menu, page, pageCount, "pending_invites_page")...)
	rows = append(rows, menu.Row(menu.Data("Back to main menu", "main_menu")))
	menu.Inline(rows...)

	return fmt.Sprintf(
		"Pending registration requests (page %d/%d)\n\n%s",
		page+1,
		pageCount,
		strings.Join(messages, "\n\n"),
	), menu
}
