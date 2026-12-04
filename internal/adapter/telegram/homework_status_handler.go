package telegram

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

func parseHomeworkCallbackID(value, label string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 { return 0, fmt.Errorf("invalid %s", label) }
	return id, nil
}

func (b *Bot) handleHomeworkSubmission(
	ctx context.Context,
	c tele.Context,
	homeworkService *service.HomeworkService,
	student domain.Student,
	cfg config.Config,
	adminTelegramID int64,
	homeworkIDPayload, versionPayload string,
) error {
	homeworkID, err := parseHomeworkCallbackID(homeworkIDPayload, "homework ID")
	if err != nil { return c.Send("Invalid homework. Please refresh your homework list.") }
	version, err := parseHomeworkCallbackID(versionPayload, "homework version")
	if err != nil { return c.Send("This homework button is outdated. Please refresh your homework list.") }

	homework, err := homeworkService.SubmitHomework(ctx, homeworkID, student.ID, version)
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			homeworks, getErr := homeworkService.GetHomeworksByStudentID(ctx, student.ID)
			if getErr != nil { return fmt.Errorf("refresh student homework after submission conflict: %w", getErr) }
			msg, menu := buildStudentHomeworkMessage(cfg, homeworks, "Back to main menu", "main_menu")
			return c.Edit("This homework has already changed or was submitted. Your list has been refreshed.\n\n"+msg, menu)
		}
		if errors.Is(err, domain.ErrInvalidArgument) { return c.Send("Invalid homework. Please refresh your homework list.") }
		return fmt.Errorf("submit homework: %w", err)
	}

	if _, notifyErr := b.Send(
		tele.ChatID(adminTelegramID),
		fmt.Sprintf("Student %s marked homework as completed:\n%s", student.Name, homework.Title),
	); notifyErr != nil {
		log.Printf("notify tutor about homework submission: %v", notifyErr)
	}

	homeworks, err := homeworkService.GetHomeworksByStudentID(ctx, student.ID)
	if err != nil { return fmt.Errorf("refresh student homework after submission: %w", err) }
	msg, menu := buildStudentHomeworkMessage(cfg, homeworks, "Back to main menu", "main_menu")
	return c.Edit("Your homework was submitted. Your tutor can now review it.\n\n"+msg, menu)
}

func (b *Bot) handleHomeworkReview(
	ctx context.Context,
	c tele.Context,
	homeworkService *service.HomeworkService,
	studentService *service.StudentService,
	cfg config.Config,
	homeworkIDPayload, studentIDPayload, versionPayload string,
) error {
	homeworkID, err := parseHomeworkCallbackID(homeworkIDPayload, "homework ID")
	if err != nil { return c.Send("Invalid homework. Please refresh the student's homework list.") }
	studentID, err := parseHomeworkCallbackID(studentIDPayload, "student ID")
	if err != nil { return c.Send("Invalid student. Please refresh the student's homework list.") }
	version, err := parseHomeworkCallbackID(versionPayload, "homework version")
	if err != nil { return c.Send("This homework button is outdated. Please refresh the student's homework list.") }

	current, err := homeworkService.GetHomeworkByID(ctx, homeworkID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) { return c.Send("This homework is no longer available.") }
		return fmt.Errorf("get homework before review: %w", err)
	}
	if current.StudentID != studentID || current.Version != version || current.Status != domain.HomeworkStatusSubmitted {
		homeworks, getErr := homeworkService.GetHomeworksByStudentID(ctx, studentID)
		if getErr != nil { return fmt.Errorf("refresh homework after stale review callback: %w", getErr) }
		msg, menu := buildAdminStudentHomeworkMessage(cfg, homeworks)
		return c.Edit("This homework has changed or is no longer awaiting review. The list has been refreshed.\n\n"+msg, menu)
	}

	reviewed, err := homeworkService.ReviewHomework(ctx, homeworkID, version)
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			homeworks, getErr := homeworkService.GetHomeworksByStudentID(ctx, studentID)
			if getErr != nil { return fmt.Errorf("refresh homework after review conflict: %w", getErr) }
			msg, menu := buildAdminStudentHomeworkMessage(cfg, homeworks)
			return c.Edit("This homework has already changed or been reviewed. The list has been refreshed.\n\n"+msg, menu)
		}
		return fmt.Errorf("review homework: %w", err)
	}

	if studentService != nil {
		student, getStudentErr := studentService.GetStudentByID(ctx, reviewed.StudentID)
		if getStudentErr != nil {
			log.Printf("get student after homework review: %v", getStudentErr)
		} else if _, notifyErr := b.Send(
			tele.ChatID(student.TelegramID),
			fmt.Sprintf("Your tutor has reviewed your homework: %s", reviewed.Title),
		); notifyErr != nil {
			log.Printf("notify student about homework review: %v", notifyErr)
		}
	}

	homeworks, err := homeworkService.GetHomeworksByStudentID(ctx, studentID)
	if err != nil { return fmt.Errorf("refresh student homework after review: %w", err) }
	msg, menu := buildAdminStudentHomeworkMessage(cfg, homeworks)
	return c.Edit("Homework review confirmed.\n\n"+msg, menu)
}
