ALTER TABLE public.lessons
    ADD COLUMN reminder_24h_sent_at TIMESTAMPTZ,
    ADD COLUMN reminder_1h_sent_at TIMESTAMPTZ;
