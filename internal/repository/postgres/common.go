package postgres

import "go.opentelemetry.io/otel"

var tracer = otel.Tracer("go-boilerplate/internal/repository/postgres")
