// Package logger is the structured logger shared by the Template7 services: a
// thin wrapper over zap that carries a trace id from the request context.
package logger

import (
	"context"
	"strings"
	"sync/atomic"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// TraceIdKey is the context key the trace id is read from. It is a plain
// string so that a gin.Context, whose Value finds the keys set with c.Set,
// works as the context too.
const TraceIdKey = "traceId"

// WithTraceId returns a copy of ctx that carries the trace id.
func WithTraceId(ctx context.Context, traceId string) context.Context {
	//nolint:staticcheck // SA1029: the string key is the contract, see TraceIdKey
	return context.WithValue(ctx, TraceIdKey, traceId)
}

// TraceId returns the trace id ctx carries, or "".
func TraceId(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(TraceIdKey).(string)
	return id
}

var (
	instance atomic.Pointer[Logger]

	levels = map[string]zapcore.Level{
		"debug": zapcore.DebugLevel,
		"info":  zapcore.InfoLevel,
		"warn":  zapcore.WarnLevel,
		"error": zapcore.ErrorLevel,
	}
)

type Logger struct {
	core *zap.SugaredLogger
	ctx  context.Context
}

func (l *Logger) derive(core *zap.SugaredLogger) *Logger {
	return &Logger{core: core, ctx: l.ctx}
}

func (l *Logger) With(key string, value any) *Logger {
	return l.derive(l.core.With(key, value))
}

// WithError adds the error under the key "error"; a nil error adds nothing.
func (l *Logger) WithError(err error) *Logger {
	if err == nil {
		return l
	}
	return l.derive(l.core.With("error", err.Error()))
}

func (l *Logger) WithService(service string) *Logger {
	return l.derive(l.core.With("service", service))
}

// WithContext adds the trace id ctx carries, or a new one if it carries none.
// Context returns ctx with that trace id.
func (l *Logger) WithContext(ctx context.Context) *Logger {
	if ctx == nil {
		ctx = context.Background()
	}
	id := TraceId(ctx)
	if id == "" {
		id = uuid.NewString()
		ctx = WithTraceId(ctx, id)
	}
	return &Logger{core: l.core.With(TraceIdKey, id), ctx: ctx}
}

// Context returns the context given to WithContext, with its trace id, or
// context.Background() if WithContext was not called.
func (l *Logger) Context() context.Context {
	if l.ctx == nil {
		return context.Background()
	}
	return l.ctx
}

func (l *Logger) Debug(msg string) { l.core.Debug(msg) }
func (l *Logger) Info(msg string)  { l.core.Info(msg) }
func (l *Logger) Warn(msg string)  { l.core.Warn(msg) }
func (l *Logger) Error(msg string) { l.core.Error(msg) }

// Panic logs the message and then panics.
func (l *Logger) Panic(msg string) { l.core.Panic(msg) }

// Sync flushes buffered entries; call it before the process exits.
func (l *Logger) Sync() error { return l.core.Sync() }

// New builds a logger that writes to stderr and makes it the one GetLogger
// returns.
//
// level is debug, info, warn or error, in any case; anything else means debug,
// with a warning. format "console" gives human-readable lines, anything else
// JSON. A non-empty version is added to every entry.
func New(level string, format string, version string) *Logger {
	l := build(level, format, version)
	instance.Store(l)
	return l
}

// GetLogger returns the logger the last call to New built or, before any call,
// a JSON logger at info level.
func GetLogger() *Logger {
	if l := instance.Load(); l != nil {
		return l
	}
	instance.CompareAndSwap(nil, build("info", "json", ""))
	return instance.Load()
}

func build(level string, format string, version string) *Logger {
	cfg := zap.NewProductionConfig()
	cfg.EncoderConfig.LevelKey = "logLevel"
	cfg.EncoderConfig.EncodeTime = zapcore.RFC3339NanoTimeEncoder
	if format == "console" {
		cfg.Encoding = "console"
	}

	lvl, known := levels[strings.ToLower(level)]
	if !known {
		lvl = zapcore.DebugLevel
	}
	cfg.Level = zap.NewAtomicLevelAt(lvl)

	z, err := cfg.Build(zap.AddCallerSkip(1))
	if err != nil {
		// only a bad output path or encoder fails here, and this config has neither
		panic("logger: " + err.Error())
	}

	s := z.Sugar()
	if version != "" {
		s = s.With("version", version)
	}
	l := &Logger{core: s}
	if !known {
		l.With("level", level).Warn("unknown log level, using debug")
	}
	return l
}
