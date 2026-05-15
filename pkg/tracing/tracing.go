package tracing

import (
	"context"
	"log"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

var TracerProvider *sdktrace.TracerProvider

// Init 初始化 OpenTelemetry 分布式链路追踪。
// 设置环境变量 OTEL_EXPORTER_OTLP_ENDPOINT 可启用 OTLP 导出（如 Jaeger），
// 否则默认输出到 stdout。
func Init(serviceName string) error {
	exp, err := createExporter()
	if err != nil {
		return err
	}

	res, err := resource.New(context.Background(),
		resource.WithAttributes(
			attribute.String("service.name", serviceName),
		),
	)
	if err != nil {
		return err
	}

	TracerProvider = sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)
	otel.SetTracerProvider(TracerProvider)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))
	log.Printf("[OTEL] 追踪已初始化，服务: %s", serviceName)
	return nil
}

// Shutdown 刷新未完成的 Span 并关闭 TracerProvider。
func Shutdown(ctx context.Context) {
	if TracerProvider != nil {
		if err := TracerProvider.Shutdown(ctx); err != nil {
			log.Printf("[OTEL] 关闭错误: %v", err)
		}
	}
}

func createExporter() (sdktrace.SpanExporter, error) {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "" {
		return otlptracegrpc.New(context.Background())
	}
	// 默认使用 stdout 导出器（输出到 stderr），设置 OTEL_EXPORTER_OTLP_ENDPOINT 可切换 Jaeger
	log.Println("[OTEL] 使用 stdout trace 导出器（设置 OTEL_EXPORTER_OTLP_ENDPOINT 可切换 Jaeger）")
	return stdouttrace.New(stdouttrace.WithPrettyPrint())
}
