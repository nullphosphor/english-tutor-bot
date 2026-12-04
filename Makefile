COMPOSE ?= docker compose
MIGRATIONS_DIR ?= migrations
STEPS ?= 1

.PHONY: up start down stop restart ps logs
.PHONY: migrate-up migrate-down migrate-down-all migrate-version migrate-create
.PHONY: migrate-up-local migrate-down-local rollback bot-run test vet build check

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

vet:
	go vet ./...

build:
	go build ./...

check: test vet build
