ALTER TABLE public.lessons
    ADD COLUMN reminder_24h_student_sent_at TIMESTAMPTZ,
    ADD COLUMN reminder_24h_tutor_sent_at TIMESTAMPTZ,
    ADD COLUMN reminder_1h_student_sent_at TIMESTAMPTZ,
    ADD COLUMN reminder_1h_tutor_sent_at TIMESTAMPTZ;

CREATE INDEX lessons_pending_reminders_by_time_idx
ON public.lessons (date_time)
WHERE status = 'scheduled'
    AND (
        reminder_24h_student_sent_at IS NULL
        OR reminder_24h_tutor_sent_at IS NULL
        OR reminder_1h_student_sent_at IS NULL
        OR reminder_1h_tutor_sent_at IS NULL
    );
