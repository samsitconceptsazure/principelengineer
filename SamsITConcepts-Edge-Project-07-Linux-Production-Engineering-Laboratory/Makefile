.PHONY: up validate test integration diagnostics load outage down purge
up:
	./scripts/deploy.sh
validate:
	./scripts/validate.sh
test:
	cd backend && go vet ./... && go test -race ./...
	cd frontend && npm ci && npm test && npm run build
integration:
	./scripts/integration.sh
diagnostics:
	./scripts/diagnostics.sh
load:
	./scripts/load-tests.sh
outage:
	./scripts/outage.sh
down:
	./scripts/cleanup.sh
purge:
	./scripts/cleanup.sh --purge
