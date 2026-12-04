ALTER TABLE public.homeworks
    ADD COLUMN submission_text TEXT NOT NULL DEFAULT ''
    CHECK (char_length(submission_text) <= 3500);
