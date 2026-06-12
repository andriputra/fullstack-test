.PHONY: help install backend frontend dev test build docker-up docker-down clean

help:
	@echo "Payment Dashboard - available commands:"
	@echo "  make install      Install backend and frontend dependencies"
	@echo "  make backend      Run backend server"
	@echo "  make frontend     Run frontend dev server"
	@echo "  make dev          Run backend and frontend (requires two terminals)"
	@echo "  make test         Run backend and frontend tests"
	@echo "  make build        Build backend binary and frontend assets"
	@echo "  make docker-up    Start full stack with Docker Compose"
	@echo "  make docker-down  Stop Docker Compose stack"
	@echo "  make clean        Remove build artifacts"

install:
	cd backend && go mod download
	cd frontend && npm install

backend:
	cd backend && go run ./cmd/server

frontend:
	cd frontend && npm run dev

test:
	cd backend && go test ./... -v
	cd frontend && npm test

build:
	cd backend && go build -o bin/server ./cmd/server
	cd frontend && npm run generate:api && npm run build

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

clean:
	rm -rf backend/bin backend/data frontend/dist
