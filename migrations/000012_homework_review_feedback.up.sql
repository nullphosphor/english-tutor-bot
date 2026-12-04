ALTER TABLE public.homeworks
    ADD COLUMN review_feedback TEXT NOT NULL DEFAULT ''
    CHECK (char_length(review_feedback) <= 2000);
