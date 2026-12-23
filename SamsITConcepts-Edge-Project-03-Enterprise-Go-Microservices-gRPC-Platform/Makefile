.PHONY: up verify test contract proto logs down purge
up:
	bash scripts/deploy.sh
verify:
	bash scripts/validate.sh
test:
	bash scripts/integration.sh
	cd frontend && npm ci && npm test && npm run build
contract:
	bash scripts/contract.sh
proto:
	bash scripts/generate-proto.sh
logs:
	docker compose logs -f gateway order inventory product
down:
	bash scripts/cleanup.sh
purge:
	bash scripts/cleanup.sh --purge
