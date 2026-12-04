package telegram

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

func (b *Bot) handleStudentCallback(
	ctx context.Context,
	c tele.Context,
	lessonCreationManager *LessonCreationManager,
	lessonService *service.LessonService,
	studentService *service.StudentService,
	studentInviteService *service.StudentInviteService,
	inviteManager *StudentInviteCreationManager,
	homeworkCreationManager *HomeworkCreationManager,
	homeworkService *service.HomeworkService,
	cfg config.Config,
	adminTelegramID int64,
	button, callbackPayload, callbackPayload2, callbackPayload3 string,
) error {
	id := c.Callback().Sender.ID
	student, err := studentService.GetStudentByTelegramID(
				ctx,
				id,
			)
			if err != nil {
				if errors.Is(err, domain.ErrNotFound) {
					return c.Send("Welcome! It seems you are not registered. Please contact the admin to get an invitation link.")
				}
				return fmt.Errorf("get student by telegram id: %w", err)
			}
	
			if !student.IsActive {
				return c.Send("Your account is inactive. Please contact the admin for assistance.")
			}
	
			switch button {
			case "my_progress":
				count, err := lessonService.CountStudentLessons(ctx, student.ID)
				if err != nil {
					return fmt.Errorf("count student lessons for progress: %w", err)
				}
				homeworks, err := homeworkService.GetHomeworksByStudentID(ctx, student.ID)
				if err != nil {
					return fmt.Errorf("get student homework for progress: %w", err)
				}
				message := buildStudentProgressMessage(count, homeworks, time.Now().In(cfg.TimeZone))
				menu := &tele.ReplyMarkup{}
				menu.Inline(menu.Row(menu.Data("Back to main menu", "main_menu")))
				return c.Edit(message, menu)
			case "my_lesson":
				now := time.Now().In(cfg.TimeZone)
	
				countLessons, err := lessonService.CountStudentLessons(
					ctx,
					student.ID,
				)
				if err != nil {
					return fmt.Errorf("Cannot count student lessons: %w", err)
				}
	
				soonLessons, err := lessonService.GetUpcomingStudentLessons(
					ctx,
					student.ID,
					now,
				)
				if err != nil {
					return fmt.Errorf("Cannot get upcoming lessons: %w", err)
				}
	
				message, menu := buildStudentLessonsMessage(
					countLessons,
					soonLessons,
					cfg,
				)
				return c.Edit(message, menu)
			case "student_lessons_page":
				page, err := strconv.Atoi(callbackPayload)
				if err != nil || page < 0 {
					return c.Send("Invalid page. Please reopen your lessons.")
				}
				now := time.Now().In(cfg.TimeZone)
				countLessons, err := lessonService.CountStudentLessons(ctx, student.ID)
				if err != nil {
					return fmt.Errorf("count student lessons: %w", err)
				}
				soonLessons, err := lessonService.GetUpcomingStudentLessons(ctx, student.ID, now)
				if err != nil {
					return fmt.Errorf("get upcoming student lessons: %w", err)
				}
				message, menu := buildStudentLessonsMessageAtPage(countLessons, soonLessons, cfg, page)
				return c.Edit(message, menu)
			case "homework_view_feedback":
				homeworkID, err := parseHomeworkCallbackID(callbackPayload, "homework ID")
				if err != nil {
					return c.Send("Invalid homework. Please refresh your homework list.")
				}
				homework, err := homeworkService.GetHomeworkByID(ctx, homeworkID)
				if err != nil {
					if errors.Is(err, domain.ErrNotFound) {
						return c.Send("Homework not found.")
					}
					return fmt.Errorf("get homework feedback: %w", err)
				}
				if homework.StudentID != student.ID ||
					homework.Status != domain.HomeworkStatusReviewed ||
					strings.TrimSpace(homework.ReviewFeedback) == "" {
					return c.Send("Tutor feedback is not available for this homework.")
				}
				message, menu := buildHomeworkFeedbackMessage(homework)
				return c.Edit(message, menu)
			case "homework_submit_text":
				homeworkID, err := parseHomeworkCallbackID(callbackPayload, "homework ID")
				if err != nil {
					return c.Send("Invalid homework. Please refresh your homework list.")
				}
				homework, err := homeworkService.GetHomeworkByID(ctx, homeworkID)
				if err != nil {
					if errors.Is(err, domain.ErrNotFound) {
						return c.Send("Homework not found.")
					}
					return fmt.Errorf("get homework for written answer: %w", err)
				}
				if homework.StudentID != student.ID {
					return c.Send("Homework not found.")
				}
				if homework.Status != domain.HomeworkStatusPending {
					return c.Send("This homework has already been submitted or reviewed.")
				}
				return c.Send(fmt.Sprintf(
					"Send your written answer with this command:\n/submit_homework %d <your answer>\n\nYour answer can contain up to 3500 characters.",
					homework.ID,
				))
			case "homework_submit":
				return b.handleHomeworkSubmission(
					ctx, c, homeworkService, student, cfg, adminTelegramID,
					callbackPayload, callbackPayload2,
				)
			case "my_homework":
				homeworks, err := homeworkService.GetHomeworksByStudentID(ctx, student.ID)
				if err != nil {
					return fmt.Errorf("get homework: %w", err)
				}
				msg, menu := buildStudentHomeworkMessage(cfg, homeworks, "Back to main menu", "main_menu")
				return c.Edit(msg, menu)
			case "homework_page":
				page, err := strconv.Atoi(callbackPayload)
				if err != nil || page < 0 {
					return c.Send("Invalid page. Please refresh your homework list.")
				}
				homeworks, err := homeworkService.GetHomeworksByStudentID(ctx, student.ID)
				if err != nil {
					return fmt.Errorf("get homework: %w", err)
				}
				msg, menu := buildStudentHomeworkMessageAtPage(
					cfg, homeworks, page, "Back to main menu", "main_menu",
				)
				return c.Edit(msg, menu)
			case "main_menu":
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
	
				return c.Edit(message, menu)
	
			default:
				return c.Send("Unknown operation")
			}
	return nil
}
