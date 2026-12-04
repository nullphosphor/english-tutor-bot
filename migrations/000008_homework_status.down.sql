ALTER TABLE public.homeworks
    DROP CONSTRAINT homeworks_status_timestamps_check,
    DROP CONSTRAINT homeworks_status_check,
    DROP COLUMN reviewed_at,
    DROP COLUMN submitted_at,
    DROP COLUMN status;
