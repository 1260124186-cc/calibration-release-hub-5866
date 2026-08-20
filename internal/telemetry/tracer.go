package telemetry

import (
	"context"
	"time"
)

type traceKey struct{}

type Span struct {
	Name      string
	StartedAt time.Time
	EndedAt   time.Time
	Success   bool
	Message   string
}

func Start(ctx context.Context, name string) (context.Context, *Span) {
	span := &Span{Name: name, StartedAt: time.Now()}
	return context.WithValue(ctx, traceKey{}, span), span
}

func FromContext(ctx context.Context) *Span {
	value := ctx.Value(traceKey{})
	span, _ := value.(*Span)
	return span
}

func (span *Span) Finish(success bool, message string) {
	span.EndedAt = time.Now()
	span.Success = success
	span.Message = message
}

func (span *Span) Duration() time.Duration {
	if span.EndedAt.IsZero() {
		return time.Since(span.StartedAt)
	}
	return span.EndedAt.Sub(span.StartedAt)
}

func (span *Span) Finished() bool {
	return !span.EndedAt.IsZero()
}

func (span *Span) Label() string {
	if span.Success {
		return span.Name + ":ok"
	}
	return span.Name + ":failed"
}

func WithSpan(ctx context.Context, name string, fn func(context.Context) error) error {
	child, span := Start(ctx, name)
	err := fn(child)
	span.Finish(err == nil, errorMessage(err))
	return err
}

func errorMessage(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
