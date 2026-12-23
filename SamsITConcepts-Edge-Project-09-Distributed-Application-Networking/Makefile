.PHONY: certs up test integration validate network tls failover down purge
certs:
	./scripts/certs.sh
up:
	./scripts/deploy.sh
test:
	cd backend && go vet ./... && go test -race ./...
	cd frontend && npm ci && npm test && npm run build
integration:
	./scripts/integration.sh
validate:
	./scripts/validate.sh
network:
	./scripts/network.sh
tls:
	./scripts/tls.sh
failover:
	./scripts/failover.sh
down:
	./scripts/cleanup.sh
purge:
	./scripts/cleanup.sh --purge
.PHONY: partition
partition:
	./scripts/partition.sh
