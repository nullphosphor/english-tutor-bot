package telegram

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/nullphosphor/english-tutor-bot/internal/config"
	"github.com/nullphosphor/english-tutor-bot/internal/domain"
	"github.com/nullphosphor/english-tutor-bot/internal/service"
	tele "gopkg.in/telebot.v4"
)

func (b *Bot) CallbackHandler(
	ctx context.Context,
	lessonCreationManager *LessonCreationManager,
	lessonService *service.LessonService,
	studentService *service.StudentService,
	studentInviteService *service.StudentInviteService,
	inviteManager *StudentInviteCreationManager,
	homeworkCreationManager *HomeworkCreationManager,
	homeworkService *service.HomeworkService,
	cfg config.Config,
	adminTelegramID int64,
) {
	b.Handle(tele.OnCallback, func(c tele.Context) error {
		callbackPayload := ""
		callbackPayload2 := ""
		callbackPayload3 := ""
		args := c.Args()

		if len(args) < 1 {
			return c.Send("cannot get args")
		}

		if len(args) >= 2 {
			callbackPayload = args[1]
		}
		if len(args) >= 3 {
			callbackPayload2 = args[2]
		}
		if len(args) >= 4 {
			callbackPayload3 = args[3]
		}

		args[0] = strings.TrimPrefix(args[0], "\f")
		args[0] = strings.TrimSpace(args[0])
		button := args[0]

		if err := c.Respond(); err != nil {
			return fmt.Errorf("respond to callback: %w", err)
		}

		id := c.Callback().Sender.ID

		if id == adminTelegramID {
			switch button {
			case "":
				return c.Send("invalid button.")
			case "homework_view_answer":
				homeworkID, err := strconv.ParseInt(callbackPayload, 10, 64)
				if err != nil || homeworkID <= 0 {
					return c.Send("Invalid homework ID. Please refresh the student's homework list.")
				}
				studentID, err := strconv.ParseInt(callbackPayload2, 10, 64)
				if err != nil || studentID <= 0 {
					return c.Send("Invalid student ID. Please refresh the student's homework list.")
				}
				version, err := strconv.ParseInt(callbackPayload3, 10, 64)
				if err != nil || version <= 0 {
					return c.Send("This answer button is outdated. Please refresh the student's homework list.")
				}
				homework, err := homeworkService.GetHomeworkByID(ctx, homeworkID)
				if err != nil && !errors.Is(err, domain.ErrNotFound) {
					return fmt.Errorf("get homework answer: %w", err)
				}
				if err != nil || homework.StudentID != studentID ||
					homework.Version != version || homework.Status != domain.HomeworkStatusSubmitted {
					homeworks, getErr := homeworkService.GetHomeworksByStudentID(ctx, studentID)
					if getErr != nil {
						return fmt.Errorf("refresh student homework after stale answer button: %w", getErr)
					}
					message, menu := buildAdminStudentHomeworkMessage(cfg, homeworks)
					return c.Edit("This homework has changed. The list has been refreshed.\n\n"+message, menu)
				}
				message, menu := buildHomeworkSubmissionMessage(homework)
				return c.Edit(message, menu)
			case "homework_review":
				return b.handleHomeworkReview(
					ctx, c, homeworkService, studentService, cfg,
					callbackPayload, callbackPayload2, callbackPayload3,
				)
			case "homework_edit":
				homeworkID, err := strconv.ParseInt(callbackPayload, 10, 64)
				if err != nil {
					return c.Send("Invalid homework ID. Please enter a valid numeric ID.")
				}

				if homeworkID <= 0 {
					return c.Send("Homework ID must be a positive number.")
				}

				studentID, err := strconv.ParseInt(callbackPayload2, 10, 64)
				if err != nil {
					return c.Send("Invalid student ID. Please enter a valid numeric ID.")
				}

				if studentID <= 0 {
					return c.Send("student ID must be a positive number.")
				}

				version, err := strconv.ParseInt(callbackPayload3, 10, 64)
				if err != nil {
					return c.Send("Please try again.")
				}

				if version <= 0 {
					return c.Send("Please try again.")
				}

				homework, err := homeworkService.GetHomeworkByID(
					ctx,
					homeworkID,
				)
				if err != nil {
					if errors.Is(err, domain.ErrNotFound) {
						homeworks, errHomeworks := homeworkService.GetHomeworksByStudentID(ctx, studentID)
						if errHomeworks != nil {
							return fmt.Errorf("get student homeworks: %w", errHomeworks)
						}
						msg, menu := buildAdminStudentHomeworkMessage(cfg, homeworks)
						message := "This homework has changed or is no longer available. The list has been refreshed.\n\n"
						message += msg

						return c.Edit(message, menu)
					}
					return fmt.Errorf("get student homework: %w", err)
				}

				if homework.StudentID != studentID || homework.Version != version {
					homeworks, errHomeworks := homeworkService.GetHomeworksByStudentID(ctx, studentID)
					if errHomeworks != nil {
						return fmt.Errorf("get student homeworks: %w", errHomeworks)
					}
					msg, menu := buildAdminStudentHomeworkMessage(cfg, homeworks)
					message := "This homework has changed or is no longer available. The list has been refreshed.\n\n"
					message += msg

					return c.Edit(message, menu)
				}

				_, errHomeworkState := homeworkCreationManager.GetState(id)
				if errHomeworkState != nil {
					if !errors.Is(errHomeworkState, ErrDialogNotFound) {
						return fmt.Errorf("get homework state: %w", errHomeworkState)
					}
				}
				if errHomeworkState == nil {
					return c.Send("You must first complete or cancel the current homework operation.")
				}

				if ok := inviteManager.IsActive(id); ok {
					return c.Send("You must first complete or cancel the student invitation creation.")
				}

				_, errLessonState := lessonCreationManager.GetState(id)
				if errLessonState != nil {
					if !errors.Is(errLessonState, ErrDialogNotFound) {
						return fmt.Errorf("get lesson state: %w", errLessonState)
					}
				}

				if errLessonState == nil {
					return c.Send("You are already creating a lesson. Please complete or cancel it first.")
				}

				homeworkCreationManager.StartEdit(adminTelegramID, homework)

				state, err := homeworkCreationManager.GetState(adminTelegramID)
				if err != nil {
					if errors.Is(err, ErrDialogNotFound) {
						return c.Send("There is no active homework operation to cancel.")
					}
					return fmt.Errorf("get state: %w", err)
				}

				msg, menu := buildAdminHomeworkEditMenu(cfg, state)

				return c.Edit(msg, menu)
			case "homework_edit_title":
				menu := &tele.ReplyMarkup{}
				cancelBtn := menu.Data("Cancel", "homework_cancel")

				menu.Inline(
					menu.Row(cancelBtn),
				)

				if err := homeworkCreationManager.StartEditingField(
					adminTelegramID,
					HomeworkStepWaitingTitle,
				); err != nil {
					if errors.Is(err, ErrDialogNotFound) {
						return c.Send("This editing session has expired. Please open the homework again.")
					}

					if errors.Is(err, ErrNotEditing) {
						return c.Send("You are not currently editing a homework assignment.")
					}

					if errors.Is(err, ErrInvalidDialogStep) {
						return c.Send("Please choose a field from the editing menu.")
					}

					return fmt.Errorf("start editing field: %w", err)
				}

				return c.Edit("Please enter the new homework title.", menu)
			case "homework_edit_description":
				menu := &tele.ReplyMarkup{}
				cancelBtn := menu.Data("Cancel", "homework_cancel")

				menu.Inline(
					menu.Row(cancelBtn),
				)

				if err := homeworkCreationManager.StartEditingField(
					adminTelegramID,
					HomeworkStepWaitingDescription,
				); err != nil {
					if errors.Is(err, ErrDialogNotFound) {
						return c.Send("This editing session has expired. Please open the homework again.")
					}

					if errors.Is(err, ErrNotEditing) {
						return c.Send("You are not currently editing a homework assignment.")
					}

					if errors.Is(err, ErrInvalidDialogStep) {
						return c.Send("Please choose a field from the editing menu.")
					}

					return fmt.Errorf("start editing field: %w", err)
				}
				return c.Edit("Please enter the new homework description.", menu)
			case "homework_edit_due":
				menu := &tele.ReplyMarkup{}
				cancelBtn := menu.Data("Cancel", "homework_cancel")

				menu.Inline(
					menu.Row(cancelBtn),
				)

				if err := homeworkCreationManager.StartEditingField(
					adminTelegramID,
					HomeworkStepWaitingDue,
				); err != nil {
					if errors.Is(err, ErrDialogNotFound) {
						return c.Send("This editing session has expired. Please open the homework again.")
					}

					if errors.Is(err, ErrNotEditing) {
						return c.Send("You are not currently editing a homework assignment.")
					}

					if errors.Is(err, ErrInvalidDialogStep) {
						return c.Send("Please choose a field from the editing menu.")
					}

					return fmt.Errorf("start editing field: %w", err)
				}
				return c.Edit("Please enter the new homework deadline (DD-MM-YYYY HH:MM), or type skip.", menu)
			case "homework_review_changes":
				menu := &tele.ReplyMarkup{}

				confirmBtn := menu.Data("Confirm", "homework_update_confirm")
				cancelBtn := menu.Data("Cancel", "homework_cancel")

				menu.Inline(
					menu.Row(confirmBtn, cancelBtn),
				)

				if err := homeworkCreationManager.BeginEditConfirmation(adminTelegramID); err != nil {
					if errors.Is(err, ErrDialogNotFound) {
						return c.Send("This editing session has expired. Please open the homework again.")
					}

					if errors.Is(err, ErrNotEditing) {
						return c.Send("You are not currently editing a homework assignment.")
					}

					if errors.Is(err, ErrInvalidDialogStep) {
						return c.Send("Please choose a field from the editing menu.")
					}

					return fmt.Errorf("begin editing confirmation: %w", err)
				}

				state, err := homeworkCreationManager.GetState(adminTelegramID)
				if err != nil {
					return fmt.Errorf("get state: %w", err)
				}

				deadlineText := ""
				if state.DueAt == nil {
					deadlineText = "Not specified"
				} else {
					in := state.DueAt.In(cfg.TimeZone)
					deadlineText = in.Format("02-01-2006 15:04")
				}

				msg := fmt.Sprintf(
					"Please review the changes\n\n"+
						"Title: %s\n"+
						"Description: %s\n"+
						"Deadline: %s",
					state.Title,
					state.Description,
					deadlineText,
				)

				return c.Edit(msg, menu)
			case "homework_update_confirm":
				state, err := homeworkCreationManager.BeginUpdate(adminTelegramID)
				if err != nil {
					if errors.Is(err, ErrDialogNotFound) {
						return c.Send("Please start by running /create_homework.")
					}
					if errors.Is(err, ErrInvalidDialogStep) {
						return c.Send("This homework is no longer awaiting confirmation.")
					}
					return fmt.Errorf("begin homework update: %w", err)
				}

				homeworkDomain := domain.NewHomework(
					state.StudentID,
					state.Title,
					state.Description,
					state.DueAt,
				)

				homeworkDomain.ID = state.HomeworkID
				homeworkDomain.Version = state.Version

				updatedHomework, errUpdateHomework := homeworkService.UpdateHomework(ctx, homeworkDomain)
				if errUpdateHomework != nil {

					if errors.Is(errUpdateHomework, domain.ErrConflict) {
						homeworkCreationManager.FinishCreation(adminTelegramID)

						homeworks, errGetHomework := homeworkService.GetHomeworksByStudentID(
							ctx,
							state.StudentID,
						)
						if errGetHomework != nil {
							return fmt.Errorf("get homeworks by student id: %w", errGetHomework)
						}

						msg, menu := buildAdminStudentHomeworkMessage(cfg, homeworks)
						message := "This homework has changed or is no longer available. The list has been refreshed.\n\n"
						message += msg

						return c.Edit(message, menu)
					}

					if errReturn := homeworkCreationManager.ReturnToEditConfirmation(
						adminTelegramID,
					); errReturn != nil {
						return fmt.Errorf(
							"update homework: %w",
							errors.Join(errUpdateHomework, errReturn),
						)
					}

					return fmt.Errorf("update homework: %w", errUpdateHomework)
				}

				homeworkCreationManager.FinishCreation(adminTelegramID)
				b.notifyStudent(
					ctx, studentService, updatedHomework.StudentID,
					fmt.Sprintf(
						"Your tutor updated your English homework.\n\nTitle: %s\nDescription: %s\nDeadline: %s",
						updatedHomework.Title, updatedHomework.Description,
						homeworkDeadlineLabel(cfg, updatedHomework.DueAt),
					),
				)

				homeworks, errGetHomework := homeworkService.GetHomeworksByStudentID(
					ctx,
					state.StudentID,
				)
				if errGetHomework != nil {
					return fmt.Errorf("get homeworks by student id: %w", errGetHomework)
				}

				msg, menu := buildAdminStudentHomeworkMessage(cfg, homeworks)
				message := "Homework was successfully updated.\n\n"
				message += msg

				return c.Edit(message, menu)
			case "homework_delete":
				homeworkID, err := strconv.ParseInt(callbackPayload, 10, 64)
				if err != nil {
					return c.Send("Invalid homework ID. Please enter a valid numeric ID.")
				}

				if homeworkID <= 0 {
					return c.Send("Homework ID must be a positive number.")
				}

				studentID, err := strconv.ParseInt(callbackPayload2, 10, 64)
				if err != nil {
					return c.Send("Invalid student ID. Please enter a valid numeric ID.")
				}

				if studentID <= 0 {
					return c.Send("student ID must be a positive number.")
				}

				version, err := strconv.ParseInt(callbackPayload3, 10, 64)
				if err != nil {
					return c.Send("Please try again.")
				}

				if version <= 0 {
					return c.Send("Please try again.")
				}

				menu := &tele.ReplyMarkup{}
				deleteBtn := menu.Data("Yes, delete", "delete_homework", callbackPayload, callbackPayload2, callbackPayload3)
				noDeleteBtn := menu.Data("No, go back", "student_homework", callbackPayload2)

				menu.Inline(
					menu.Row(deleteBtn, noDeleteBtn),
				)

				return c.Edit("Are you sure you want to delete this homework?", menu)
			case "delete_homework":
				homeworkID, err := strconv.ParseInt(callbackPayload, 10, 64)
				if err != nil {
					return c.Send("Invalid homework ID. Please enter a valid numeric ID.")
				}

				if homeworkID <= 0 {
					return c.Send("Homework ID must be a positive number.")
				}

				studentID, err := strconv.ParseInt(callbackPayload2, 10, 64)
				if err != nil {
					return c.Send("Invalid student ID. Please enter a valid numeric ID.")
				}

				if studentID <= 0 {
					return c.Send("student ID must be a positive number.")
				}

				version, err := strconv.ParseInt(callbackPayload3, 10, 64)
				if err != nil {
					return c.Send("Please try again.")
				}

				if version <= 0 {
					return c.Send("Please try again.")
				}

				if err := homeworkService.DeleteHomework(
					ctx,
					homeworkID,
					version,
				); err != nil {
					if errors.Is(err, domain.ErrInvalidArgument) {
						return c.Send("Invalid homework ID. Please enter a valid numeric ID.")
					}

					if errors.Is(err, domain.ErrConflict) {
						homework, errGetHomework := homeworkService.GetHomeworksByStudentID(
							ctx,
							studentID,
						)
						if errGetHomework != nil {
							return fmt.Errorf("get homeworks by student id: %w", errGetHomework)
						}

						msg, menu := buildAdminStudentHomeworkMessage(cfg, homework)
						message := "This homework has changed or is no longer available. The list has been refreshed.\n\n"
						message += msg

						return c.Edit(message, menu)
					}
					return fmt.Errorf("delete homework: %w", err)
				}

				b.notifyStudent(ctx, studentService, studentID, "Your tutor removed a homework assignment.")

				homeworks, err := homeworkService.GetHomeworksByStudentID(
					ctx,
					studentID,
				)
				if err != nil {
					return fmt.Errorf("get homework by student ID: %w", err)
				}

				msg, menu := buildAdminStudentHomeworkMessage(cfg, homeworks)
				message := "Homework was successfully deleted.\n\n"
				message += msg

				return c.Edit(message, menu)
			case "student_homework":
				studentID, err := strconv.ParseInt(callbackPayload, 10, 64)
				if err != nil {
					return c.Send("Invalid student ID. Please enter a valid numeric ID.")
				}

				if studentID <= 0 {
					return c.Send("Student ID must be a positive number.")
				}

				homework, err := homeworkService.GetHomeworksByStudentID(ctx, studentID)
				if err != nil {
					return fmt.Errorf("get homework by student ID: %w", err)
				}

				msg, menu := buildAdminStudentHomeworkMessage(cfg, homework)
				return c.Edit(msg, menu)
			case "admin_homework_page":
				studentID, err := strconv.ParseInt(callbackPayload, 10, 64)
				if err != nil || studentID <= 0 {
					return c.Send("Invalid student ID. Please refresh the homework list.")
				}
				page, err := strconv.Atoi(callbackPayload2)
				if err != nil || page < 0 {
					return c.Send("Invalid page. Please refresh the homework list.")
				}
				homework, err := homeworkService.GetHomeworksByStudentID(ctx, studentID)
				if err != nil {
					return fmt.Errorf("get homework by student ID: %w", err)
				}
				msg, menu := buildAdminStudentHomeworkMessageAtPage(cfg, homework, page)
				return c.Edit(msg, menu)
			case "manage_homework":
				students, err := studentService.GetStudents(ctx, true)
				if err != nil {
					return fmt.Errorf("get students: %w", err)
				}

				msg, menu := buildStudentsHomeworkMessage(students)

				return c.Edit(msg, menu)
			case "invite_cancel":
				if ok := inviteManager.IsActive(id); !ok {
					return c.Send("There is no active student invitation to cancel.")
				}

				inviteManager.Finish(id)

				return c.Edit("Student invitation creation was cancelled.")
			case "tutor_stats":
				stats, err := loadTutorStats(ctx, studentService, lessonService, studentInviteService, homeworkService, cfg)
				if err != nil {
					return fmt.Errorf("load tutor statistics: %w", err)
				}
				menu := &tele.ReplyMarkup{}
				menu.Inline(menu.Row(menu.Data("Refresh", "tutor_stats")), menu.Row(menu.Data("Back to main menu", "main_menu")))
				return c.Edit(buildTutorStatsMessage(stats), menu)
			case "today_lessons":
				return b.editTodayLessons(ctx, c, lessonService, cfg)
			case "today_lessons_page":
				page, err := strconv.Atoi(callbackPayload)
				if err != nil || page < 0 {
					return c.Send("Invalid page. Please reopen today's schedule.")
				}
				return b.editTodayLessonsAtPage(ctx, c, lessonService, cfg, page)
			case "week_lessons":
				return b.editWeekLessons(ctx, c, lessonService, cfg, 0)
			case "week_lessons_page":
				page, err := strconv.Atoi(callbackPayload)
				if err != nil || page < 0 {
					return c.Send("Invalid page. Please reopen the weekly schedule.")
				}
				return b.editWeekLessons(ctx, c, lessonService, cfg, page)
			case "pending_invites":
				invites, err := studentInviteService.GetPendingInvites(ctx)
				if err != nil {
					return fmt.Errorf("get pending registration requests: %w", err)
				}
				message, menu := buildPendingInvitesMessage(invites, cfg)
				return c.Edit(message, menu)
			case "pending_invites_page":
				page, err := strconv.Atoi(callbackPayload)
				if err != nil || page < 0 {
					return c.Send("Invalid page. Please reopen pending registrations.")
				}
				invites, err := studentInviteService.GetPendingInvites(ctx)
				if err != nil {
					return fmt.Errorf("get pending registration requests: %w", err)
				}
				message, menu := buildPendingInvitesMessageAtPage(invites, cfg, page)
				return c.Edit(message, menu)
			case "students_active_page", "students_inactive_page", "students_homework_page":
				page, err := strconv.Atoi(callbackPayload)
				if err != nil || page < 0 {
					return c.Send("Invalid page. Please reopen the student list.")
				}
				active := button != "students_inactive_page"
				students, err := studentService.GetStudents(ctx, active)
				if err != nil {
					return fmt.Errorf("get students: %w", err)
				}
				if button == "students_homework_page" {
					message, menu := buildStudentsHomeworkMessageAtPage(students, page)
					return c.Edit(message, menu)
				}
				if active {
					message, menu := buildStudentListMessageAtPage(
						students, page, "Here are your active students", "Deactivate",
						"student_deactivate", "students_active_page",
					)
					return c.Edit(message, menu)
				}
				message, menu := buildStudentListMessageAtPage(
					students, page, "Here are your inactive students", "Activate",
					"student_activate", "students_inactive_page",
				)
				return c.Edit(message, menu)
			case "main_menu":
				firstName := c.Callback().Sender.FirstName
				if firstName == "" {
					firstName = "admin"
				}

				welcomeMsg := fmt.Sprintf(
					"Welcome, %s! Choose an action.",
					firstName,
				)

				menu := buildAdminMainMenu()
				return c.Edit(welcomeMsg, menu)
			case "add_student":
				menu := &tele.ReplyMarkup{}
				cancelBtn := menu.Data("Cancel", "invite_cancel")

				menu.Inline(
					menu.Row(cancelBtn),
				)

				_, errHomework := homeworkCreationManager.GetState(id)
				if errHomework != nil {
					if !errors.Is(errHomework, ErrDialogNotFound) {
						return fmt.Errorf("get homework state: %w", errHomework)
					}
				}
				if errHomework == nil {
					return c.Send("You must first complete or cancel the creation of your homework.")
				}

				_, errLesson := lessonCreationManager.GetState(id)
				if errLesson != nil {
					if !errors.Is(errLesson, ErrDialogNotFound) {
						return fmt.Errorf("get lesson state: %w", errLesson)
					}
				}
				if errLesson == nil {
					return c.Send("You must first complete or cancel the creation of your lesson.")
				}

				if ok := inviteManager.IsActive(id); ok {
					return c.Send("You are already creating a student invitation. Please complete or cancel it first.")
				}

				inviteManager.Start(id)
				return c.Send("Please enter a student name", menu)
			case "create_lesson":
				menu := &tele.ReplyMarkup{}
				cancelBtn := menu.Data("Cancel", "lesson_cancel")

				menu.Inline(
					menu.Row(cancelBtn),
				)

				_, errHomeworkState := homeworkCreationManager.GetState(id)
				if errHomeworkState != nil {
					if !errors.Is(errHomeworkState, ErrDialogNotFound) {
						return fmt.Errorf("get homework state: %w", errHomeworkState)
					}
				}
				if errHomeworkState == nil {
					return c.Send("You must first complete or cancel the creation of your homework.")
				}

				if ok := inviteManager.IsActive(id); ok {
					return c.Send("You must first complete or cancel the student invitation creation.")
				}

				_, errLessonState := lessonCreationManager.GetState(id)
				if errLessonState != nil {
					if !errors.Is(errLessonState, ErrDialogNotFound) {
						return fmt.Errorf("get lesson state: %w", errLessonState)
					}
				}

				if errLessonState == nil {
					return c.Send("You are already creating a lesson. Please complete or cancel it first.")
				}

				lessonCreationManager.Start(id)

				return c.Send("Please enter the student's Telegram ID.", menu)
			case "lesson_platform":
				menu := &tele.ReplyMarkup{}
				cancelBtn := menu.Data("Cancel", "lesson_cancel")

				menu.Inline(
					menu.Row(cancelBtn),
				)

				if callbackPayload != "Zoom" &&
					callbackPayload != "Google Meet" &&
					callbackPayload != "Yandex Telemost" {
					return c.Send("Invalid platform")
				}

				if err := lessonCreationManager.UpdatePlatform(
					id,
					callbackPayload,
					LessonStepWaitingURL,
				); err != nil {
					if errors.Is(err, ErrDialogNotFound) {
						return c.Send("Please start by running /create_lesson.")
					}
					return fmt.Errorf("update platform: %w", err)
				}

				return c.Edit("Please enter the meeting URL.", menu)
			case "create_homework":
				menu := &tele.ReplyMarkup{}
				cancelBtn := menu.Data("Cancel", "homework_cancel")

				menu.Inline(
					menu.Row(cancelBtn),
				)

				_, err := lessonCreationManager.GetState(id)
				if err != nil {
					if !errors.Is(err, ErrDialogNotFound) {
						return fmt.Errorf("get lesson state: %w", err)
					}
				}
				if err == nil {
					return c.Send("You must first complete or cancel the creation of your lesson.")
				}

				_, errHomeworkState := homeworkCreationManager.GetState(id)
				if errHomeworkState != nil {
					if !errors.Is(errHomeworkState, ErrDialogNotFound) {
						return fmt.Errorf("get homework state: %w", errHomeworkState)
					}
				}
				if errHomeworkState == nil {
					return c.Send("You are already creating homework. Please complete or cancel it first.")
				}

				if ok := inviteManager.IsActive(id); ok {
					return c.Send("You must first complete or cancel the student invitation creation.")
				}

				homeworkCreationManager.Start(id)
				return c.Send("Please enter the student's Telegram ID.", menu)
			case "homework_confirm":
				menu := &tele.ReplyMarkup{}
				state, err := homeworkCreationManager.BeginCreation(adminTelegramID)
				if err != nil {
					if errors.Is(err, ErrDialogNotFound) {
						return c.Send("Please start by running /create_homework.")
					}
					if errors.Is(err, ErrInvalidDialogStep) {
						return c.Send("This homework is no longer awaiting confirmation.")
					}
					return fmt.Errorf("begin homework creation: %w", err)
				}

				homeworkDomain := domain.NewHomework(
					state.StudentID,
					state.Title,
					state.Description,
					state.DueAt,
				)

				homework, err := homeworkService.CreateHomework(
					ctx,
					homeworkDomain,
				)
				if err != nil {
					errReturnToConfirm := homeworkCreationManager.ReturnToConfirmation(
						adminTelegramID,
					)

					if errReturnToConfirm != nil {
						return fmt.Errorf(
							"create homework: %w",
							errors.Join(err, errReturnToConfirm),
						)
					}
					return fmt.Errorf("create homework: %w", err)
				}
				homeworkCreationManager.FinishCreation(adminTelegramID)

				deadlineText := homeworkDeadlineLabel(cfg, homework.DueAt)
				b.notifyStudent(
					ctx, studentService, homework.StudentID,
					fmt.Sprintf(
						"Your tutor assigned new English homework.\n\nTitle: %s\nDescription: %s\nDeadline: %s",
						homework.Title, homework.Description, deadlineText,
					),
				)

				message := fmt.Sprintf(
					"The homework was successfully created!\n\n"+
						"Title: %s\n"+
						"Description: %s\n"+
						"Deadline: %s",
					homework.Title,
					homework.Description,
					deadlineText,
				)

				return c.Edit(message, menu)
			case "homework_cancel":
				menu := &tele.ReplyMarkup{}

				state, err := homeworkCreationManager.GetState(adminTelegramID)
				if err != nil {
					if errors.Is(err, ErrDialogNotFound) {
						return c.Send("There is no active homework operation to cancel.", menu)
					}
					return fmt.Errorf("get state: %w", err)
				}

				if err := homeworkCreationManager.CancelDialog(
					adminTelegramID,
				); err != nil {
					if errors.Is(err, ErrDialogNotFound) {
						return c.Send("There is no active homework operation to cancel.")
					}
					if errors.Is(err, ErrInvalidDialogStep) {
						return c.Send("This homework operation is already being processed and cannot be cancelled.")
					}
					return fmt.Errorf("begin homework cancel: %w", err)
				}

				if state.IsEditing {
					return c.Edit("Homework editing was cancelled.", menu)
				} else {
					return c.Edit("The homework creation was cancelled.", menu)
				}
			case "lesson_confirm":
				menu := &tele.ReplyMarkup{}
				state, err := lessonCreationManager.BeginCreation(adminTelegramID)
				if err != nil {
					if errors.Is(err, ErrDialogNotFound) {
						return c.Send("Please start by running /create_lesson.")
					}
					if errors.Is(err, ErrInvalidDialogStep) {
						return c.Send("This lesson is no longer awaiting confirmation.")
					}
					return fmt.Errorf("begin lesson creation: %w", err)
				}

				lessonDomain := domain.NewLesson(
					state.StudentID,
					state.Date,
					state.Platform,
					state.URL,
				)

				lesson, err := lessonService.CreateLesson(ctx, lessonDomain)
				if err != nil {
					errReturnToConfirm := lessonCreationManager.ReturnToConfirmation(adminTelegramID)

					if errReturnToConfirm != nil {
						return fmt.Errorf(
							"create lesson: %w",
							errors.Join(err, errReturnToConfirm),
						)
					}
					if errors.Is(err, domain.ErrDuplicateLesson) {
						return c.Send("You already have an active lesson scheduled for this student at this time.")
					}

					return fmt.Errorf("create lesson: %w", err)
				}

				lessonCreationManager.LessonFinish(adminTelegramID)

				b.notifyStudent(
					ctx, studentService, lesson.StudentID,
					fmt.Sprintf(
						"Your tutor scheduled a new English lesson.\n\nDate: %s\nPlatform: %s\nMeeting URL: %s",
						lesson.DateTime.In(cfg.TimeZone).Format("02-01-2006 15:04"),
						lesson.Platform,
						lesson.URL,
					),
				)
				lesson.DateTime = lesson.DateTime.In(cfg.TimeZone)

				message := fmt.Sprintf(
					"The lesson was successfully created\n\n"+
						"Student database ID: %d\n"+
						"Date: %s\n"+
						"Platform: %s\n"+
						"Meeting URL: %s",
					lesson.StudentID,
					lesson.DateTime.Format("02-01-2006 15:04"),
					lesson.Platform,
					lesson.URL,
				)

				return c.Edit(message, menu)
			case "lesson_cancel":
				menu := &tele.ReplyMarkup{}
				if err := lessonCreationManager.CancelDialog(adminTelegramID); err != nil {
					if errors.Is(err, ErrDialogNotFound) {
						return c.Send("Please start by running /create_lesson.")
					}

					if errors.Is(err, ErrInvalidDialogStep) {
						return c.Send("invalid step")
					}
					log.Printf("cancel dialog: %v", err)
					return c.Send("invalid error")
				}

				return c.Edit("The lesson creation was cancelled.", menu)
			case "start_confirm":
				menu := &tele.ReplyMarkup{}
				idLesson, err := strconv.ParseInt(callbackPayload, 10, 64)
				if err != nil {
					return c.Send("Invalid lesson ID. Please enter a valid numeric ID.")
				}

				if idLesson <= 0 {
					return c.Send("Lesson ID must be a positive number.")
				}

				startedLesson, err := lessonService.StartLesson(ctx, idLesson)
				if err != nil {
					if errors.Is(err, domain.ErrNotFound) {
						return c.Edit("Lesson not found", menu)
					}

					if errors.Is(err, domain.ErrInvalidArgument) {
						return c.Edit("Cannot start lesson in its current status", menu)
					}

					if errors.Is(err, domain.ErrConflict) {
						return c.Edit("This lesson has changed or is no longer available. Please run /today to refresh.", menu)
					}

					return fmt.Errorf("lesson start: %w", err)
				}
				b.notifyStudent(ctx, studentService, startedLesson.StudentID, "Your English lesson has started.")

				return b.editTodayLessons(ctx, c, lessonService, cfg)
			case "finish_confirm":
				menu := &tele.ReplyMarkup{}
				idLesson, err := strconv.ParseInt(callbackPayload, 10, 64)
				if err != nil {
					return c.Send("Invalid lesson ID. Please enter a valid numeric ID.")
				}

				if idLesson <= 0 {
					return c.Send("Lesson ID must be a positive number.")
				}

				finishedLesson, err := lessonService.FinishLesson(ctx, idLesson)
				if err != nil {
					if errors.Is(err, domain.ErrNotFound) {
						return c.Edit("Lesson not found", menu)
					}

					if errors.Is(err, domain.ErrInvalidArgument) {
						return c.Edit("Cannot finish lesson in its current status", menu)
					}

					if errors.Is(err, domain.ErrConflict) {
						return c.Edit("This lesson has changed or is no longer available. Please run /today to refresh.", menu)
					}

					return fmt.Errorf("lesson finish: %w", err)
				}
				b.notifyStudent(ctx, studentService, finishedLesson.StudentID, "Your English lesson has been marked as completed.")

				return b.editTodayLessons(ctx, c, lessonService, cfg)
			case "cancel_confirm":
				menu := &tele.ReplyMarkup{}

				cancelYesBtn := menu.Data("Yes, cancel", "cancel_yes", callbackPayload)
				cancelNoBtn := menu.Data("No, go back", "cancel_no", callbackPayload)

				menu.Inline(
					menu.Row(cancelYesBtn, cancelNoBtn),
				)

				return c.Edit("Are you sure you want to cancel the lesson?", menu)
			case "cancel_yes":
				menu := &tele.ReplyMarkup{}
				idLesson, err := strconv.ParseInt(callbackPayload, 10, 64)
				if err != nil {
					return c.Edit("Invalid lesson ID. Please enter a valid numeric ID.", menu)
				}

				if idLesson <= 0 {
					return c.Edit("Lesson ID must be a positive number.", menu)
				}

				cancelledLesson, err := lessonService.CancelLesson(ctx, idLesson)
				if err != nil {
					if errors.Is(err, domain.ErrNotFound) {
						return c.Edit("Lesson not found", menu)
					}

					if errors.Is(err, domain.ErrInvalidArgument) {
						return c.Edit("Cannot cancel lesson in its current status", menu)
					}

					if errors.Is(err, domain.ErrConflict) {
						return c.Edit("This lesson has changed or is no longer available. Please run /today to refresh.", menu)
					}

					return fmt.Errorf("lesson cancel: %w", err)
				}

				b.notifyStudent(
					ctx,
					studentService,
					cancelledLesson.StudentID,
					"Your English lesson has been cancelled by your tutor. Please contact your tutor if you need to arrange a new time.",
				)
				return b.editTodayLessons(ctx, c, lessonService, cfg)
			case "cancel_no":
				return b.editTodayLessons(ctx, c, lessonService, cfg)
			case "student_invite_approve":
				idInvite, err := strconv.ParseInt(callbackPayload, 10, 64)
				if err != nil {
					return c.Send("Invalid invite ID. Please enter a valid numeric ID.")
				}

				if idInvite <= 0 {
					return c.Send("Invite ID must be positive.")
				}

				student, err := studentInviteService.ApproveInvite(
					ctx,
					idInvite,
				)
				if err != nil {
					if errors.Is(err, domain.ErrInviteUnavailable) {
						return c.Send("Application has already been processed or is no longer awaiting a decision.")
					}

					if errors.Is(err, domain.ErrAlreadyExists) {
						return c.Send("student with this Telegram ID already exists.")
					}
					return fmt.Errorf("approve invite: %w", err)
				}
				if _, notifyErr := b.Send(
					tele.ChatID(student.TelegramID),
					"Your registration request has been approved. You can now use the bot.",
				); notifyErr != nil {
					log.Printf("notify student about registration approval: %v", notifyErr)
				}

				response := fmt.Sprintf(
					"The student has been successfully registered\n\n"+
						"Telegram ID: %d\n"+
						"Student name: %s\n"+
						"Active: %t\n",
					student.TelegramID,
					student.Name,
					student.IsActive,
				)
				pending, err := studentInviteService.GetPendingInvites(ctx)
				if err != nil {
					return fmt.Errorf("refresh pending registration requests: %w", err)
				}
				listMessage, menu := buildPendingInvitesMessage(pending, cfg)
				return c.Edit(response+"\n"+listMessage, menu)
			case "student_invite_reject":
				idInvite, err := strconv.ParseInt(callbackPayload, 10, 64)
				if err != nil {
					return c.Send("Invalid invite ID. Please enter a valid numeric ID.")
				}

				if idInvite <= 0 {
					return c.Send("Invite ID must be positive.")
				}

				invite, err := studentInviteService.RejectInvite(
					ctx,
					idInvite,
				)
				if err != nil {
					if errors.Is(err, domain.ErrInviteUnavailable) {
						return c.Send("Application has already been processed or is no longer awaiting a decision.")
					}

					return fmt.Errorf("reject invite: %w", err)
				}

				if invite.RequesterTelegramID != nil {
					if _, notifyErr := b.Send(
						tele.ChatID(*invite.RequesterTelegramID),
						"Your registration request was declined. Please contact your tutor if you have questions.",
					); notifyErr != nil {
						log.Printf("notify student about registration rejection: %v", notifyErr)
					}
				}

				response := fmt.Sprintf(
					"Registration request rejected\n\n"+
						"Invite ID: %d\n"+
						"Student name: %s\n",
					invite.ID,
					invite.StudentName,
				)
				pending, err := studentInviteService.GetPendingInvites(ctx)
				if err != nil {
					return fmt.Errorf("refresh pending registration requests: %w", err)
				}
				listMessage, menu := buildPendingInvitesMessage(pending, cfg)
				return c.Edit(response+"\n"+listMessage, menu)
			case "students_list":
				students, err := studentService.GetStudents(ctx, true)
				if err != nil {
					return fmt.Errorf("get students: %w", err)
				}

				msg, menu := buildStudentsMessage(students)
				if len(students) == 0 {
					return c.Edit("You don't have any active students yet", menu)
				}

				return c.Edit(msg, menu)
			case "student_deactivate":
				studentID, err := strconv.ParseInt(callbackPayload, 10, 64)
				if err != nil {
					return c.Send("Invalid student ID. Please enter a valid numeric ID.")
				}

				if studentID <= 0 {
					return c.Send("student ID must be positive.")
				}

				if _, err := studentService.SetStudentActive(ctx, false, studentID); err != nil {
					if errors.Is(err, domain.ErrNotFound) {
						return c.Send("Student not found")
					}
					return fmt.Errorf("set student active: %w", err)
				}
				b.notifyStudent(ctx, studentService, studentID, "Your student account has been deactivated by your tutor.")

				students, err := studentService.GetStudents(ctx, true)
				if err != nil {
					return fmt.Errorf("get students: %w", err)
				}

				msg, menu := buildStudentsMessage(students)
				if len(students) == 0 {
					return c.Edit("You don't have any active students yet", menu)
				}

				return c.Edit(msg, menu)
			case "inactive_students_list":
				students, err := studentService.GetStudents(ctx, false)
				if err != nil {
					return fmt.Errorf("get students: %w", err)
				}

				msg, menu := buildStudentsActivateMessage(students)
				if len(students) == 0 {
					return c.Edit("You don't have any inactive students yet", menu)
				}

				return c.Edit(msg, menu)
			case "student_activate":
				studentID, err := strconv.ParseInt(callbackPayload, 10, 64)
				if err != nil {
					return c.Send("Invalid student ID. Please enter a valid numeric ID.")
				}

				if studentID <= 0 {
					return c.Send("student ID must be positive.")
				}

				if _, err := studentService.SetStudentActive(ctx, true, studentID); err != nil {
					if errors.Is(err, domain.ErrNotFound) {
						return c.Send("Student not found")
					}
					return fmt.Errorf("set student active: %w", err)
				}
				b.notifyStudent(ctx, studentService, studentID, "Your student account has been reactivated by your tutor.")

				students, err := studentService.GetStudents(ctx, false)
				if err != nil {
					return fmt.Errorf("get students: %w", err)
				}

				msg, menu := buildStudentsActivateMessage(students)

				if len(students) == 0 {
					return c.Edit("You don't have any inactive students yet", menu)
				}

				return c.Edit(msg, menu)
			default:
				return c.Send("Unknown operation")
			}
		} else {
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
		}
	})
}
