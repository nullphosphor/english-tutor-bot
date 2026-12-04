package telegram

import (
	"context"
	"log"

	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

func (b *Bot) notifyStudent(
	ctx context.Context,
	studentService *service.StudentService,
	studentID int64,
	message string,
) {
	if studentService == nil {
		return
	}
	student, err := studentService.GetStudentByID(ctx, studentID)
	if err != nil {
		log.Printf("get student %d for notification: %v", studentID, err)
		return
	}
	if _, err := b.Send(tele.ChatID(student.TelegramID), message); err != nil {
		log.Printf("notify student %d: %v", student.TelegramID, err)
	}
}
