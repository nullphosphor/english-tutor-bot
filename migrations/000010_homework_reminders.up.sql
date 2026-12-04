ALTER TABLE public.homeworks
    ADD COLUMN reminder_24h_student_sent_at TIMESTAMPTZ,
    ADD COLUMN reminder_24h_tutor_sent_at TIMESTAMPTZ,
    ADD COLUMN reminder_1h_student_sent_at TIMESTAMPTZ,
    ADD COLUMN reminder_1h_tutor_sent_at TIMESTAMPTZ;

CREATE INDEX homeworks_pending_reminders_by_due_idx
ON public.homeworks (due_at)
WHERE status = 'pending'
    AND due_at IS NOT NULL
    AND (
        reminder_24h_student_sent_at IS NULL
        OR reminder_24h_tutor_sent_at IS NULL
        OR reminder_1h_student_sent_at IS NULL
        OR reminder_1h_tutor_sent_at IS NULL
    );
