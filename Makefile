.PHONY: help build up down logs clean test infra

help:
	@echo "IICPC Distributed Benchmarking Platform"
	@echo ""
	@echo "Available targets:"
	@echo "  make build          - Build all services"
	@echo "  make up             - Start all services"
	@echo "  make down           - Stop all services"
	@echo "  make logs           - Show all service logs"
	@echo "  make clean          - Remove containers and images"
	@echo "  make test           - Run health checks"
	@echo "  make infra          - Start only infra (postgres, redis)"

infra:
	docker-compose -f infra/docker-compose.yml up postgres redis -d

build:
	docker-compose -f infra/docker-compose.yml build

up:
	docker-compose -f infra/docker-compose.yml up -d
	@echo "✓ All services started"
	@echo "  Frontend: http://localhost:3000"
	@echo "  Submission API: http://localhost:8080"

 down:
	docker-compose -f infra/docker-compose.yml down

logs:
	docker-compose -f infra/docker-compose.yml logs -f

clean:
	docker-compose -f infra/docker-compose.yml down -v

test:
	@echo "Testing all services..."
	@curl -s http://localhost:8080/health > /dev/null && echo "✓ Submission Service" || echo "✗ Submission Service"
	@curl -s http://localhost:8081/health > /dev/null && echo "✓ Load Generator" || echo "✗ Load Generator"
	@curl -s http://localhost:8082/health > /dev/null && echo "✓ Telemetry Service" || echo "✗ Telemetry Service"
	@curl -s http://localhost:8083/health > /dev/null && echo "✓ Leaderboard Service" || echo "✗ Leaderboard Service"

ps:
	docker-compose -f infra/docker-compose.yml ps
