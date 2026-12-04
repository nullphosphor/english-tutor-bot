DROP TABLE IF EXISTS public.homework_reminder_retries;
DROP TABLE IF EXISTS public.lesson_reminder_retries;

ALTER TABLE public.lessons
DROP CONSTRAINT IF EXISTS lessons_timestamps_consistent;

ALTER TABLE public.homeworks
DROP CONSTRAINT IF EXISTS homeworks_version_positive;

DROP INDEX IF EXISTS public.homeworks_student_created_idx;
CREATE INDEX homeworks_student_id_idx ON public.homeworks (student_id);

DROP INDEX IF EXISTS public.student_invites_pending_idx;
DROP INDEX IF EXISTS public.lessons_datetime_idx;
DROP INDEX IF EXISTS public.student_invites_one_pending_per_user_idx;
