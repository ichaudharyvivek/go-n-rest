package http

import (
	"github.com/go-playground/validator/v10"
	"go.opentelemetry.io/otel"
)

// One tracer per package is the OpenTelemetry convention. All spans created
// here are attributed to this package's instrumentation scope.
var tracer = otel.Tracer("go-boilerplate/internal/handlers/http")

// validate is shared across handlers in this package. validator.New is safe for
// concurrent use once constructed.
var validate = validator.New()
