package telegram

import (
	"context"
	"fmt"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

type tutorStats struct {
	ActiveStudents   int
	InactiveStudents int
	PendingInvites   int
	UpcomingLessons  int
	PendingHomework  int
	SubmittedHomework int
	ReviewedHomework int
	OverdueHomework  int
}

func buildTutorStatsMessage(stats tutorStats) string {
	return fmt.Sprintf(
		"Tutor overview\n\n"+
			"Students\nActive: %d\nInactive: %d\nPending registrations: %d\n\n"+
			"Lessons\nScheduled in the next 7 days: %d\n\n"+
			"Homework (active students)\nPending: %d\nSubmitted for review: %d\nReviewed: %d\nOverdue: %d",
		stats.ActiveStudents,
		stats.InactiveStudents,
		stats.PendingInvites,
		stats.UpcomingLessons,
		stats.PendingHomework,
		stats.SubmittedHomework,
		stats.ReviewedHomework,
		stats.OverdueHomework,
	)
}

func loadTutorStats(
	ctx context.Context,
	studentService *service.StudentService,
	lessonService *service.LessonService,
	inviteService *service.StudentInviteService,
	homeworkService *service.HomeworkService,
	cfg config.Config,
) (tutorStats, error) {
	active, err := studentService.GetStudents(ctx, true)
	if err != nil {
		return tutorStats{}, fmt.Errorf("get active students for statistics: %w", err)
	}
	inactive, err := studentService.GetStudents(ctx, false)
	if err != nil {
		return tutorStats{}, fmt.Errorf("get inactive students for statistics: %w", err)
	}
	invites, err := inviteService.GetPendingInvites(ctx)
	if err != nil {
		return tutorStats{}, fmt.Errorf("get pending invitations for statistics: %w", err)
	}

	now := time.Now().In(cfg.TimeZone)
	lessons, err := lessonService.GetLessonsByPeriod(ctx, now, now.AddDate(0, 0, 7))
	if err != nil {
		return tutorStats{}, fmt.Errorf("get upcoming lessons for statistics: %w", err)
	}

	stats := tutorStats{
		ActiveStudents: len(active), InactiveStudents: len(inactive), PendingInvites: len(invites),
	}
	for _, lesson := range lessons {
		if lesson.Status == domain.LessonStatusScheduled {
			stats.UpcomingLessons++
		}
	}
	for _, student := range active {
		homeworks, err := homeworkService.GetHomeworksByStudentID(ctx, student.ID)
		if err != nil {
			return tutorStats{}, fmt.Errorf("get homework statistics for student %d: %w", student.ID, err)
		}
		for _, homework := range homeworks {
			switch homework.Status {
			case "", domain.HomeworkStatusPending:
				stats.PendingHomework++
				if homework.DueAt != nil && homework.DueAt.Before(now) {
					stats.OverdueHomework++
				}
			case domain.HomeworkStatusSubmitted:
				stats.SubmittedHomework++
			case domain.HomeworkStatusReviewed:
				stats.ReviewedHomework++
			}
		}
	}
	return stats, nil
}

func (b *Bot) TutorStatsHandler(
	ctx context.Context,
	studentService *service.StudentService,
	lessonService *service.LessonService,
	inviteService *service.StudentInviteService,
	homeworkService *service.HomeworkService,
	cfg config.Config,
	adminTelegramID int64,
) {
	b.Handle("/stats", func(c tele.Context) error {
		if c.Sender().ID != adminTelegramID {
			return c.Send("You aren't authorized to use this command.")
		}
		stats, err := loadTutorStats(ctx, studentService, lessonService, inviteService, homeworkService, cfg)
		if err != nil {
			return err
		}
		menu := &tele.ReplyMarkup{}
		menu.Inline(menu.Row(menu.Data("Refresh", "tutor_stats")), menu.Row(menu.Data("Back to main menu", "main_menu")))
		return c.Send(buildTutorStatsMessage(stats), menu)
	})
}
