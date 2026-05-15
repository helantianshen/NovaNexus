package middleware

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

const tracerName = "novanexus/gateway"

// Tracing OpenTelemetry 追踪中间件，为每个请求创建 Span 并传播 TraceContext。
func Tracing() app.HandlerFunc {
	tracer := otel.Tracer(tracerName)
	propagator := otel.GetTextMapPropagator()

	return func(ctx context.Context, c *app.RequestContext) {
		// 从请求头提取上游 TraceContext
		carrier := propagation.HeaderCarrier{}
		c.Request.Header.VisitAll(func(key, value []byte) {
			k := string(key)
			carrier[k] = append(carrier[k], string(value))
		})
		parentCtx := propagator.Extract(ctx, carrier)

		// 为本次 HTTP 请求创建 Span
		spanCtx, span := tracer.Start(parentCtx, string(c.Request.URI().Path()),
			trace.WithSpanKind(trace.SpanKindServer),
		)
		defer span.End()

		// 将 TraceContext 注入响应头，便于客户端串联
		respHeaders := propagation.HeaderCarrier{}
		propagator.Inject(spanCtx, respHeaders)
		for k, vals := range respHeaders {
			for _, v := range vals {
				c.Response.Header.Set(k, v)
			}
		}

		// 返回 TraceID 方便调试
		if sc := span.SpanContext(); sc.HasTraceID() {
			c.Response.Header.Set("X-Trace-Id", sc.TraceID().String())
		}

		// 向下游传递 SpanContext
		c.Next(spanCtx)
	}
}
