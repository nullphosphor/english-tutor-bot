package telegram

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	tele "gopkg.in/telebot.v4"
)

const homeworkPageMessageLimit = 3800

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
	if value == nil {
		return ""
	}
	return value.In(cfg.TimeZone).Format("02-01-2006 15:04")
}

func formatHomeworkDetails(cfg config.Config, homework domain.Homework) string {
	deadline := "Not specified"
	if homework.DueAt != nil {
		deadline = homework.DueAt.In(cfg.TimeZone).Format("02-01-2006 15:04")
	}

	message := fmt.Sprintf(
		"Title: %s\nDescription: %s\nDeadline: %s\nStatus: %s",
		homework.Title,
		homework.Description,
		deadline,
		homeworkStatusLabel(homework.Status),
	)
	if submitted := homeworkTimestampLabel(cfg, homework.SubmittedAt); submitted != "" {
		message += "\nSubmitted: " + submitted
	}
	if reviewed := homeworkTimestampLabel(cfg, homework.ReviewedAt); reviewed != "" {
		message += "\nReviewed: " + reviewed
	}
	return message
}

func telegramTextLength(message string) int {
	return len(utf16.Encode([]rune(message)))
}

func splitHomeworkPages(cfg config.Config, homeworks []domain.Homework) [][]domain.Homework {
	if len(homeworks) == 0 {
		return [][]domain.Homework{{}}
	}

	const heading = "Here are your homework assignments\n\n"
	pages := make([][]domain.Homework, 0, 1)
	current := make([]domain.Homework, 0)
	currentLength := telegramTextLength(heading)

	for _, homework := range homeworks {
		details := formatHomeworkDetails(cfg, homework)
		additionalLength := telegramTextLength(details) + 2
		if len(current) > 0 && currentLength+additionalLength > homeworkPageMessageLimit {
			pages = append(pages, current)
			current = make([]domain.Homework, 0)
			currentLength = telegramTextLength(heading)
		}

		current = append(current, homework)
		currentLength += additionalLength
	}

	return append(pages, current)
}

func buildHomeworkMessage(
	cfg config.Config,
	homeworks []domain.Homework,
	page int,
	adminView bool,
	backButtonText, backCallback string,
) (string, *tele.ReplyMarkup) {
	pages := splitHomeworkPages(cfg, homeworks)
	if page < 1 {
		page = 1
	}
	if page > len(pages) {
		page = len(pages)
	}
	items := pages[page-1]

	menu := &tele.ReplyMarkup{}
	if len(homeworks) == 0 {
		menu.Inline(menu.Row(menu.Data(backButtonText, backCallback)))
		if adminView {
			return "This student doesn't have any homework yet.", menu
		}
		return "You don't have any homework yet.", menu
	}

	heading := "Here are your homework assignments"
	if len(pages) > 1 {
		heading = fmt.Sprintf("%s (page %d of %d)", heading, page, len(pages))
	}

	sections := make([]string, 0, len(items)+1)
	sections = append(sections, heading)
	rows := make([]tele.Row, 0, len(items)+2)
	for _, homework := range items {
		sections = append(sections, formatHomeworkDetails(cfg, homework))
		id := strconv.FormatInt(homework.ID, 10)

		if adminView {
			studentID := strconv.FormatInt(homework.StudentID, 10)
			version := strconv.FormatInt(homework.Version, 10)
			switch homework.Status {
			case "", domain.HomeworkStatusPending:
				rows = append(rows, menu.Row(
					menu.Data("Edit", "homework_edit", id, studentID, version),
					menu.Data("Delete", "homework_delete", id, studentID, version),
				))
			case domain.HomeworkStatusSubmitted:
				rows = append(rows, menu.Row(
					menu.Data("Confirm review", "homework_review", id, studentID, version),
				))
			}
			continue
		}

		if homework.Status == "" || homework.Status == domain.HomeworkStatusPending {
			rows = append(rows, menu.Row(
				menu.Data("Mark as completed", "homework_submit", id, strconv.FormatInt(homework.Version, 10)),
			))
		}
	}

	if len(pages) > 1 {
		var previous, next tele.Btn
		if adminView {
			studentID := strconv.FormatInt(homeworks[0].StudentID, 10)
			if page > 1 {
				previous = menu.Data("← Previous", "admin_homework_page", studentID, strconv.Itoa(page-1))
			}
			if page < len(pages) {
				next = menu.Data("Next →", "admin_homework_page", studentID, strconv.Itoa(page+1))
			}
		} else {
			if page > 1 {
				previous = menu.Data("← Previous", "homework_page", strconv.Itoa(page-1))
			}
			if page < len(pages) {
				next = menu.Data("Next →", "homework_page", strconv.Itoa(page+1))
			}
		}

		switch {
		case previous.Unique != "" && next.Unique != "":
			rows = append(rows, menu.Row(previous, next))
		case previous.Unique != "":
			rows = append(rows, menu.Row(previous))
		case next.Unique != "":
			rows = append(rows, menu.Row(next))
		}
	}

	rows = append(rows, menu.Row(menu.Data(backButtonText, backCallback)))
	menu.Inline(rows...)
	return strings.Join(sections, "\n\n"), menu
}

func buildStudentHomeworkPage(
	cfg config.Config,
	homeworks []domain.Homework,
	page int,
	backButtonText, backCallback string,
) (string, *tele.ReplyMarkup) {
	return buildHomeworkMessage(cfg, homeworks, page, false, backButtonText, backCallback)
}

func buildStudentHomeworkMessage(
	cfg config.Config,
	homeworks []domain.Homework,
	backButtonText, backCallback string,
) (string, *tele.ReplyMarkup) {
	return buildStudentHomeworkPage(cfg, homeworks, 1, backButtonText, backCallback)
}

func buildAdminStudentHomeworkPage(
	cfg config.Config,
	homeworks []domain.Homework,
	page int,
) (string, *tele.ReplyMarkup) {
	return buildHomeworkMessage(cfg, homeworks, page, true, "Back to students", "manage_homework")
}

func buildAdminStudentHomeworkMessage(
	cfg config.Config,
	homeworks []domain.Homework,
) (string, *tele.ReplyMarkup) {
	return buildAdminStudentHomeworkPage(cfg, homeworks, 1)
}

func buildAdminHomeworkEditMenu(
	cfg config.Config,
	state HomeworkCreationState,
) (string, *tele.ReplyMarkup) {
	menu := &tele.ReplyMarkup{}
	menu.Inline(
		menu.Row(menu.Data("Change title", "homework_edit_title")),
		menu.Row(menu.Data("Change description", "homework_edit_description")),
		menu.Row(menu.Data("Change deadline", "homework_edit_due")),
		menu.Row(menu.Data("Review changes", "homework_review_changes")),
		menu.Row(menu.Data("Cancel", "homework_cancel")),
	)

	deadline := "Not specified"
	if state.DueAt != nil {
		deadline = state.DueAt.In(cfg.TimeZone).Format("02-01-2006 15:04")
	}
	message := fmt.Sprintf(
		"Edit homework\n\nTitle: %s\nDescription: %s\nDeadline: %s",
		state.Title, state.Description, deadline,
	)
	return message, menu
}
