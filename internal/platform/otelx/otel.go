package otelx

import (
	"context"
	"log/slog"
	"strings"

	"github.com/luke-h1/ledger/internal/platform/config"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func Init(ctx context.Context, service string) func(context.Context) error {
	endpoint := config.Optional("OTEL_EXPORTER_OTLP_ENDPOINT")

	if endpoint == "" {
		return func(context.Context) error { return nil }
	}

	endpoint = strings.TrimPrefix(endpoint, "http://")
	endpoint = strings.TrimPrefix(endpoint, "https://")

	exp, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(endpoint),
		otlptracegrpc.WithInsecure(),
	)

	if err != nil {
		slog.Warn("otel disabled", "err", err.Error())
		return func(context.Context) error { return nil }
	}

	res, err := resource.New(ctx, resource.WithAttributes(attribute.String("service.name", service)))

	if err != nil {
		slog.Warn("otel resource", "err", err.Error())
		return func(context.Context) error { return nil }
	}

	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp), sdktrace.WithResource(res))
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	return tp.Shutdown
}
