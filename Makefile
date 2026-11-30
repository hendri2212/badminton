GO_LDFLAGS=-ldflags="-linkmode=external"

.PHONY: migrate-up migrate-down migrate-status seed reset-db backend frontend build-backend build-frontend

reset-db:
	rm -f backend/data/badminton.db backend/data/badminton.db-shm backend/data/badminton.db-wal
	$(MAKE) migrate-up
	$(MAKE) seed

migrate-up:
	cd backend && go run $(GO_LDFLAGS) ./cmd/migrate -action=up

migrate-down:
	cd backend && go run $(GO_LDFLAGS) ./cmd/migrate -action=down -steps=1

migrate-status:
	cd backend && go run $(GO_LDFLAGS) ./cmd/migrate -action=status

seed:
	cd backend && go run $(GO_LDFLAGS) ./cmd/seed

backend:
	cd backend && go run $(GO_LDFLAGS) ./cmd/api

frontend:
	cd frontend && npm run serve

build-backend:
	cd backend && go build $(GO_LDFLAGS) -o bin/api ./cmd/api && (uname -s | grep -q Darwin && codesign -s - --force bin/api || true)

build-frontend:
	cd frontend && npm run build
