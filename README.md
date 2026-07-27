# go-boilerplate

This is a sample production ready go boilerplate

## 🚀 Features

- **OpenTelemetry Integration**: Complete observability stack with tracing, metrics, and logs
- **Distributed Tracing**: End-to-end request tracing with correlation IDs
- **Metrics Collection**: HTTP metrics, runtime metrics, and custom business metrics
- **Structured Logging**: JSON and console logging with trace correlation
- **Health Monitoring**: Comprehensive health checks with detailed system metrics
- **Production Ready**: Graceful shutdown, error handling, and proper resource management
- **Docker Support**: Multi-stage Dockerfile and docker-compose for local development
- **Monitoring Stack**: Pre-configured Prometheus, Grafana, and Jaeger

## 🏗️ Architecture

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   Go Service    │───▶│  OTLP Collector  │───▶│   Observability │
│                 │    │                  │    │     Backends    │
│ - HTTP Server   │    │ - Traces         │    │ - Jaeger        │
│ - Middleware    │    │ - Metrics        │    │ - Prometheus    │
│ - Handlers      │    │ - Logs           │    │ - Grafana       │
└─────────────────┘    └──────────────────┘    └─────────────────┘
```

## 📋 Prerequisites

- Go 1.24+
- Docker and Docker Compose
- Make (optional, for convenience)

## 🚀 Quick Start

### 1. Clone and Setup

```bash
git clone <repository-url>
cd Boilerplate
cp env.example .env
# Edit .env with your configuration
```

### 2. Run with Docker Compose (Recommended)

```bash
# Start the entire observability stack
docker-compose up -d

# View logs
docker-compose logs -f app

# Access the application
curl http://localhost:8080/health
```

### 3. Run Locally

```bash
# Install dependencies
go mod tidy

# Run the application
go run cmd/go-boilerplate/main.go
```

## 🔍 Observability Features

### Health Checks

- **`/health`** - Comprehensive health status with system metrics
- **`/health/ready`** - Readiness probe for Kubernetes
- **`/health/live`** - Liveness probe for Kubernetes

### API Endpoints

- **`/api/v1/example`** - Example API with observability
- **`/api/v1/slow`** - Simulated slow endpoint for performance testing
- **`/api/v1/error`** - Error simulation for testing error handling
- **`/api/v1/batch`** - Batch processing demonstration

### Metrics

- HTTP request counts, durations, and sizes
- Go runtime metrics (memory, goroutines, GC)
- Custom business metrics
- Prometheus-compatible endpoint

### Tracing

- Automatic HTTP request tracing
- Custom span creation in handlers
- Correlation ID propagation
- Distributed tracing support

## 🐳 Docker Deployment

### Build Image

```bash
docker build -t go-boilerplate:latest .
```

### Run Container

```bash
docker run -p 8080:8080 \
  -e APP_OBSERVABILITY_OTLP_ENDPOINT=http://your-collector:4317 \
  go-boilerplate:latest
```

## 📊 Monitoring Stack

### Access Points

- **Application**: http://localhost:8080
- **Jaeger UI**: http://localhost:16686
- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000 (admin/admin)

### Default Dashboards

- **Service Overview**: Service health and basic metrics
- **HTTP Metrics**: Request rates, latencies, and error rates
- **Runtime Metrics**: Go runtime performance metrics

## ⚙️ Configuration

### Environment Variables

```bash
# Service Configuration
APP_BASE_ENVIRONMENT=development
APP_BASE_SERVICE_NAME=go-boilerplate
APP_BASE_SERVICE_VERSION=1.0.0

