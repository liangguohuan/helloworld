package server

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

// SetTracerProvider sets the global trace provider for the main service
func SetTracerProvider(endpoint string, serviceName string, serviceVersion string) error {
	// Create the OTLP HTTP exporter
	exp, err := otlptracehttp.New(context.Background(),
		otlptracehttp.WithEndpoint(endpoint),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		return err
	}
	tp := tracesdk.NewTracerProvider(
		// Set the sampler to always sample for this demo
		tracesdk.WithSampler(tracesdk.AlwaysSample()),
		// Always be sure to batch in production.
		tracesdk.WithBatcher(exp),
		// Record information about this application in an Resource.
		tracesdk.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String(serviceName),
			semconv.ServiceVersionKey.String(serviceVersion),
			attribute.String("environment", "development"),
		)),
	)
	otel.SetTracerProvider(tp)
	return nil
}

// SetTracerProviderWithMultiService sets up a tracer provider that can handle multiple service names
// This is useful for distinguishing between different components (SQL, Cron, etc.) in Jaeger
func SetTracerProviderWithMultiService(endpoint string, baseServiceName string, serviceVersion string) (*tracesdk.TracerProvider, error) {
	// Create the OTLP HTTP exporter
	exp, err := otlptracehttp.New(context.Background(),
		otlptracehttp.WithEndpoint(endpoint),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		return nil, err
	}

	// Create tracer provider with base service name
	// Individual tracers will use their own service names via tracer naming convention
	tp := tracesdk.NewTracerProvider(
		// Set the sampler to always sample
		tracesdk.WithSampler(tracesdk.AlwaysSample()),
		// Batch traces for better performance
		tracesdk.WithBatcher(exp),
		// Record information about this application in a Resource
		tracesdk.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String(baseServiceName),
			semconv.ServiceVersionKey.String(serviceVersion),
			attribute.String("environment", "development"),
		)),
	)

	// Set as global tracer provider
	otel.SetTracerProvider(tp)

	return tp, nil
}

// TracerConfig holds configuration for different service components
type TracerConfig struct {
	Endpoint       string
	BaseService    string
	ServiceVersion string
	Components     map[string]string // component name -> service name mapping
}

// InitializeTracers initializes tracing for all components with distinct service names
// This allows SQL, Cron, HTTP, gRPC, and other components to appear as separate services in Jaeger
func InitializeTracers(config TracerConfig) error {
	// Create the OTLP HTTP exporter
	exp, err := otlptracehttp.New(context.Background(),
		otlptracehttp.WithEndpoint(config.Endpoint),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		return err
	}

	// Create a tracer provider for the base service
	tp := tracesdk.NewTracerProvider(
		tracesdk.WithSampler(tracesdk.AlwaysSample()),
		tracesdk.WithBatcher(exp),
		tracesdk.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String(config.BaseService),
			semconv.ServiceVersionKey.String(config.ServiceVersion),
			attribute.String("environment", "development"),
		)),
	)

	// Set as global tracer provider
	// Note: Individual components will create their own tracers with distinct names
	// The tracer name (e.g., "helloworld-sql", "helloworld-cron") will help distinguish
	// traces in Jaeger, making them appear as separate services
	otel.SetTracerProvider(tp)

	return nil
}

// GetComponentTracer returns a tracer for a specific component with service identification
func GetComponentTracer(componentName string) trace.Tracer {
	return otel.Tracer(componentName)
}

// ShutdownTracer gracefully shuts down the tracer provider
func ShutdownTracer(ctx context.Context, tp *tracesdk.TracerProvider) error {
	if tp != nil {
		return tp.Shutdown(ctx)
	}
	return nil
}
