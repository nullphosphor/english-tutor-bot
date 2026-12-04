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

const lessonReminderPollInterval = time.Minute

func runLessonReminderWorker(
	ctx context.Context,
	reminderService *service.LessonReminderService,
	bot *telegram.Bot,
	adminTelegramID int64,
	location *time.Location,
) {
	ticker := time.NewTicker(lessonReminderPollInterval)
	defer ticker.Stop()

	processLessonReminders(ctx, reminderService, bot, adminTelegramID, location)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			processLessonReminders(ctx, reminderService, bot, adminTelegramID, location)
		}
	}
}

func processLessonReminders(
	ctx context.Context,
	reminderService *service.LessonReminderService,
	bot *telegram.Bot,
	adminTelegramID int64,
	location *time.Location,
) {
	now := time.Now()
	reminders, err := reminderService.GetDueReminders(ctx, now)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("get due lesson reminders: %v", err)
		}
		return
	}

	for _, reminder := range reminders {
		if ctx.Err() != nil {
			return
		}

		studentMessage, tutorMessage := lessonReminderMessages(reminder, location)
		if !reminder.StudentSent {
			if _, sendErr := bot.Send(tele.ChatID(reminder.StudentTelegramID), studentMessage); sendErr != nil {
				log.Printf("send lesson reminder to student %d for lesson %d: %v",
					reminder.StudentTelegramID, reminder.LessonID, sendErr)
				if retryErr := reminderService.MarkReminderFailed(ctx, reminder.LessonID, reminder.Type, domain.LessonReminderStudent, time.Now(), sendErr.Error()); retryErr != nil && ctx.Err() == nil {
					log.Printf("record student lesson reminder failure for lesson %d: %v", reminder.LessonID, retryErr)
				}
			} else if markErr := reminderService.MarkReminderSent(
				ctx,
				reminder.LessonID,
				reminder.Type,
				domain.LessonReminderStudent,
				time.Now(),
			); markErr != nil && ctx.Err() == nil {
				log.Printf("mark student lesson reminder sent for lesson %d: %v", reminder.LessonID, markErr)
			}
		}

		if ctx.Err() != nil {
			return
		}
		if !reminder.TutorSent {
			if _, sendErr := bot.Send(tele.ChatID(adminTelegramID), tutorMessage); sendErr != nil {
				log.Printf("send lesson reminder to tutor for lesson %d: %v", reminder.LessonID, sendErr)
				if retryErr := reminderService.MarkReminderFailed(ctx, reminder.LessonID, reminder.Type, domain.LessonReminderTutor, time.Now(), sendErr.Error()); retryErr != nil && ctx.Err() == nil {
					log.Printf("record tutor lesson reminder failure for lesson %d: %v", reminder.LessonID, retryErr)
				}
			} else if markErr := reminderService.MarkReminderSent(
				ctx,
				reminder.LessonID,
				reminder.Type,
				domain.LessonReminderTutor,
				time.Now(),
			); markErr != nil && ctx.Err() == nil {
				log.Printf("mark tutor lesson reminder sent for lesson %d: %v", reminder.LessonID, markErr)
			}
		}
	}
}

func lessonReminderMessages(reminder domain.LessonReminder, location *time.Location) (studentMessage, tutorMessage string) {
	when := "in about 24 hours"
	switch reminder.Type {
	case domain.LessonReminder1Hour:
		when = "in about 1 hour"
	}

	date := reminder.DateTime.In(location).Format("02-01-2006 15:04")
	studentMessage = fmt.Sprintf(
		"Reminder: your English lesson starts %s.\n\nDate: %s\nPlatform: %s\nMeeting URL: %s",
		when, date, reminder.Platform, reminder.URL,
	)
	tutorMessage = fmt.Sprintf(
		"Lesson reminder: %s's lesson starts %s.\n\nDate: %s\nPlatform: %s\nMeeting URL: %s",
		reminder.StudentName, when, date, reminder.Platform, reminder.URL,
	)
	return studentMessage, tutorMessage
}
