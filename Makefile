SQLC  := go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0
TEMPL := go run github.com/a-h/templ/cmd/templ@v0.3.1118
LINT  := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

.PHONY: local db run migrate generate css test lint check

LOCAL := APP_ENV=development PORT=3000 DATABASE_URL=postgres://arete:arete@127.0.0.1:5433/arete DATABASE_URL_UNPOOLED=

local: db
	$(LOCAL) go run ./cmd/migrate
	$(LOCAL) go run ./cmd/server
db:
	docker compose up -d --wait
migrate:
	go run ./cmd/migrate
run:
	go run ./cmd/server
generate:
	$(SQLC) generate
	$(TEMPL) fmt internal/templates
	$(TEMPL) generate
css:
	cd web && npm ci && npm run vendor && npm run css
test:
	go test -race ./...
lint:
	$(LINT) run
check:
	$(MAKE) generate css
	git diff --exit-code
