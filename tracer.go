package main

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// PrintExporter печатает spans в консоль через fmt.Println
type PrintExporter struct{}

func (e *PrintExporter) ExportSpans(_ context.Context, spans []sdktrace.ReadOnlySpan) error {
	for _, span := range spans {
		// Пропускаем spans от testcontainers и Docker
		if span.InstrumentationScope().Name == "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp" {
			continue
		}

		fmt.Println("─────────────────────────────────────")
		fmt.Printf("Span:      %s\n", span.Name())
		fmt.Printf("TraceID:   %s\n", span.SpanContext().TraceID())
		fmt.Printf("SpanID:    %s\n", span.SpanContext().SpanID())

		if span.Parent().IsValid() {
			fmt.Printf("ParentID:  %s\n", span.Parent().SpanID())
		} else {
			fmt.Printf("ParentID:  (root span)\n")
		}

		duration := span.EndTime().Sub(span.StartTime())
		fmt.Printf("Duration:  %s\n", duration.Round(time.Millisecond))

		if len(span.Attributes()) > 0 {
			fmt.Println("Attributes:")
			for _, attr := range span.Attributes() {
				fmt.Printf("  %-30s = %s\n", attr.Key, attr.Value.Emit())
			}
		}

		if span.Status().Code.String() == "Error" {
			fmt.Printf("Error:     %s\n", span.Status().Description)
		}
	}
	return nil
}

func (e *PrintExporter) Shutdown(_ context.Context) error {
	return nil
}

// NewTracerProvider использует SimpleSpanProcessor — печатает spans сразу
func NewTracerProvider() (*sdktrace.TracerProvider, error) {
	tp := sdktrace.NewTracerProvider(
		// SimpleSpanProcessor в отличие от Batcher не буферизует — сразу экспортирует
		sdktrace.WithSpanProcessor(sdktrace.NewSimpleSpanProcessor(&PrintExporter{})),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)
	otel.SetTracerProvider(tp)
	return tp, nil
}

// StartSpan создаёт span — используется в handler/service слоях
func StartSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	tracer := otel.Tracer("otelsql-demo")
	return tracer.Start(ctx, name,
		trace.WithAttributes(
			attribute.String("layer", name),
		),
	)
}
