include .env
export

export PROJECT_ROOT = $(shell pwd)

env-up:
	@docker compose up -d checklist-postgres

env-down:
	@docker compose down checklist-postgres

env-cleanup:
	@read -p "Do you want to clean up the volume files? (y/N): " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down checklist-postgres port-forwarder && \
		rm -rf ${PROJECT_ROOT}/pgdata && \
		echo "Volume files are cleaned up."; \
	else \
		echo "Cleanup cancelled."; \
	fi

migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "The seq parameter must be nonempty. Example: make migrate-creste seq=init"; \
		exit 1; \
	fi; \
		docker compose run --rm --user "$$(id -u):$$(id -g)" checklist-postgres-migrate \
		create -ext sql -dir /migrations -seq "$(seq)"

migrate-up:
	@$(MAKE) migrate-action action=up

migrate-down:
	@$(MAKE) migrate-action action=down
	
migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "The action parameter must be nonempty. Example: make migrate-action action=up"; \
		exit 1; \
	fi; \
	docker compose run --rm checklist-postgres-migrate \
		-path /migrations \
		-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@checklist-postgres:5432/${POSTGRES_DB}?sslmode=disable \
		"$(action)" $(migration_version)

env-port-forward:
	@docker compose up -d port-forwarder

env-port-close:
	@docker compose down port-forwarder

checklist-run:
	@export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
	export POSTGRES_HOST=127.0.0.1 && \
	go mod tidy && \
	go run ${PROJECT_ROOT}/cmd/checklist/main.go