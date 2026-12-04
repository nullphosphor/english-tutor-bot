COMPOSE ?= docker compose
MIGRATIONS_DIR ?= migrations
STEPS ?= 1
BACKUP_DIR ?= backups
BACKUP_FILE ?=

.PHONY: up start down stop restart ps logs
.PHONY: migrate-up migrate-down migrate-down-all migrate-version migrate-create
.PHONY: migrate-up-local migrate-down-local rollback bot-run test race-test vet build check
.PHONY: db-backup db-restore

# Build the bot image, apply pending migrations, and start PostgreSQL + bot.
up:
	$(COMPOSE) up -d --build

start: up

# Stop and remove containers. The PostgreSQL named volume is preserved.
down:
	$(COMPOSE) down

stop: down

restart:
	$(COMPOSE) up -d --build --force-recreate

ps:
	$(COMPOSE) ps

logs:
	$(COMPOSE) logs -f --tail=100 bot

# Apply pending migrations to the Docker Compose PostgreSQL database.
# The same migrations are also applied automatically by "make up".
migrate-up:
	$(COMPOSE) run --rm migrate up

# Roll back the latest N migrations in the Compose database.
# Stop the bot first so it cannot use a schema being rolled back.
# Usage: make migrate-down [STEPS=1]
migrate-down:
	@case "$(STEPS)" in ''|*[!0-9]*) echo "STEPS must be a positive integer"; exit 1 ;; esac
	@if [ "$(STEPS)" -eq 0 ]; then echo "STEPS must be greater than zero"; exit 1; fi
	$(COMPOSE) stop bot
	$(COMPOSE) run --rm migrate down $(STEPS)

rollback: migrate-down

# Roll back every migration. Requires explicit confirmation.
migrate-down-all:
	@printf "WARNING: this rolls back ALL migrations in the Compose database. Continue? [y/N]: "; \
	read -r answer; \
	case "$$answer" in \
		y|Y) $(COMPOSE) stop bot && $(COMPOSE) run --rm migrate down ;; \
		*) echo "Migration rollback canceled" ;; \
	esac

migrate-version:
	$(COMPOSE) run --rm migrate version

# Create sequential migration files using golang-migrate installed on the host.
# Usage: make migrate-create name=add_student_email
migrate-create:
	@if [ -z "$(name)" ]; then \
		echo "Usage: make migrate-create name=migration_name"; \
		exit 1; \
	fi
	@command -v migrate >/dev/null 2>&1 || { echo "Install golang-migrate CLI to create migrations"; exit 1; }
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)

# Targets for PostgreSQL managed outside Docker Compose.
# DATABASE_URL is read from the shell environment or .env.
migrate-up-local:
	@DATABASE_URL="$(DATABASE_URL)"; \
	if [ -z "$DATABASE_URL" ] && [ -f .env ]; then set -a; . ./.env; set +a; fi; \
	if [ -z "${DATABASE_URL:-}" ]; then echo "DATABASE_URL is not set"; exit 1; fi; \
	migrate -path $(MIGRATIONS_DIR) -database "$DATABASE_URL" up

migrate-down-local:
	@DATABASE_URL="$(DATABASE_URL)"; \
	if [ -z "$DATABASE_URL" ] && [ -f .env ]; then set -a; . ./.env; set +a; fi; \
	if [ -z "${DATABASE_URL:-}" ]; then echo "DATABASE_URL is not set"; exit 1; fi; \
	case "$(STEPS)" in ''|*[!0-9]*) echo "STEPS must be a positive integer"; exit 1 ;; esac; \
	if [ "$(STEPS)" -eq 0 ]; then echo "STEPS must be greater than zero"; exit 1; fi; \
	migrate -path $(MIGRATIONS_DIR) -database "$DATABASE_URL" down $(STEPS)

# Run the bot directly. The application loads .env itself.
bot-run:
	go run ./cmd/bot

test:
	go test ./...

race-test:
	go test -race ./...

vet:
	go vet ./...

build:
	go build ./...

check: test race-test vet build


# Create a compressed, consistent PostgreSQL backup on the host.
db-backup:
	@set -eu; \
	mkdir -p "$(BACKUP_DIR)"; \
	file="$(BACKUP_DIR)/english-tutor-$(date -u +%Y%m%dT%H%M%SZ).dump"; \
	if $(COMPOSE) exec -T postgres sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' > "$file"; then \
		if [ ! -s "$file" ]; then rm -f "$file"; echo "Database backup is empty" >&2; exit 1; fi; \
		echo "Database backup created: $file"; \
	else \
		rm -f "$file"; echo "Database backup failed" >&2; exit 1; \
	fi

# Restore a custom-format backup. This replaces the current database contents.
# Usage: make db-restore BACKUP_FILE=backups/english-tutor-YYYYMMDDTHHMMSSZ.dump
db-restore:
	@if [ -z "$(BACKUP_FILE)" ] || [ ! -s "$(BACKUP_FILE)" ]; then \
		echo "Usage: make db-restore BACKUP_FILE=path/to/backup.dump"; exit 1; \
	fi
	@printf "WARNING: this will replace all current database contents. Type 'restore' to continue: "; \
	read -r answer; \
	if [ "$$answer" != "restore" ]; then echo "Restore canceled"; exit 1; fi; \
	set -e; \
	$(COMPOSE) stop bot; \
	if $(COMPOSE) exec -T postgres sh -c 'pg_restore -U "$$POSTGRES_USER" -d "$$POSTGRES_DB" --clean --if-exists --no-owner --no-acl' < "$(BACKUP_FILE)"; then \
		$(COMPOSE) start bot; echo "Database restored from $(BACKUP_FILE)"; \
	else \
		$(COMPOSE) start bot; echo "Restore failed; bot restarted"; exit 1; \
	fi
