.PHONY: build test lint dev-backend dev-frontend

build:
	cd frontend && npm ci && npm run build
	mkdir -p backend/internal/web/dist
	find backend/internal/web/dist -mindepth 1 ! -name .gitkeep -delete
	cp -R frontend/dist/. backend/internal/web/dist/
	cd backend && go build -o ../open-thread ./cmd/server

test:
	cd backend && go test -race ./...

lint:
	cd frontend && npm run lint
	cd backend && go vet ./...

dev-backend:
	cd backend && go run ./cmd/server

dev-frontend:
	cd frontend && npm run dev
