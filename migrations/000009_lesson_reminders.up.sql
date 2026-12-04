ALTER TABLE public.lessons
    ADD COLUMN reminder_24h_student_sent_at TIMESTAMPTZ,
    ADD COLUMN reminder_24h_tutor_sent_at TIMESTAMPTZ,
    ADD COLUMN reminder_1h_student_sent_at TIMESTAMPTZ,
    ADD COLUMN reminder_1h_tutor_sent_at TIMESTAMPTZ;
