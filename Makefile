APP_ENV ?= development
BASE_ENV = .env
ENV_FILE = .env.$(APP_ENV)

ifneq (,$(wildcard $(BASE_ENV)))
	include $(BASE_ENV)
	export
endif

ifneq (,$(wildcard $(ENV_FILE)))
	include $(ENV_FILE)
	export
endif

DB_DSN = mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_DATABASE)?$(DB_PARAMS)
MIGRATION_DSN = $(DB_DSN)&x-migrations-table=schema_migrations
SEED_DSN = $(DB_DSN)&x-migrations-table=seed_migrations

## ---------------------------
## goc commands
## ---------------------------

run:
	go run cmd/app/main.go

secret:
	go run ./cmd/make secret

## ---------------------------
## Migration commands
## ---------------------------

migration-create:
	@if [ -z "$(name)" ]; then \
		echo "missing parameter : name，please use make migration-create name=create_xxx_table"; \
		exit 1; \
	fi
	migrate create -ext sql -dir $(MIGRATION_PATH) -seq $(name)

migration-up:
	@if [ -z "$(MIGRATION_DSN)" ]; then \
		echo "missing MIGRATION_DSN，please check it $(ENV_FILE) or $(BASE_ENV)"; \
		exit 1; \
	fi
	migrate -path=$(MIGRATION_PATH) -database "$(MIGRATION_DSN)" up

migration-down:
	@if [ -z "$(MIGRATION_DSN)" ]; then \
		echo "missing MIGRATION_DSN，please check it $(ENV_FILE) or $(BASE_ENV)"; \
		exit 1; \
	fi
	migrate -path=$(MIGRATION_PATH) -database "$(MIGRATION_DSN)" down 1

migration-version:
	@if [ -z "$(MIGRATION_DSN)" ]; then \
		echo "missing MIGRATION_DSN，please check it $(ENV_FILE) 或 $(BASE_ENV)"; \
		exit 1; \
	fi
	migrate -path=$(MIGRATION_PATH) -database "$(MIGRATION_DSN)" version

migration-reset:
	@if [ -z "$(MIGRATION_DSN)" ]; then \
		echo "missing MIGRATION_DSN，please check it $(ENV_FILE) 或 $(BASE_ENV)"; \
		exit 1; \
	fi
	migrate -path=$(MIGRATION_PATH) -database "$(MIGRATION_DSN)" down -all
	migrate -path=$(MIGRATION_PATH) -database "$(MIGRATION_DSN)" up

## ---------------------------
## Seed Migration commands
## ---------------------------

migration-seed-up:
	@if [ -z "$(SEED_DSN)" ]; then \
		echo "missing SEED_DSN，please check it $(ENV_FILE) or $(BASE_ENV)"; \
		exit 1; \
	fi
	migrate -path=$(SEED_PATH) -database "$(SEED_DSN)" up

migration-seed-down:
	@if [ -z "$(SEED_DSN)" ]; then \
		echo "missing SEED_DSN，please check it $(ENV_FILE) or $(BASE_ENV)"; \
		exit 1; \
	fi
	migrate -path=$(SEED_PATH) -database "$(SEED_DSN)" down 1

migration-seed-version:
	@if [ -z "$(SEED_DSN)" ]; then \
		echo "missing SEED_DSN，please check it $(ENV_FILE) or $(BASE_ENV)"; \
		exit 1; \
	fi
	migrate -path=$(SEED_PATH) -database "$(SEED_DSN)" version

migration-seed-reset:
	@if [ -z "$(SEED_DSN)" ]; then \
		echo "missing SEED_DSN，please check it $(ENV_FILE) or $(BASE_ENV)"; \
		exit 1; \
	fi
	migrate -path=$(SEED_PATH) -database "$(SEED_DSN)" down -all
	migrate -path=$(SEED_PATH) -database "$(SEED_DSN)" up

## ---------------------------
## Code Generation commands
## ---------------------------

generate-handler:
	@if [ -z "$(name)" ]; then \
		echo "Usage: make generate-handler name=<name>"; \
		exit 1; \
	fi
	go run cmd/make/main.go generate handler $(name)

generate-domain:
	@if [ -z "$(name)" ]; then \
		echo "Usage: make generate-domain name=<name>"; \
		exit 1; \
	fi
	go run cmd/make/main.go generate domain $(name)
