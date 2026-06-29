# ApexFlow - Scalable Backend Service

ApexFlow is a highly scalable, production-ready backend microservice built with Go that ingests CRM data and serves it to an AI vector database for intelligent searching and analysis.

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                     CRM Data Sources                         │
│            (Salesforce, HubSpot, Pipedrive, etc.)           │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
                    ┌─────────────────┐
                    │   ApexFlow      │
                    │   API Server    │
                    │  (Go + Chi)     │
                    └─────────────────┘
                      │     │     │
        ┌─────────────┼─────┼─────┼──────────┐
        │             │     │     │          │
        ▼             ▼     ▼     ▼          ▼
    ┌────────┐   ┌────────┐  ┌─────────┐  ┌──────────┐
    │Postgres│   │ Redis  │  │  Kafka  │  │   AI     │
    │ (OLTP) │   │(Cache) │  │(Streams)│  │ Vector   │
    └────────┘   └────────┘  └─────────┘  │Database  │
                                          └──────────┘
```

## Key Features

- **High Throughput**: Handles millions of CRM records efficiently
- **Real-time Streaming**: Kafka-based event streaming for data ingestion
- **Caching Layer**: Redis for high-speed data retrieval and session management
- **Persistent Storage**: PostgreSQL for reliable, scalable data storage
- **Vector Search**: Integration with AI vector databases for semantic search
- **RESTful API**: Clean HTTP endpoints for data ingestion and retrieval
- **Microservice Ready**: Docker containerization and orchestration support
- **Monitoring**: Built-in health checks and comprehensive logging

## Project Structure

```
ApexFlow/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── handlers/
│   │   └── handlers.go          # HTTP request handlers
│   ├── streaming/
│   │   └── kafka.go             # Kafka producer/consumer
│   └── database/
│       ├── postgres.go          # PostgreSQL connection & schema
│       └── redis.go             # Redis connection & operations
├── go.mod                        # Go module dependencies
├── go.sum                        # Dependency checksums
├── docker-compose.yml            # Container orchestration
└── README.md                     # This file
```

## Dependencies

- **Go 1.21+**: Programming language
- **kafka-go**: Kafka client library for Go
- **lib/pq**: PostgreSQL driver
- **redis/go-redis**: Redis client
- **go-chi/chi**: HTTP routing framework
- **Docker & Docker Compose**: Containerization

## Getting Started

### Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- Git

### Installation

1. **Initialize the Go module:**

   ```bash
   cd ApexFlow
   go mod download
   ```

2. **Start the infrastructure stack:**

   ```bash
   docker-compose up -d
   ```

3. **Wait for services to be healthy:**

   ```bash
   docker-compose ps
   ```

4. **Run the ApexFlow server:**

   ```bash
   go run cmd/server/main.go
   ```

   The server will start on `http://localhost:8080`

### Environment Variables

Configure the following environment variables (optional, defaults provided):

```bash
# API Configuration
PORT=8080

# PostgreSQL Configuration
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=apexflow

# Redis Configuration
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=

# Kafka Configuration
KAFKA_BROKERS=localhost:9092
```

## API Endpoints

### Health Check

```http
GET /health
```

Response: `{"status": "healthy", "service": "ApexFlow"}`

### CRM Data Ingestion

```http
POST /api/v1/crm/ingest
Content-Type: application/json

{
  "id": "crm_123",
  "type": "customer",
  "metadata": {"source": "salesforce"},
  "content": "Customer data content"
}
```

### Retrieve CRM Data

```http
GET /api/v1/crm/data
```

### Index Vectors

```http
POST /api/v1/vectors/index
Content-Type: application/json

{
  "id": "vector_123",
  "vector": [0.1, 0.2, 0.3, ...],
  "metadata": {"dimension": 384}
}
```

### Search Vectors

```http
GET /api/v1/vectors/search?query=customer&top_k=10
```

### Produce Event

```http
POST /api/v1/stream/produce
Content-Type: application/json

{
  "topic": "crm-data",
  "key": "event_1",
  "value": {"data": "event payload"},
  "timestamp": 1234567890
}
```

### Consume Events

```http
GET /api/v1/stream/consume?topic=crm-data
```

## Data Flow

### CRM Data Ingestion Pipeline

