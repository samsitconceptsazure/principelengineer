.PHONY: up verify test outage crash logs down purge
up:
	bash scripts/deploy.sh
verify:
	bash scripts/validate.sh
test:
	bash scripts/integration.sh
	cd frontend && npm ci && npm test && npm run build
outage:
	bash scripts/outage.sh
crash:
	bash scripts/crash-recovery.sh
logs:
	docker compose logs -f api worker inventory payment
down:
	bash scripts/cleanup.sh
purge:
	bash scripts/cleanup.sh --purge
