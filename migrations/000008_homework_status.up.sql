ALTER TABLE public.homeworks
    ADD COLUMN status TEXT NOT NULL DEFAULT 'pending',
    ADD COLUMN submitted_at TIMESTAMPTZ,
    ADD COLUMN reviewed_at TIMESTAMPTZ,
    ADD CONSTRAINT homeworks_status_check
        CHECK (status IN ('pending', 'submitted', 'reviewed')),
    ADD CONSTRAINT homeworks_status_timestamps_check
        CHECK (
            (status = 'pending' AND submitted_at IS NULL AND reviewed_at IS NULL)
            OR
            (status = 'submitted' AND submitted_at IS NOT NULL AND reviewed_at IS NULL)
            OR
            (status = 'reviewed' AND submitted_at IS NOT NULL AND reviewed_at IS NOT NULL)
        );
