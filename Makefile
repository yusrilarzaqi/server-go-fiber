.PHONY: all build run test migrate seed clean

# -- Variables --
include .env

# -- Targets --
all: build

build:
	@echo "Building $(APP_NAME)...."
	@go build -o $(APP_NAME) $(APP_PATH)/api

run: build
	@echo "Starting $(APP_NAME)...."
	@DATABASE_URL=$(DATABASE_URL) JWT_SECRET=$(JWT_SECRET) ./$(APP_NAME)

test:
	@echo "Running tests...."
	@go test -v ./...

migrate:
	@echo "Running migrations...."
	@DATABASE_URL=$(DATABASE_URL) JWT_ACCESS_SECRET=$(JWT_ACCESS_SECRET) go run $(APP_PATH)/migrate/main.go

seed:
	@echo "Seeding data...."
	@DATABASE_URL=$(DATABASE_URL) JWT_ACCESS_SECRET=$(JWT_ACCESS_SECRET) go run $(APP_PATH)/seed/main.go

clean:
	@echo "Cleaning up...."
	@rm -rf $(APP_NAME)
	@go clean

