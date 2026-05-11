# IICPC Summer Hackathon 2026 - Distributed Benchmarking Platform

Complete production-ready system for evaluating high-performance trading infrastructure.

## Quick Start

```bash
# Build all services
make build

# Start all services
make up

# Stop all services
make down
```

## Services

### Backend (Go)
- **Submission Service** (8080): Handle code uploads and deployment
- **Load Generator** (8081): Distributed bot fleet for stress testing
- **Telemetry Service** (8082): Real-time metrics aggregation
- **Leaderboard Service** (8083): Ranking and scoring engine

### Frontend (Next.js + TypeScript)
- **Dashboard** (3000): Live leaderboard and metrics

### Infrastructure
- **PostgreSQL**: Persistent data storage
- **Redis**: Real-time metrics and caching

## Architecture

### High-Level Flow

1. **Submission**: Teams upload trading engine source code or Docker image
2. **Build**: Platform containerizes and deploys in isolated environment
3. **Testing**: Load generator spawns thousands of concurrent bots
4. **Metrics**: Bots send metrics to Redis; telemetry service aggregates
5. **Scoring**: Leaderboard service computes composite scores
6. **Leaderboard**: Frontend displays live rankings

### System Design

**Microservices Architecture**:
- Each service independently scalable
- Async communication via Redis Streams and Pub/Sub
- PostgreSQL for persistent state
- Clean separation of concerns

**Load Generator Strategy**:
- Goroutine-based bot fleet (10,000+ concurrent)
- Configurable RPS per bot
- Supports REST, WebSocket, FIX protocols
- Randomized trading behavior

**Metrics Pipeline**:
- Bots emit metrics to Redis Streams
- Telemetry service consumes and aggregates
- Calculates p50/p90/p99 latencies, TPS, error rates
- Stores historical data for analytics

**Scoring Algorithm**:
- 40% weight: Throughput (TPS)
- 35% weight: Low latency (P99 inverse)
- 25% weight: Reliability (1 - error rate)
- Composite score out of 100

## Key Features

✅ **Secure Sandboxing**: Resource limits (CPU, memory), capability dropping, read-only fs
✅ **Distributed Load**: 10,000+ concurrent bots with goroutine efficiency
✅ **Real-time Telemetry**: Sub-second metric aggregation windows
✅ **Live Leaderboard**: WebSocket-powered dynamic rankings
✅ **Infrastructure as Code**: Docker Compose with horizontal scaling ready
✅ **Production Grade**: Structured logging, health checks, graceful shutdown

## API Endpoints

### Submission Service
- `POST /submit` - Submit trading engine
- `GET /submission/:id` - Get submission details
- `POST /deploy/:id` - Deploy submission
- `GET /health` - Health check

### Load Generator
- `POST /test/start` - Start stress test
- `POST /test/stop/:runID` - Stop test
- `GET /test/:runID` - Get test status

### Telemetry Service
- `GET /metrics/:submissionID` - Get latest metrics
- `GET /snapshots/:submissionID` - Get historical metrics
- `GET /leaderboard` - Get all submissions' metrics

### Leaderboard Service
- `GET /leaderboard` - Get ranked submissions
- `GET /submission/:id` - Get submission with metrics

## Development

### Adding a New Service

1. Create service directory under `backend/`
2. Implement main.go with HTTP endpoints
3. Add go.mod with dependencies
4. Create Dockerfile
5. Update docker-compose.yml
6. Update Makefile

## Testing the Platform

```bash
make test  # Run all health checks
```

## Performance Targets

- **Bots**: 10,000+ concurrent connections
- **Latency**: <100ms p99 for bots to submission
- **Throughput**: Measure up to 100,000 TPS per submission
- **Metrics Latency**: <1 second aggregation window
- **Memory**: ~50MB per 1,000 bots

## Deployment

### Docker Compose (Development/Local)
```bash
make up
```

### Docker Swarm (Production)
Readily deployable to Docker Swarm with state management.

### Kubernetes (Cloud-native)
Manifests available for K8s deployment with HPA.

## Troubleshooting

**Services not communicating**: Check Redis/PostgreSQL are healthy with `make test`
**High memory**: Reduce MAX_CONCURRENT_BOTS or increase RPS per bot
**Docker socket errors**: Ensure /var/run/docker.sock is accessible

## Project Structure

```
.
├── backend/
│   ├── shared/              # Shared libraries (models, metrics)
│   ├── submission-service/  # Code upload & deployment
│   ├── load-generator/      # Bot fleet orchestrator
│   ├── telemetry-service/   # Metrics aggregation
│   └── leaderboard-service/ # Scoring & ranking
├── frontend/                # Next.js dashboard
├── infra/                   # Docker Compose & infrastructure
├── Makefile                 # Build automation
└── README.md                # This file
```

## Built for IICPC Summer Hackathon 2026

A platform showcasing hardcore systems engineering, distributed computing, and production-grade architecture.
