SHELL := /bin/bash
.PHONY: preflight up validate unit integration test bench logs down purge reseed
preflight:
	./scripts/preflight.sh
up:
	./scripts/deploy.sh
validate:
	./scripts/validate.sh
unit:
	cd backend && go test -race ./...
	cd frontend && npm ci && npm test && npm run build
integration:
	./scripts/integration.sh
test: unit integration validate
bench:
	cd backend && go test ./internal/engine -run '^$$' -bench . -benchmem
logs:
	docker compose logs -f --tail=100 api
down:
	./scripts/cleanup.sh
purge:
	./scripts/cleanup.sh --purge-data
reseed:
	./scripts/reseed.sh
