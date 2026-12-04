package app

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	"github.com/nullphosphor/english-tutor-bot/internal/adapter/telegram"
	tele "gopkg.in/telebot.v4"
)

func runHomeworkReminderWorker(
	ctx context.Context,
	reminderService *service.HomeworkReminderService,
	bot *telegram.Bot,
	adminTelegramID int64,
	location *time.Location,
) {
	ticker := time.NewTicker(lessonReminderPollInterval)
	defer ticker.Stop()

	processHomeworkReminders(ctx, reminderService, bot, adminTelegramID, location)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			processHomeworkReminders(ctx, reminderService, bot, adminTelegramID, location)
		}
	}
}

func processHomeworkReminders(
	ctx context.Context,
	reminderService *service.HomeworkReminderService,
	bot *telegram.Bot,
	adminTelegramID int64,
	location *time.Location,
) {
	reminders, err := reminderService.GetDueReminders(ctx, time.Now())
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("get due homework reminders: %v", err)
		}
		return
	}

	for _, reminder := range reminders {
		if ctx.Err() != nil {
			return
		}

		studentMessage, tutorMessage := homeworkReminderMessages(reminder, location)
		if !reminder.StudentSent {
			if _, sendErr := bot.Send(tele.ChatID(reminder.StudentTelegramID), studentMessage); sendErr != nil {
				log.Printf("send homework reminder to student %d for homework %d: %v",
					reminder.StudentTelegramID, reminder.HomeworkID, sendErr)
				if retryErr := reminderService.MarkReminderFailed(ctx, reminder.HomeworkID, reminder.Type, domain.HomeworkReminderStudent, time.Now(), sendErr.Error()); retryErr != nil && ctx.Err() == nil {
					log.Printf("record student homework reminder failure for homework %d: %v", reminder.HomeworkID, retryErr)
				}
			} else if markErr := reminderService.MarkReminderSent(
				ctx,
				reminder.HomeworkID,
				reminder.Type,
				domain.HomeworkReminderStudent,
				time.Now(),
			); markErr != nil && ctx.Err() == nil {
				log.Printf("mark student homework reminder sent for homework %d: %v", reminder.HomeworkID, markErr)
			}
		}

		if ctx.Err() != nil {
			return
		}
		if !reminder.TutorSent {
			if _, sendErr := bot.Send(tele.ChatID(adminTelegramID), tutorMessage); sendErr != nil {
				log.Printf("send homework reminder to tutor for homework %d: %v", reminder.HomeworkID, sendErr)
				if retryErr := reminderService.MarkReminderFailed(ctx, reminder.HomeworkID, reminder.Type, domain.HomeworkReminderTutor, time.Now(), sendErr.Error()); retryErr != nil && ctx.Err() == nil {
					log.Printf("record tutor homework reminder failure for homework %d: %v", reminder.HomeworkID, retryErr)
				}
			} else if markErr := reminderService.MarkReminderSent(
				ctx,
				reminder.HomeworkID,
				reminder.Type,
				domain.HomeworkReminderTutor,
				time.Now(),
			); markErr != nil && ctx.Err() == nil {
				log.Printf("mark tutor homework reminder sent for homework %d: %v", reminder.HomeworkID, markErr)
			}
		}
	}
}

func homeworkReminderMessages(
	reminder domain.HomeworkReminder,
	location *time.Location,
) (studentMessage, tutorMessage string) {
	when := "in about 24 hours"
	if reminder.Type == domain.HomeworkReminder1Hour {
		when = "in about 1 hour"
	}
	dueAt := reminder.DueAt.In(location).Format("02-01-2006 15:04")
	studentMessage = fmt.Sprintf(
		"Homework deadline reminder: \"%s\" is due %s.\n\nDeadline: %s",
		reminder.Title,
		when,
		dueAt,
	)
	tutorMessage = fmt.Sprintf(
		"Homework deadline reminder: %s must submit \"%s\" %s.\n\nDeadline: %s",
		reminder.StudentName,
		reminder.Title,
		when,
		dueAt,
	)
	return studentMessage, tutorMessage
}