# Observability Configuration
APP_OBSERVABILITY_OTLP_ENDPOINT=http://localhost:4317
APP_OBSERVABILITY_TRACING_ENABLED=true
APP_OBSERVABILITY_METRICS_ENABLED=true
APP_OBSERVABILITY_LOGGING_LEVEL=info
```

### OpenTelemetry Configuration

The `otel-collector-config.yaml` file configures:

- OTLP receivers for traces, metrics, and logs
- Processing pipelines with batching and resource attributes
- Exporters to Jaeger, Prometheus, and console
- Health checks and debugging extensions

## 🔧 Development

### Project Structure

```
├── cmd/go-boilerplate/     # Main application entry point
├── internal/               # Internal packages
│   ├── config/            # Configuration management
│   ├── handlers/          # HTTP handlers
│   ├── middleware/        # HTTP middleware
│   ├── observability/     # OpenTelemetry setup
│   └── server/            # HTTP server
├── pkg/                   # Public packages
│   ├── errors/            # Error handling
│   └── logger/            # Logging utilities
├── scripts/               # Build and deployment scripts
├── deployment/            # Deployment configs
│   ├── Dockerfile         # Multi-stage Docker build
│   └── docker-compose.dev.yml  # Local development stack
└── README.md              # This file
```

### Adding New Handlers

1. Create handler in `internal/handlers/`
2. Add tracing and metrics instrumentation
3. Register in `internal/server/server.go`
4. Add tests

### Adding Custom Metrics

```go
// In your handler
meter := otel.Meter("your_component")
counter, _ := meter.Int64Counter("your_metric")
counter.Add(ctx, 1, metric.WithAttributes(
    attribute.String("label", "value"),
))
```

### Adding Custom Spans

```go
ctx, span := tracer.Start(ctx, "operation_name",
    trace.WithAttributes(
        attribute.String("key", "value"),
    ),
)
defer span.End()
```

## 🧪 Testing

### Run Tests

```bash
go test ./...
```

### Test with Observability

```bash
# Start the stack
docker-compose up -d

# Make requests
curl -X POST http://localhost:8080/api/v1/example \
  -H "Content-Type: application/json" \
  -d '{"name": "test", "message": "hello"}'

# Check traces in Jaeger
open http://localhost:16686

# Check metrics in Prometheus
open http://localhost:9090
```

## 📈 Production Deployment

### Kubernetes

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: go-boilerplate
spec:
  replicas: 3
  selector:
    matchLabels:
      app: go-boilerplate
  template:
    metadata:
      labels:
        app: go-boilerplate
    spec:
      containers:
        - name: app
          image: go-boilerplate:latest
          ports:
            - containerPort: 8080
          env:
            - name: APP_OBSERVABILITY_OTLP_ENDPOINT
              value: "http://otel-collector:4317"
          livenessProbe:
            httpGet:
              path: /health/live
              port: 8080
          readinessProbe:
            httpGet:
              path: /health/ready
              port: 8080
```

### Environment-Specific Configs

- **Development**: Local OTLP collector, debug logging
- **Staging**: Staging collector, info logging
- **Production**: Production collector, warn/error logging

## 🚨 Troubleshooting

### Common Issues

1. **OTLP Connection Failed**: Check collector endpoint and network connectivity
2. **High Memory Usage**: Monitor runtime metrics and adjust batch sizes
3. **Slow Traces**: Check sampling configuration and collector performance

### Debug Mode

