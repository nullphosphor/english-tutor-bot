-- Additional constraints and indexes for stable pagination and registration safety.
CREATE UNIQUE INDEX student_invites_one_pending_per_user_idx
ON public.student_invites (requester_telegram_id)
WHERE status = 'pending' AND requester_telegram_id IS NOT NULL;

CREATE INDEX student_invites_pending_idx
ON public.student_invites (requested_at ASC, id ASC)
WHERE status = 'pending';

CREATE INDEX lessons_datetime_idx
ON public.lessons (date_time, id);

DROP INDEX IF EXISTS public.homeworks_student_id_idx;
CREATE INDEX homeworks_student_created_idx
ON public.homeworks (student_id, created_at DESC, id DESC);

ALTER TABLE public.homeworks
ADD CONSTRAINT homeworks_version_positive CHECK (version >= 1);

ALTER TABLE public.lessons
ADD CONSTRAINT lessons_timestamps_consistent CHECK (
    (status = 'scheduled' AND started_at IS NULL AND finished_at IS NULL)
    OR
    (status = 'in_progress' AND started_at IS NOT NULL AND finished_at IS NULL)
    OR
    (status = 'completed' AND started_at IS NOT NULL AND finished_at IS NOT NULL AND finished_at >= started_at)
    OR
    (status = 'cancelled' AND (
        (started_at IS NULL AND finished_at IS NULL)
        OR
        (started_at IS NOT NULL AND finished_at IS NOT NULL AND finished_at >= started_at)
    ))
);

CREATE TABLE public.lesson_reminder_retries (
    lesson_id BIGINT NOT NULL REFERENCES public.lessons(id) ON DELETE CASCADE,
    reminder_type TEXT NOT NULL CHECK (reminder_type IN ('24h', '1h')),
    recipient TEXT NOT NULL CHECK (recipient IN ('student', 'tutor')),
    attempts SMALLINT NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    next_attempt_at TIMESTAMPTZ NOT NULL,
    stopped_at TIMESTAMPTZ,
    last_error TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (lesson_id, reminder_type, recipient)
);

CREATE INDEX lesson_reminder_retries_due_idx
ON public.lesson_reminder_retries (next_attempt_at)
WHERE stopped_at IS NULL;

CREATE TABLE public.homework_reminder_retries (
    homework_id BIGINT NOT NULL REFERENCES public.homeworks(id) ON DELETE CASCADE,
    reminder_type TEXT NOT NULL CHECK (reminder_type IN ('24h', '1h')),
    recipient TEXT NOT NULL CHECK (recipient IN ('student', 'tutor')),
    attempts SMALLINT NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    next_attempt_at TIMESTAMPTZ NOT NULL,
    stopped_at TIMESTAMPTZ,
    last_error TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (homework_id, reminder_type, recipient)
);

CREATE INDEX homework_reminder_retries_due_idx
ON public.homework_reminder_retries (next_attempt_at)
WHERE stopped_at IS NULL;
