// Package telemetry defines the Tracer interface used by the Solaris client
// for APM integration. The default implementation is a no-op; plug in any
// OpenTelemetry-compatible tracer via Config.Tracer.
package telemetry

import "context"

// Tracer is an optional interface for tracing API calls.
//
// # OpenTelemetry Example
//
//	type otelTracer struct{}
//
//	func (t *otelTracer) StartSpan(ctx context.Context, name string) (context.Context, func()) {
//	    ctx, span := otel.Tracer("solaris-go").Start(ctx, name)
//	    return ctx, span.End
//	}
//
//	client, _ := solaris.NewClient(solaris.Config{Tracer: &otelTracer{}})
type Tracer interface {
	// StartSpan starts a new span named name and returns a derived context
	// plus an end function that must be deferred by the caller.
	StartSpan(ctx context.Context, name string) (spanCtx context.Context, end func())
}

// Noop is the default no-op tracer used when Config.Tracer is nil.
type Noop struct{}

// StartSpan implements Tracer by returning the context unchanged.
func (Noop) StartSpan(ctx context.Context, _ string) (spanCtx context.Context, end func()) {
	return ctx, func() {}
}