```bash
# Enable debug logging
export APP_OBSERVABILITY_LOGGING_LEVEL=debug

# Check collector logs
docker-compose logs otel-collector
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Ensure observability is properly instrumented
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- [OpenTelemetry](https://opentelemetry.io/) for the observability framework
- [Chi](https://github.com/go-chi/chi) for the HTTP router
- [Zerolog](https://github.com/rs/zerolog) for structured logging
- [Prometheus](https://prometheus.io/) for metrics collection
- [Jaeger](https://www.jaegertracing.io/) for distributed tracing

## Folder structure

```
my-api/
├── cmd/
│   ├── api/
│   │   └── main.go              # Main application entry point
│   ├── migrate/
│   │   └── main.go              # Database migration tool
│   └── worker/
│       └── main.go              # Background worker
├── internal/
│   ├── api/
│   │   ├── v1/                  # API Version 1
│   │   │   ├── handlers/        # V1 HTTP handlers
│   │   │   │   ├── auth.go
│   │   │   │   ├── users.go
│   │   │   │   └── health.go
│   │   │   ├── middleware/      # V1-specific middleware
│   │   │   │   └── validation.go
│   │   │   ├── routes/          # V1 route definitions
│   │   │   │   └── routes.go
│   │   │   └── dto/             # V1 Data Transfer Objects
│   │   │       ├── user_dto.go
│   │   │       └── auth_dto.go
│   │   ├── v2/                  # API Version 2
│   │   │   ├── handlers/        # V2 HTTP handlers
│   │   │   │   ├── auth.go
│   │   │   │   ├── users.go
│   │   │   │   ├── profiles.go  # New V2 feature
│   │   │   │   └── health.go
│   │   │   ├── middleware/      # V2-specific middleware
│   │   │   │   ├── validation.go
│   │   │   │   └── deprecation.go
│   │   │   ├── routes/          # V2 route definitions
│   │   │   │   └── routes.go
│   │   │   └── dto/             # V2 Data Transfer Objects
│   │   │       ├── user_dto.go
│   │   │       ├── auth_dto.go
│   │   │       └── profile_dto.go
│   │   ├── shared/              # Shared components across versions
│   │   │   ├── middleware/      # Common middleware
│   │   │   │   ├── auth.go
│   │   │   │   ├── cors.go
│   │   │   │   ├── logging.go
│   │   │   │   └── ratelimit.go
│   │   │   └── utils/           # Common utilities
│   │   │       └── response.go
│   │   └── router.go            # Main router that includes all versions
│   ├── config/                  # Configuration management
│   │   └── config.go
│   ├── database/                # Database layer
│   │   ├── migrations/
│   │   │   ├── 001_create_users_table.up.sql
│   │   │   └── 001_create_users_table.down.sql
│   │   └── connection.go
│   ├── models/                  # Data models/entities
│   │   ├── user.go
│   │   └── base.go
│   ├── repository/              # Data access layer
│   │   ├── interfaces.go
│   │   ├── user_repo.go
│   │   └── redis_repo.go
│   ├── services/                # Business logic layer
│   │   ├── interfaces.go
│   │   ├── user_service.go
│   │   └── auth_service.go
│   ├── pkg/                     # Internal packages
│   │   ├── validator/
│   │   │   └── validator.go
│   │   ├── jwt/
│   │   │   └── jwt.go
│   │   └── logger/
│   │       └── logger.go
│   └── tests/                   # Internal tests
│       ├── integration/
│       └── mocks/
├── pkg/                         # Public packages (reusable)
│   ├── errors/
│   │   └── errors.go
│   ├── response/
│   │   └── response.go
│   └── utils/
│       └── utils.go
├── api/                         # API documentation
│   ├── v1/
│   │   ├── openapi.yaml
│   │   └── docs/
│   ├── v2/
│   │   ├── openapi.yaml
│   │   └── docs/
│   └── common/                  # Shared API documentation
│       └── schemas.yaml
├── scripts/                     # Build and deployment scripts
│   ├── build.sh
│   ├── deploy.sh
│   └── docker-entrypoint.sh
├── configs/                     # Configuration files
│   ├── config.yaml
│   ├── config.dev.yaml
│   └── config.prod.yaml
├── deployments/                 # Deployment configurations
│   ├── docker/
│   │   └── Dockerfile
│   ├── kubernetes/
│   │   ├── deployment.yaml
│   │   ├── service.yaml
│   │   └── configmap.yaml
│   └── docker-compose.yml
├── tests/                       # Integration and e2e tests
│   ├── integration/
│   └── e2e/
├── docs/                        # Project documentation
│   ├── README.md
│   └── ARCHITECTURE.md
├── tools/                       # Development tools
│   └── tools.go
├── vendor/                      # Vendored dependencies (if using)
├── .env.example                 # Environment variables example
├── .gitignore
├── .golangci.yml               # Linter configuration
├── Makefile                    # Build automation
├── go.mod                      # Go modules
├── go.sum                      # Go modules checksums
└── README.md
```
