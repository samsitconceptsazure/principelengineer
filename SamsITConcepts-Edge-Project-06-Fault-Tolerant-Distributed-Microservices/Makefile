.PHONY: up validate test integration faults outage down purge
up:
	./scripts/deploy.sh
validate:
	./scripts/validate.sh
test:
	cd backend && go vet ./... && go test -race ./...
	cd frontend && npm ci && npm test && npm run build
integration:
	./scripts/integration.sh
faults:
	./scripts/faults.sh
outage:
	./scripts/outage.sh
down:
	./scripts/cleanup.sh
purge:
	./scripts/cleanup.sh --purge
