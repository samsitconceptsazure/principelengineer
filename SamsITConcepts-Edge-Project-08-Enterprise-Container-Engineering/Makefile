.PHONY: up test integration validate verify persistence outage rollback images down purge
up:
	./scripts/deploy.sh
test:
	cd backend && go vet ./... && go test -race ./...
	cd frontend && npm ci && npm test && npm run build
integration:
	./scripts/integration.sh
validate:
	./scripts/validate.sh
verify:
	./scripts/verify.sh
persistence:
	./scripts/persistence.sh
outage:
	./scripts/outage.sh
rollback:
	./scripts/rollback.sh
images:
	./scripts/image-report.sh
down:
	./scripts/cleanup.sh
purge:
	./scripts/cleanup.sh --purge
