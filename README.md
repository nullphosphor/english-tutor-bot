# English Tutor Bot

[![Go CI](https://github.com/nullphosphor/english-tutor-bot/actions/workflows/ci.yml/badge.svg)](https://github.com/nullphosphor/english-tutor-bot/actions/workflows/ci.yml)

A Telegram bot designed to help English tutors manage students, schedule lessons, and assign homework.

The project provides separate interfaces for tutors and students, with PostgreSQL as the persistent storage layer. It can be run locally or deployed using Docker Compose.

## Features

### Tutor

- **Student management** — view active and inactive students, activate or deactivate accounts, and rename students.
- **Student invitations** — generate registration links with a 24-hour expiration period.
- **Registration approval** — review pending registration requests from the tutor menu, approve or reject them, and notify students of the decision.
- **Tutor statistics** — view active/inactive students, pending registrations, upcoming lessons, submitted homework, and overdue assignments.
- **Lesson scheduling** — create lessons with a date, time, meeting platform, and meeting URL.
- **Lesson lifecycle management** — start, finish, and cancel scheduled lessons.
- **Schedule management** — view today's lessons or the upcoming 7 days, start, finish, cancel, and reschedule lessons.
- **Lesson reminders** — send reminders to both tutor and student around 24 hours and 1 hour before a scheduled lesson.
- **Homework management** — assign homework, set optional deadlines, edit assignments, and delete pending assignments.
- **Homework review** — track pending, submitted, and tutor-reviewed assignments; receive notifications when students submit their work and leave written feedback with `/review_homework`.
- **Homework deadline reminders** — notify the student and tutor around 24 hours and 1 hour before a deadline; delivery is tracked independently for each recipient.
- **Paginated homework lists** — keep long assignment lists within Telegram's message-size limit.

### Student

- **Registration** — join the bot through an invitation link and wait for tutor approval.
- **Upcoming lessons** — view scheduled lessons and meeting details in pages, with automatic reminders around 24 hours and 1 hour before each lesson.
- **Homework and progress** — view assignments and deadlines, send a written answer or mark work complete, and see when the tutor has reviewed it. Students can open saved tutor feedback from their homework list. A progress summary shows lesson and homework totals.

## Tech Stack

| Component | Technology |
|---|---|
| Language | Go 1.27.3 |
| Telegram API | Telebot v4 |
| Database | PostgreSQL 19 |
| PostgreSQL driver | pgx v5 |
| Configuration | godotenv |
| Database migrations | golang-migrate |
| Containerization | Docker, Docker Compose |
| CI | GitHub Actions |

## Architecture

The project separates application logic, domain models, infrastructure adapters, and Telegram handlers.

```text
.
├── cmd/
│   └── bot/
│       ├── main.go
│       └── Dockerfile
│
├── internal/
│   ├── adapter/
│   │   ├── postgres/
│   │   └── telegram/
│   │
│   ├── app/
│   ├── config/
│   ├── domain/
│   └── service/
│
├── migrations/
├── .github/
│   └── workflows/
│       └── ci.yml
│
├── docker-compose.yaml
├── Makefile
├── go.mod
└── README.md
```

### Main packages

- `cmd/bot` — application entry point.
- `internal/app` — application initialization, dependency wiring, and graceful shutdown.
- `internal/domain` — domain models, validation, and business rules.
- `internal/service` — application-level business logic.
- `internal/adapter/telegram` — Telegram commands, callbacks, menus, and conversation flows.
- `internal/adapter/postgres` — PostgreSQL repositories and connection pool.
- `internal/config` — environment configuration.
- `migrations` — sequential database migrations.

Each deployment is configured for one tutor account and its own PostgreSQL database.

## Getting Started

### Prerequisites

For a local Go installation:

- Go 1.27.3 or compatible version.
- PostgreSQL.
- golang-migrate CLI (only for native PostgreSQL migrations or creating migration files).
- A Telegram bot token from [@BotFather](https://t.me/BotFather).

For Docker deployment:

- Docker Engine.
- Docker Compose plugin.

### 1. Clone the repository

```bash
git clone https://github.com/nullphosphor/english-tutor-bot.git
cd english-tutor-bot
```

### 2. Configure environment variables

Create your local environment file:

```bash
cp .env.example .env
```

Configure the variables:

```env
TELEGRAM_BOT_TOKEN=your_telegram_bot_token
ADMIN_TELEGRAM_ID=your_telegram_user_id

DATABASE_URL=postgres://english_tutor:your_password@localhost:5432/english_tutor?sslmode=disable

TIME_ZONE=Europe/Moscow

POSTGRES_USER=english_tutor
POSTGRES_PASSWORD=your_secure_password
POSTGRES_DB=english_tutor
```

| Variable | Description |
|---|---|
| `TELEGRAM_BOT_TOKEN` | Telegram bot token obtained from BotFather. |
| `ADMIN_TELEGRAM_ID` | Telegram user ID of the tutor/administrator. |
| `DATABASE_URL` | PostgreSQL connection string used when running the application directly. |
| `TIME_ZONE` | IANA time zone used for lesson dates and deadlines. Defaults to `UTC`. |
| `POSTGRES_USER` | PostgreSQL username for Docker Compose. Defaults to `english_tutor`. |
| `POSTGRES_PASSWORD` | PostgreSQL password. Required by Docker Compose. |
| `POSTGRES_DB` | PostgreSQL database name. Defaults to `english_tutor`. |

Generate a strong PostgreSQL password with:

```bash
openssl rand -hex 32
```

**Important:** Never commit your `.env` file or expose your Telegram bot token or database credentials.

### 3. Run with Docker Compose

Docker Compose is the recommended way to start the application.

```bash
make up
```

The deployment starts three services:

1. **PostgreSQL** — initializes the database and keeps its data in a named Docker volume.
2. **Migrate** — waits for PostgreSQL to become healthy and applies database migrations.
3. **Bot** — starts after successful migrations.

Check the running services:

```bash
make ps
```

View bot logs:

```bash
make logs
```

Stop the application:

```bash
make down
```

The PostgreSQL data volume is preserved when using `docker compose down`.

To remove the containers and the database volume as well:

```bash
docker compose down -v
```

**Warning:** `docker compose down -v` permanently removes the database volume and its stored data.

### 4. Run locally without Docker

Start PostgreSQL and create the application database.

Configure `DATABASE_URL` in `.env` to point to your local PostgreSQL instance.

Apply migrations to a PostgreSQL instance managed outside Docker Compose:

```bash
make migrate-up-local
```

Run the application:

```bash
make bot-run
```

The application will load its configuration, initialize the PostgreSQL connection pool, register Telegram handlers, and start polling for updates.

## Telegram Commands

| Command | Access | Description |
|---|---|---|
| `/start` | Everyone | Open the appropriate menu based on the user's role. |
| `/help` | Everyone | Show commands and usage guidance for the user's role. |
| `/create_invite <student name>` | Tutor | Generate a student registration invitation. |
| `/create_lesson` | Tutor | Start creating a lesson. |
| `/create_homework` | Tutor | Start assigning homework. |
| `/today` | Tutor | Display today's scheduled lessons. |
| `/stats` | Tutor | Display student, lesson, and homework statistics. |
| `/review_homework <homework ID> <feedback>` | Tutor | Review submitted homework and save written feedback for the student. |
| `/submit_homework <homework ID> <answer>` | Student | Submit a written answer of up to 3500 characters. |
| `/week` | Tutor | Display lessons scheduled over the next 7 days. |
| `/reschedule_lesson <lesson ID> <DD-MM-YYYY HH:MM>` | Tutor | Move a scheduled lesson to a new future date and time. |
| `/rename_student <student ID> <new name>` | Tutor | Change a student's display name. |
| `/cancel` | Tutor | Cancel the active lesson, homework, or invitation creation dialog. |

Most other operations are available through inline keyboard menus.

Interactive lesson, homework, and invitation creation dialogs expire after 30 minutes of inactivity. Use `/cancel` to cancel the current dialog at any time before it starts saving. Start the corresponding command again if a dialog expires.

## Lesson Workflow

When creating a lesson, the tutor provides:

1. Student's Telegram ID.
2. Lesson date and time.
3. Meeting platform.
4. Meeting URL.
5. Confirmation.

Supported meeting platforms:

- Zoom
- Google Meet
- Yandex Telemost

Lesson dates use the following format:

```text
DD-MM-YYYY HH:MM
```

The configured `TIME_ZONE` is used when interpreting and displaying dates. Meeting URLs must be HTTPS links for the selected platform and cannot exceed 2048 bytes. A scheduled lesson can be rescheduled with `/reschedule_lesson`; only scheduled lessons can be moved. Lesson and homework deadline reminders are retried after bot downtime while the relevant time is still in the future.

Lessons have the following lifecycle statuses:

```text
scheduled
    |
    v
in_progress
    |
    v
completed
```

A scheduled or in-progress lesson can also be cancelled. The bot notifies students when lessons are created, rescheduled, started, cancelled, or completed. It sends reminders to the tutor and active student near 24 hours and 1 hour before the lesson. Pending homework with a deadline also triggers reminders to the student and tutor near 24 hours and 1 hour before it is due. Changing a homework deadline resets its reminder delivery state. Delivery is tracked independently for each recipient. Failed sends use persisted exponential backoff (starting at one minute, capped at one hour) and stop after eight attempts; the latest error is retained in the retry table for operational inspection.

## Student Registration Workflow

1. The tutor creates an invitation for a student.
2. The bot generates a registration link that expires after 24 hours.
3. The student opens the link and submits a registration request.
4. The tutor receives the request in Telegram.
5. The tutor approves or rejects the request.
6. Once approved, the student receives access to their personal menu.

Invitation tokens are stored as SHA-256 hashes rather than as plaintext tokens.

## Homework Workflow

1. The tutor assigns homework and optionally sets a deadline. The student receives the assignment details immediately.
2. The student sees the assignment with the `pending` status.
3. The student can mark the assignment as completed from the homework menu or submit a written answer with `/submit_homework <homework ID> <answer>`; its status changes to `submitted`.
4. The tutor receives a Telegram notification and can open the written answer from the homework list.
5. The tutor can mark the assignment as reviewed from the list or use `/review_homework <homework ID> <feedback>` to save written feedback (up to 2000 characters).
6. The status changes to `reviewed`. The student receives the feedback in Telegram and can reopen it from the homework list.

Only the assigned active student can submit homework. Status transitions use optimistic version checks, so repeated or outdated inline-button callbacks cannot submit or review the same assignment twice. Submitted and reviewed assignments can no longer be edited or deleted. Students are notified when homework is assigned, updated, or removed. Pending assignments with deadlines also trigger reminders near 24 hours and 1 hour before they are due.

## Database Migrations

Database schema changes are managed with `golang-migrate`.

Apply pending migrations to the Docker Compose database:

```bash
make migrate-up
```

The normal `make up` command also applies pending migrations before starting the bot.

Roll back the latest migration (the bot is stopped first):

```bash
make migrate-down
```

Roll back multiple migrations:

```bash
make migrate-down STEPS=2
```

Roll back every migration. This requires interactive confirmation:

```bash
make migrate-down-all
```

Check the current migration version:

```bash
make migrate-version
```

For a PostgreSQL instance managed outside Docker Compose, use `make migrate-up-local` or `make migrate-down-local`. These targets require the `migrate` CLI and read `DATABASE_URL` from the shell or `.env`.

Create a new sequential migration (requires the `migrate` CLI):

```bash
make migrate-create name=your_migration_name
```

### Common commands

| Command | Action |
|---|---|
| `make up` | Build the bot, apply pending migrations, and start services. |
| `make down` | Stop and remove containers; preserve the database volume. |
| `make ps` | Show Compose service status. |
| `make logs` | Follow bot logs. |
| `make rollback` | Roll back one migration and stop the bot first. |
| `make test` | Run Go tests. |
| `make check` | Run tests, `go vet`, and build. |
| `make db-backup` | Create a compressed PostgreSQL backup in `backups/`. |
| `make db-restore BACKUP_FILE=...` | Restore a backup after an explicit destructive confirmation. |

`make down` stops containers; it does not roll back database migrations. Use `make migrate-down` for a schema rollback. A migration rollback does not revert Go code. After rolling back, run a compatible application version.

## Database Backups

Create a compressed PostgreSQL backup on the host:

```bash
make db-backup
```

Backup files are written to `backups/` and are excluded from Git. Copy them to storage outside the VPS as well; a backup on the same server does not protect against server or disk loss.

Restore a backup:

```bash
make db-restore BACKUP_FILE=backups/your-backup.dump
```

**Warning:** restoring replaces database objects and data from the selected backup. The command stops the bot, asks for the explicit word `restore`, restores the archive, and starts the bot again. Verify backups periodically by restoring one into a separate test environment.

## Testing

Run the test suite:

```bash
go test ./...
```

Run static analysis:

```bash
go vet ./...
```

Build the application:

```bash
go build ./...
```

PostgreSQL repository integration tests use the `TEST_DATABASE_URL` environment variable.

When `TEST_DATABASE_URL` is not configured, PostgreSQL integration tests are skipped. To run them locally, explicitly opt in to destructive test database setup:

```bash
TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/english_tutor_test?sslmode=disable" \
ALLOW_DESTRUCTIVE_TEST_DATABASE=1 \
go test ./...
```

The test database name must end in `_test`. If `DATABASE_URL` is also set, the test helper verifies that it does not point to the same PostgreSQL host, port, and database.

**Important:** Integration tests drop and recreate the application's tables in the database specified by `TEST_DATABASE_URL`. Use a dedicated, disposable test database. Never point `TEST_DATABASE_URL` at a database containing data you need to keep. The destructive setup requires the explicit `ALLOW_DESTRUCTIVE_TEST_DATABASE=1` opt-in.

GitHub Actions checks Go formatting, runs the test suite with and without the race detector, runs `go vet`, builds the application and Docker image, and validates operational Make targets for pushes and pull requests. Its workflow provisions a separate PostgreSQL service for integration tests.

## Deployment

For continuous operation, deploy the application on an always-on Linux server or VPS with Docker Engine and Docker Compose installed.

The Compose configuration includes:

- PostgreSQL health checks.
- Automatic database migrations before bot startup.
- Persistent PostgreSQL storage.
- Container restart policies.
- Graceful bot shutdown.

The application can also be stopped and restarted without manually managing the database migration process.

## License

This project is licensed under the [MIT License](LICENSE).
