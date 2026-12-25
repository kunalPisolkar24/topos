package observability

import (
	"context"
	"io"
	"os"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	logFieldService     = "service"
	logFieldVersion     = "version"
	logFieldEnvironment = "environment"
	logFieldTraceID     = "trace_id"
	logFieldSpanID      = "span_id"
)

// NewLogger builds the service's JSON logger on out (stdout when nil),
// tee'd with extraCore when one is supplied — the OTel bridge core on a
// wired boot. Blank identity fields are omitted, so the pre-config boot
// logger carries only what is known at that point.
func NewLogger(level, service, version, environment string, out io.Writer, extraCore zapcore.Core) *zap.Logger {
	if out == nil {
		out = os.Stdout
	}
	stdout := stripContextCore{Core: zapcore.NewCore(jsonEncoder(), zapcore.AddSync(out), parseLevel(level))}
	var core zapcore.Core = stdout
	if extraCore != nil {
		core = zapcore.NewTee(stdout, injectContextCore{Core: extraCore})
	}
	logger := zap.New(core, zap.AddStacktrace(zapcore.ErrorLevel))
	fields := make([]zapcore.Field, 0, 3)
	if service != "" {
		fields = append(fields, zap.String(logFieldService, service))
	}
	if version != "" {
		fields = append(fields, zap.String(logFieldVersion, version))
	}
	if environment != "" {
		fields = append(fields, zap.String(logFieldEnvironment, environment))
	}
	return logger.With(fields...)
}

// FromContext returns base carrying the context's trace and span ids when
// it has a valid span, so a record joins the trace that produced it on
// every sink: as fields for stdout, and as the emit context the OTel
// bridge stamps onto the record itself. A nil base logs nowhere.
func FromContext(ctx context.Context, base *zap.Logger) *zap.Logger {
	if base == nil {
		return zap.NewNop()
	}
	sc := trace.SpanContextFromContext(ctx)
	if !sc.IsValid() {
		return base
	}
	return base.With(
		zap.String(logFieldTraceID, sc.TraceID().String()),
		zap.String(logFieldSpanID, sc.SpanID().String()),
		contextField(ctx),
	)
}

// traceContextValue is the marker FromContext rides through zap fields:
// the stdout core strips it, and the bridge core turns it into the
// context field otelzap stamps trace ids from. It never reaches an encoder.
type traceContextValue struct {
	ctx context.Context
}

func contextField(ctx context.Context) zapcore.Field {
	return zapcore.Field{Key: "context", Type: zapcore.ReflectType, Interface: traceContextValue{ctx: ctx}}
}

func splitContext(fields []zapcore.Field) ([]zapcore.Field, context.Context) {
	rest := make([]zapcore.Field, 0, len(fields))
	var ctx context.Context
	for _, field := range fields {
		if marker, ok := field.Interface.(traceContextValue); ok && field.Key == "context" {
			ctx = marker.ctx
			continue
		}
		rest = append(rest, field)
	}
	return rest, ctx
}

// stripContextCore keeps the marker out of the stdout JSON encoder.
type stripContextCore struct {
	zapcore.Core
}

func (c stripContextCore) With(fields []zapcore.Field) zapcore.Core {
	rest, _ := splitContext(fields)
	return stripContextCore{Core: c.Core.With(rest)}
}

func (c stripContextCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	rest, _ := splitContext(fields)
	return c.Core.Write(ent, rest)
}

func (c stripContextCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

// injectContextCore hands the marker's context to the bridge core as the
// field otelzap reads the emit context from.
type injectContextCore struct {
	zapcore.Core
	ctx context.Context
}

func (c injectContextCore) With(fields []zapcore.Field) zapcore.Core {
	rest, ctx := splitContext(fields)
	if ctx == nil {
		ctx = c.ctx
	}
	return injectContextCore{Core: c.Core.With(rest), ctx: ctx}
}

func (c injectContextCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	rest, ctx := splitContext(fields)
	if ctx == nil {
		ctx = c.ctx
	}
	if ctx != nil {
		rest = append(rest, zap.Any("context", ctx))
	}
	return c.Core.Write(ent, rest)
}

func (c injectContextCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

func parseLevel(level string) zapcore.Level {
	var parsed zapcore.Level
	if err := parsed.UnmarshalText([]byte(level)); err != nil {
		return zapcore.InfoLevel
	}
	return parsed
}

func jsonEncoder() zapcore.Encoder {
	return zapcore.NewJSONEncoder(zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
	})
}
