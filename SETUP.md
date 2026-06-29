# ApexFlow Development Setup Guide

## Prerequisites

### 1. Install Go

**Windows:**

- Download from: https://golang.org/dl/
- Choose `go1.21.x.windows-amd64.msi`
- Run the installer and follow the prompts
- Verify installation:
  ```powershell
  go version
  ```

**Mac:**

```bash
brew install go
```

**Linux:**

```bash
sudo apt-get install golang-go
# or
sudo dnf install golang
```

### 2. Install Docker

**Windows:**

- Download Docker Desktop: https://www.docker.com/products/docker-desktop
- Run the installer
- Enable WSL 2 backend during installation
- Restart your computer

**Mac/Linux:**

```bash
# Follow instructions at https://docs.docker.com/install/
```

Verify Docker installation:

```powershell
docker --version
docker-compose --version
```

## Project Setup

### Step 1: Navigate to Project Directory

```powershell
cd c:\Users\riykhura\Documents\My_github_projects\ApexFlow
```

### Step 2: Download Go Dependencies

```powershell
go mod download
```

### Step 3: Verify Go Module

```powershell
go mod tidy
```

This will update `go.sum` with all dependency checksums.

### Step 4: Start Infrastructure Stack

Open a new terminal and run:

```powershell
docker-compose up -d
```

This will start:

- PostgreSQL (port 5432)
- Redis (port 6379)
- Zookeeper (port 2181)
- Kafka (port 9092)
- Kafka UI (port 8080)

Wait for all services to show "healthy":

```powershell
docker-compose ps
```

### Step 5: Run the Application

In your original terminal, run:

```powershell
go run cmd/server/main.go
```

The server should start and display:

```
2024/XX/XX XX:XX:XX Starting ApexFlow server on :8080...
```

### Step 6: Test the API

In a new terminal, test the health check:

```powershell
curl http://localhost:8080/health
```

Expected response:

```json
{ "status": "healthy", "service": "ApexFlow" }
```

## Common Commands

### Building the Application

```powershell
go build -o apexflow.exe cmd/server/main.go
```

### Running Tests

```powershell
go test ./...
```

### Viewing Logs

```powershell
# PostgreSQL logs
docker-compose logs postgres

# Redis logs
docker-compose logs redis

# Kafka logs
docker-compose logs kafka

# All logs
docker-compose logs -f
```

### Stopping Services

```powershell
# Stop all containers
docker-compose down

# Stop and remove volumes
docker-compose down -v
```

### Rebuilding Docker Containers

```powershell
# Remove old images
docker-compose down --rmi all

# Rebuild fresh
docker-compose up -d
```

## Environment Configuration

Create a `.env` file in the project root for custom configuration:

```
PORT=8080
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=apexflow
REDIS_ADDR=localhost:6379
KAFKA_BROKERS=localhost:9092
```

## Testing API Endpoints

### Health Check

```powershell
curl http://localhost:8080/health
```

### Ingest CRM Data

```powershell
$body = @{
    id = "crm_123"
    type = "customer"
    metadata = @{ source = "salesforce" }
    content = "Customer account data"
} | ConvertTo-Json

curl -X POST `
  -H "Content-Type: application/json" `
  -d $body `
  http://localhost:8080/api/v1/crm/ingest
```

### Get CRM Data

```powershell
curl http://localhost:8080/api/v1/crm/data
```

### Index Vectors

```powershell
$body = @{
    id = "vector_123"
    vector = @(0.1, 0.2, 0.3, 0.4, 0.5)
    metadata = @{ dimension = 5 }
} | ConvertTo-Json

curl -X POST `
  -H "Content-Type: application/json" `
  -d $body `
  http://localhost:8080/api/v1/vectors/index
```

### Search Vectors

```powershell
curl "http://localhost:8080/api/v1/vectors/search?query=customer&top_k=10"
```

### Produce Event to Kafka

```powershell
$body = @{
    topic = "crm-data"
    key = "event_1"
    value = @{ data = "sample event" }
    timestamp = [int64](Get-Date -UFormat %s)
} | ConvertTo-Json

curl -X POST `
  -H "Content-Type: application/json" `
  -d $body `
  http://localhost:8080/api/v1/stream/produce
```

### Consume Events from Kafka

```powershell
curl "http://localhost:8080/api/v1/stream/consume?topic=crm-data"
```

## Troubleshooting

### Issue: "go: command not found"

**Solution:** Go is not installed or not in PATH. Reinstall Go and restart your terminal.

### Issue: "Docker daemon is not running"

**Solution:** Start Docker Desktop application and wait for it to fully load.

### Issue: "port already in use"

**Solution:**

```powershell
# Find and kill processes using specific ports
netstat -ano | findstr :8080
taskkill /PID <PID> /F

# Or change the port in .env
PORT=8081
```

### Issue: PostgreSQL connection failed

**Solution:**

```powershell
# Check if PostgreSQL is running
docker-compose ps postgres

# Restart PostgreSQL
docker-compose restart postgres

# Check logs
docker-compose logs postgres
```

### Issue: Kafka connection failed

**Solution:**

```powershell
# Check if Kafka is running
docker-compose ps kafka

# Wait for Kafka to be healthy (usually 30 seconds)
docker-compose ps

# Restart Kafka
docker-compose restart kafka
```

## Development Workflow

1. **Make code changes** in your editor
2. **Save the file** (auto-reload on save with hot reload tools)
3. **Run `go run cmd/server/main.go`** to test
4. **Test endpoints** with curl or Postman
5. **Check logs** for errors
6. **Iterate** until satisfied

## Production Deployment

### Docker Build and Run

```powershell
# Build the image
docker build -t apexflow:latest .

# Run the container
docker run -p 8080:8080 `
  -e POSTGRES_HOST=postgres `
  -e REDIS_ADDR=redis:6379 `
  -e KAFKA_BROKERS=kafka:9092 `
  --network apexflow-network `
  apexflow:latest
```

### Docker Compose with Custom Image

```powershell
docker-compose -f docker-compose.yml up -d
```

## Next Steps

1. ✅ Install Go and Docker
2. ✅ Run `go mod download`
3. ✅ Start Docker services with `docker-compose up -d`
4. ✅ Run the server with `go run cmd/server/main.go`
5. ✅ Test API endpoints
6. 📝 Implement additional features
7. 🚀 Deploy to cloud (AWS, Azure, GCP, Kubernetes)

---

For more information, see [README.md](README.md)
