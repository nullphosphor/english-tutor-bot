DROP INDEX IF EXISTS public.homeworks_pending_reminders_by_due_idx;

ALTER TABLE public.homeworks
    DROP COLUMN IF EXISTS reminder_24h_student_sent_at,
    DROP COLUMN IF EXISTS reminder_24h_tutor_sent_at,
    DROP COLUMN IF EXISTS reminder_1h_student_sent_at,
    DROP COLUMN IF EXISTS reminder_1h_tutor_sent_at;
