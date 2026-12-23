.PHONY: up verify faults test duplicate replay outage logs down purge
up:
	bash scripts/deploy.sh
verify:
	bash scripts/validate.sh
faults:
	bash scripts/validate.sh --faults
test:
	bash scripts/integration.sh
	cd frontend && npm ci && npm test && npm run build
duplicate:
	bash scripts/duplicate.sh
replay:
	bash scripts/replay.sh
outage:
	bash scripts/outage.sh
logs:
	docker compose logs -f api publisher worker nats
down:
	bash scripts/cleanup.sh
purge:
	bash scripts/cleanup.sh --purge
