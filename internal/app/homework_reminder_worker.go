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
	location *time.Location,
) {
	ticker := time.NewTicker(lessonReminderPollInterval)
	defer ticker.Stop()

	processHomeworkReminders(ctx, reminderService, bot, location)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			processHomeworkReminders(ctx, reminderService, bot, location)
		}
	}
}

func processHomeworkReminders(
	ctx context.Context,
	reminderService *service.HomeworkReminderService,
	bot *telegram.Bot,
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
		if reminder.StudentSent {
			continue
		}

		message := homeworkReminderMessage(reminder, location)
		if _, sendErr := bot.Send(tele.ChatID(reminder.StudentTelegramID), message); sendErr != nil {
			log.Printf("send homework reminder to student %d for homework %d: %v",
				reminder.StudentTelegramID, reminder.HomeworkID, sendErr)
			continue
		}
		if err := reminderService.MarkReminderSent(
			ctx, reminder.HomeworkID, reminder.Type, time.Now(),
		); err != nil && ctx.Err() == nil {
			log.Printf("mark homework reminder sent for homework %d: %v", reminder.HomeworkID, err)
		}
	}
}

func homeworkReminderMessage(reminder domain.HomeworkReminder, location *time.Location) string {
	when := "in about 24 hours"
	if reminder.Type == domain.HomeworkReminder1Hour {
		when = "in about 1 hour"
	}
	return fmt.Sprintf(
		"Homework deadline reminder: \"%s\" is due %s.\n\nDeadline: %s",
		reminder.Title,
		when,
		reminder.DueAt.In(location).Format("02-01-2006 15:04"),
	)
}
