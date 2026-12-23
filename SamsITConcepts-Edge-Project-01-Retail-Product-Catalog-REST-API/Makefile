SHELL := /bin/bash
.PHONY: preflight up db logs validate test unit integration down purge reseed
preflight:
	./scripts/preflight.sh
up:
	./scripts/deploy.sh
db:
	docker compose up -d --wait db
logs:
	docker compose logs -f --tail=100
validate:
	./scripts/validate.sh
unit:
	cd backend && go test -race ./...
	cd frontend && npm ci && npm test && npm run build
integration:
	./scripts/integration.sh
test: unit integration validate
down:
	./scripts/cleanup.sh
purge:
	./scripts/cleanup.sh --purge-data
reseed:
	./scripts/reseed.sh