1. **Data Reception**: CRM data arrives via REST API
2. **Kafka Streaming**: Data is published to Kafka topics
3. **PostgreSQL Storage**: Data is persisted for long-term storage
4. **Vector Generation**: Data is converted to embeddings
5. **Vector Indexing**: Embeddings are indexed in AI vector database
6. **Redis Caching**: Frequently accessed data cached in Redis

### Vector Search Flow

1. **Query Input**: User provides search query
2. **Embedding Generation**: Query is converted to embeddings
3. **Similarity Search**: Vector database performs semantic search
4. **Results Retrieval**: Top matching results returned with scores
5. **Cache Optimization**: Results cached for subsequent requests

## Development

### Building from Source

```bash
cd ApexFlow
go build -o apexflow cmd/server/main.go
```

### Running Tests

```bash
go test ./...
```

### Code Organization

- **cmd/**: Command-line applications and entry points
- **internal/handlers/**: HTTP request handling and business logic
- **internal/streaming/**: Kafka producer/consumer implementations
- **internal/database/**: Database connection and query logic

## Performance Considerations

### PostgreSQL

- **Connection pooling**: Configured for 25 open connections, 5 idle
- **Indexing**: Automatically created on frequently queried columns
- **Replication**: Ready for high-availability setup

### Redis

- **TTL Management**: Automatic expiration for temporary data
- **List Operations**: Efficient batch processing of events
- **Pub/Sub Ready**: Infrastructure for real-time updates

### Kafka

- **Partitioning**: Scales horizontally across brokers
- **Consumer Groups**: Multiple consumers can process data independently
- **Retention**: Configurable retention policies

## Monitoring & Logging

The application includes:

- **Structured Logging**: JSON-formatted logs for easy parsing
- **Health Checks**: Built-in endpoints for service verification
- **Docker Health Probes**: Automatic container health monitoring
- **Request Logging**: Chi middleware logs all HTTP requests

## Deployment

### Docker Deployment

```bash
# Build the application container
docker build -t apexflow:latest .

# Deploy with docker-compose
docker-compose up -d
```

### Kubernetes Deployment

The service is ready for Kubernetes deployment:

- Uses environment variables for configuration
- Health check endpoints for liveness/readiness probes
- Implements graceful shutdown

### Scaling Considerations

- **Horizontal Scaling**: Run multiple instances behind a load balancer
- **Database Replication**: Set up PostgreSQL replicas
- **Kafka Partitioning**: Create multiple partitions for parallel processing
- **Cache Distribution**: Use Redis Cluster for distributed caching

## Security Best Practices

1. **Environment Variables**: Never commit secrets; use `.env` files
2. **Network Isolation**: Use Docker networks to isolate services
3. **TLS/SSL**: Add HTTPS termination at the load balancer
4. **Authentication**: Implement JWT or OAuth2 for API security
5. **Rate Limiting**: Add middleware for rate limiting
6. **Input Validation**: All inputs are validated and sanitized

## Troubleshooting

### Services Not Starting

```bash
# Check service status
docker-compose ps

# View logs
docker-compose logs postgres
docker-compose logs kafka
docker-compose logs redis
```

### Connection Issues

```bash
# Test PostgreSQL
psql -h localhost -U postgres -d apexflow

# Test Redis
redis-cli -h localhost ping

# Test Kafka
docker exec apexflow-kafka kafka-broker-api-versions --bootstrap-server localhost:9092
```

### Performance Issues

1. Check PostgreSQL with `EXPLAIN ANALYZE`
2. Monitor Redis memory with `INFO memory`
3. Check Kafka lag with consumer tools
4. Review application logs for bottlenecks

## Contributing

1. Follow Go code standards (gofmt, golint)
2. Add tests for new features
3. Update documentation accordingly
4. Submit pull requests with clear descriptions

## License

MIT License - See LICENSE file for details

## Support

For issues, questions, or contributions, please refer to the project repository.

## Roadmap

- [ ] Distributed tracing integration (OpenTelemetry)
- [ ] GraphQL API endpoint
- [ ] Advanced caching strategies
- [ ] Machine learning model serving
- [ ] Advanced monitoring dashboards
- [ ] Multi-region deployment support

---

**ApexFlow** - Built for Scale, Performance, and Reliability
