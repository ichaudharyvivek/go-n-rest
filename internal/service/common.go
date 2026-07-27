package service

import "go.opentelemetry.io/otel"

var tracer = otel.Tracer("go-boilerplate/internal/service")
