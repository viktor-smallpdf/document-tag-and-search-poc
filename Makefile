# Edge model (≤ 4B parameters) used to generate document tags via Ollama.
# Override on the command line, e.g.: make deps-up EDGE_MODEL=qwen3:4b
EDGE_MODEL ?= qwen3.5:4b

.PHONY: deps-up deps-down deps-logs

## deps-up: start external dependencies (PostgreSQL + pgvector, Ollama) and pull the edge model
deps-up:
	docker compose up -d --wait
	docker compose exec ollama ollama pull $(EDGE_MODEL)

## deps-down: stop external dependencies
deps-down:
	docker compose down

## deps-logs: follow logs from the external dependencies
deps-logs:
	docker compose logs -f
