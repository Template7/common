package logger

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func observed() (*Logger, *observer.ObservedLogs) {
	core, logs := observer.New(zapcore.DebugLevel)
	return &Logger{core: zap.New(core).Sugar()}, logs
}

func field(t *testing.T, e observer.LoggedEntry, key string) any {
	t.Helper()
	v, ok := e.ContextMap()[key]
	if !ok {
		t.Fatalf("entry %q has no field %q: %v", e.Message, key, e.ContextMap())
	}
	return v
}

func TestWithContext_KeepsTheTraceId(t *testing.T) {
	l, logs := observed()
	ctx := WithTraceId(context.Background(), "t-1")

	got := l.WithContext(ctx)
	got.Info("hi")

	if id := field(t, logs.All()[0], TraceIdKey); id != "t-1" {
		t.Fatalf("traceId = %v, want t-1", id)
	}
	if TraceId(got.Context()) != "t-1" {
		t.Fatalf("Context() lost the trace id")
	}
}

func TestWithContext_AddsATraceIdWhenMissing(t *testing.T) {
	for _, ctx := range []context.Context{context.Background(), nil} {
		l, logs := observed()
		got := l.WithContext(ctx)
		got.Info("hi")

		id, _ := field(t, logs.All()[0], TraceIdKey).(string)
		if id == "" {
			t.Fatal("no trace id added")
		}
		if TraceId(got.Context()) != id {
			t.Fatalf("Context() carries %q, the entry %q", TraceId(got.Context()), id)
		}
	}
}

func TestDerivedLoggersKeepTheContext(t *testing.T) {
	l, _ := observed()
	l = l.WithContext(WithTraceId(context.Background(), "t-2"))

	for name, d := range map[string]*Logger{
		"With":        l.With("k", "v"),
		"WithError":   l.WithError(errors.New("boom")),
		"WithService": l.WithService("svc"),
	} {
		if TraceId(d.Context()) != "t-2" {
			t.Errorf("%s dropped the context", name)
		}
	}
}

func TestWithError(t *testing.T) {
	l, logs := observed()

	l.WithError(nil).Info("no error")
	l.WithError(errors.New("boom")).Info("error")

	if _, ok := logs.All()[0].ContextMap()["error"]; ok {
		t.Error("WithError(nil) added an error field")
	}
	if e := field(t, logs.All()[1], "error"); e != "boom" {
		t.Errorf("error = %v, want boom", e)
	}
}

func TestNew_Levels(t *testing.T) {
	tests := []struct {
		level string
		want  zapcore.Level
	}{
		{"debug", zapcore.DebugLevel},
		{"INFO", zapcore.InfoLevel},
		{"Warn", zapcore.WarnLevel},
		{"error", zapcore.ErrorLevel},
		{"fatal", zapcore.DebugLevel}, // not offered
		{"bogus", zapcore.DebugLevel},
		{"", zapcore.DebugLevel},
	}
	for _, tt := range tests {
		l := New(tt.level, "console", "v1")
		if got := l.core.Level(); got != tt.want {
			t.Errorf("New(%q) level = %v, want %v", tt.level, got, tt.want)
		}
		if GetLogger() != l {
			t.Errorf("GetLogger() is not the logger New(%q) built", tt.level)
		}
	}
}

func TestGetLogger_BeforeNew(t *testing.T) {
	instance.Store(nil)
	t.Cleanup(func() { instance.Store(nil) })

	l := GetLogger()
	if l == nil {
		t.Fatal("GetLogger() = nil before New")
	}
	if GetLogger() != l {
		t.Fatal("GetLogger() built a second logger")
	}
	l.Info("works")
}
