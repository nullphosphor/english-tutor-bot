package telegram

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	tele "gopkg.in/telebot.v4"
)

func homeworkStatusLabel(status domain.HomeworkStatus) string {
	switch status {
	case "", domain.HomeworkStatusPending:
		return "Not completed"
	case domain.HomeworkStatusSubmitted:
		return "Submitted — awaiting tutor review"
	case domain.HomeworkStatusReviewed:
		return "Reviewed by tutor"
	default:
		return "Unknown status"
	}
}

func homeworkTimestampLabel(cfg config.Config, value *time.Time) string {
	if value == nil { return "" }
	return value.In(cfg.TimeZone).Format("02-01-2006 15:04")
}

func buildStudentHomeworkMessage(
	cfg config.Config,
	homework []domain.Homework,
	backButtonText, backCallback string,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	if len(homework) == 0 {
		menu.Inline(menu.Row(menu.Data(backButtonText, backCallback)))
		return "You don't have any homework yet.", menu
	}

	result := make([]string, 0, len(homework))
	var homeworkRows []tele.Row
	for _, hw := range homework {
		deadlineText := "Not specified"
		if hw.DueAt != nil { deadlineText = hw.DueAt.In(cfg.TimeZone).Format("02-01-2006 15:04") }
		msg := fmt.Sprintf(
			"Title: %s\nDescription: %s\nDeadline: %s\nStatus: %s",
			hw.Title, hw.Description, deadlineText, homeworkStatusLabel(hw.Status),
		)
		if value := homeworkTimestampLabel(cfg, hw.SubmittedAt); value != "" { msg += "\nSubmitted: " + value }
		if value := homeworkTimestampLabel(cfg, hw.ReviewedAt); value != "" { msg += "\nReviewed: " + value }
		result = append(result, msg)

		if hw.Status == "" || hw.Status == domain.HomeworkStatusPending {
			homeworkRows = append(homeworkRows, menu.Row(
				menu.Data("Mark as completed", "homework_submit", strconv.FormatInt(hw.ID, 10), strconv.FormatInt(hw.Version, 10)),
			))
		}
	}
	homeworkRows = append(homeworkRows, menu.Row(menu.Data(backButtonText, backCallback)))
	menu.Inline(homeworkRows...)
	response := []string{"Here are your homework assignments\n"}
	response = append(response, result...)
	return strings.Join(response, "\n\n"), menu
}

func buildAdminStudentHomeworkMessage(
	cfg config.Config,
	homework []domain.Homework,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	backBtn := menu.Data("Back to students", "manage_homework")
	if len(homework) == 0 {
		menu.Inline(menu.Row(backBtn))
		return "This student doesn't have any homework yet.", menu
	}

	result := make([]string, 0, len(homework))
	var homeworkRows []tele.Row
	for _, hw := range homework {
		id := strconv.FormatInt(hw.ID, 10)
		studentID := strconv.FormatInt(hw.StudentID, 10)
		version := strconv.FormatInt(hw.Version, 10)
		deadlineText := "Not specified"
		if hw.DueAt != nil { deadlineText = hw.DueAt.In(cfg.TimeZone).Format("02-01-2006 15:04") }
		msg := fmt.Sprintf(
			"Title: %s\nDescription: %s\nDeadline: %s\nStatus: %s",
			hw.Title, hw.Description, deadlineText, homeworkStatusLabel(hw.Status),
		)
		if value := homeworkTimestampLabel(cfg, hw.SubmittedAt); value != "" { msg += "\nSubmitted: " + value }
		if value := homeworkTimestampLabel(cfg, hw.ReviewedAt); value != "" { msg += "\nReviewed: " + value }
		result = append(result, msg)

		switch hw.Status {
		case "", domain.HomeworkStatusPending:
			homeworkRows = append(homeworkRows, menu.Row(
				menu.Data("Edit", "homework_edit", id, studentID, version),
				menu.Data("Delete", "homework_delete", id, studentID, version),
			))
		case domain.HomeworkStatusSubmitted:
			homeworkRows = append(homeworkRows, menu.Row(
				menu.Data("Confirm review", "homework_review", id, studentID, version),
			))
		}
	}
	homeworkRows = append(homeworkRows, menu.Row(backBtn))
	menu.Inline(homeworkRows...)
	response := []string{"Here are your homework assignments\n"}
	response = append(response, result...)
	return strings.Join(response, "\n\n"), menu
}

func buildAdminHomeworkEditMenu(
	cfg config.Config,
	state HomeworkCreationState,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	editTitleBtn := menu.Data("Change title", "homework_edit_title")
	editDescriptionBtn := menu.Data("Change description", "homework_edit_description")
	editDeadlineBtn := menu.Data("Change deadline", "homework_edit_due")
	reviewChangesBtn := menu.Data("Review changes", "homework_review_changes")
	cancelBtn := menu.Data("Cancel", "homework_cancel")
	menu.Inline(
		menu.Row(editTitleBtn),
		menu.Row(editDescriptionBtn),
		menu.Row(editDeadlineBtn),
		menu.Row(reviewChangesBtn),
		menu.Row(cancelBtn),
	)
	deadlineText := "Not specified"
	if state.DueAt != nil { deadlineText = state.DueAt.In(cfg.TimeZone).Format("02-01-2006 15:04") }
	msg := fmt.Sprintf(
		"Edit homework\n\nTitle: %s\nDescription: %s\nDeadline: %s",
		state.Title, state.Description, deadlineText,
	)
	return msg, menu
}
