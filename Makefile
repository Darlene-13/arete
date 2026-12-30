SQLC  := go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0
TEMPL := go run github.com/a-h/templ/cmd/templ@v0.3.1118
ENV   := set -a; [ ! -f .env ] || . ./.env; set +a;

.PHONY: db run migrate generate css test check

db:
	docker compose up -d --wait
migrate:
	$(ENV) go run ./cmd/migrate
run:
	$(ENV) go run ./cmd/server
generate:
	$(SQLC) generate
	$(TEMPL) fmt internal/web/views
	$(TEMPL) generate
css:
	cd web && npm ci && npm run vendor && npm run css
test:
	go test -race ./...
check:
	$(MAKE) generate css
	git diff --exit-code
