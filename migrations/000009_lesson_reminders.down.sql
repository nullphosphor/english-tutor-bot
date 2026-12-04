DROP INDEX IF EXISTS public.lessons_pending_reminders_by_time_idx;

ALTER TABLE public.lessons
    DROP COLUMN reminder_24h_student_sent_at,
    DROP COLUMN reminder_24h_tutor_sent_at,
    DROP COLUMN reminder_1h_student_sent_at,
    DROP COLUMN reminder_1h_tutor_sent_at;
