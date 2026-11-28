//go:build go1.21

package slog

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/url"
	"runtime"
	"strconv"
	"sync/atomic"
	"testing"
	"testing/slogtest"
	"time"

	"github.com/ace-zhaoy/glog"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

type memorySink struct{ bytes.Buffer }

func (*memorySink) Close() error { return nil }
func (*memorySink) Sync() error  { return nil }

var sinkID atomic.Uint64

func TestHandlerJSON(t *testing.T) {
	var out memorySink
	scheme := "slogtest" + strconv.FormatUint(sinkID.Add(1), 10)
	require.NoError(t, zap.RegisterSink(scheme, func(*url.URL) (zap.Sink, error) { return &out, nil }))

	cfg := glog.NewDefaultConfig()
	cfg.Core.OutputPaths = []string{scheme + ":///"}
	cfg.Core.EncoderConfig.TimeKey = slog.TimeKey
	l, err := cfg.Build()
	require.NoError(t, err)
	require.NoError(t, slogtest.TestHandler(NewHandler(l), func() []map[string]any {
		dec := json.NewDecoder(bytes.NewReader(out.Bytes()))
		var entries []map[string]any
		for {
			var entry map[string]any
			err := dec.Decode(&entry)
			if err == io.EOF {
				return entries
			}
			require.NoError(t, err)
			entries = append(entries, entry)
		}
	}))
}

func TestHandlerRecordMetadata(t *testing.T) {
	core, logs := observer.New(glog.LevelInfo)
	h := NewHandler(glog.NewLogger(core, glog.WithName("worker"), glog.AddCaller(), glog.WithStack(glog.LevelError)))
	when := time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC)
	var pcs [1]uintptr
	runtime.Callers(1, pcs[:])
	frame, _ := runtime.CallersFrames(pcs[:]).Next()
	require.NoError(t, h.Handle(context.Background(), slog.NewRecord(when, slog.LevelError, "replayed", pcs[0])))
	require.NoError(t, h.Handle(context.Background(), slog.NewRecord(time.Time{}, slog.LevelError, "no source", 0)))

	entries := logs.All()
	require.Len(t, entries, 2)
	require.Equal(t, when, entries[0].Time)
	require.Equal(t, "worker", entries[0].LoggerName)
	require.Equal(t, frame.File, entries[0].Caller.File)
	require.Equal(t, frame.Line, entries[0].Caller.Line)
	require.Equal(t, frame.Function, entries[0].Caller.Function)
	require.Contains(t, entries[0].Stack, frame.Function)
	require.NotContains(t, entries[0].Stack, "(*Handler).Handle")
	require.True(t, entries[1].Time.IsZero())
	require.False(t, entries[1].Caller.Defined)
	require.Empty(t, entries[1].Stack)
}

type logValueFunc func() slog.Value

func (f logValueFunc) LogValue() slog.Value { return f() }

func TestHandlerSamplingUsesRecordTime(t *testing.T) {
	core, logs := observer.New(glog.LevelInfo)
	core = zapcore.NewSamplerWithOptions(core, time.Second, 1, 0)
	var ctxCalls, attrCalls int
	h := NewHandler(glog.NewLogger(core, glog.WithContextHandlers(func(_ context.Context, r *glog.Record) {
		ctxCalls++
		r.Add("ctx", ctxCalls)
	})))
	start := time.Unix(1700000000, 0)
	for _, delta := range []time.Duration{0, time.Millisecond, time.Second} {
		r := slog.NewRecord(start.Add(delta), slog.LevelInfo, "repeat", 0)
		r.AddAttrs(slog.Any("seq", logValueFunc(func() slog.Value {
			attrCalls++
			return slog.IntValue(attrCalls)
		})))
		require.NoError(t, h.Handle(context.Background(), r))
	}
	entries := logs.All()
	require.Len(t, entries, 2)
	require.Equal(t, start, entries[0].Time)
	require.Equal(t, start.Add(time.Second), entries[1].Time)
	require.Equal(t, 2, ctxCalls)
	require.Equal(t, 2, attrCalls)
}

func TestHandlerEmptyGroupsAndContext(t *testing.T) {
	core, logs := observer.New(glog.LevelInfo)
	h := NewHandler(glog.NewLogger(core, glog.WithContextHandlers(glog.BuildContextHandler("request"))))
	l := slog.New(h).With("root", true).WithGroup("outer").With("bound", 1).WithGroup("inner")
	calls := 0
	empty := slog.Any("value", logValueFunc(func() slog.Value {
		calls++
		return slog.GroupValue()
	}))
	l.Info("empty", slog.Group("nested", empty))
	ctx := context.WithValue(context.Background(), "request", "id")
	l.With(slog.Group("empty", slog.Attr{})).InfoContext(ctx, "context only")
	entries := logs.All()
	require.Len(t, entries, 2)
	require.Equal(t, map[string]any{"root": true, "outer": map[string]any{"bound": int64(1)}}, entries[0].ContextMap())
	require.Equal(t, map[string]any{"root": true, "outer": map[string]any{
		"bound": int64(1), "inner": map[string]any{"request": "id"},
	}}, entries[1].ContextMap())
	require.Equal(t, 1, calls)
}

func TestHandler_Enabled(t *testing.T) {
	logger, _ := glog.NewDefault()
	handler := NewHandler(logger)

	tests := []struct {
		level    slog.Level
		expected bool
	}{
		{slog.LevelDebug, true},
		{slog.LevelInfo, true},
		{slog.LevelWarn, true},
		{slog.LevelError, true},
	}

	for _, tt := range tests {
		t.Run(tt.level.String(), func(t *testing.T) {
			if got := handler.Enabled(context.Background(), tt.level); got != tt.expected {
				t.Errorf("Enabled() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestHandler_Handle(t *testing.T) {
	logger, _ := glog.NewDefault()
	handler := NewHandler(logger)

	record := slog.Record{
		Level:   slog.LevelInfo,
		Message: "test message",
	}

	err := handler.Handle(context.Background(), record)
	if err != nil {
		t.Errorf("Handle() error = %v", err)
	}
}

func TestHandler_WithAttrs(t *testing.T) {
	logger, _ := glog.NewDefault()
	handler := NewHandler(logger)

	attrs := []slog.Attr{
		{Key: "key1", Value: slog.StringValue("value1")},
		{Key: "key2", Value: slog.IntValue(2)},
	}

	newHandler := handler.WithAttrs(attrs)
	if newHandler == handler {
		t.Errorf("WithAttrs() did not return a new handler")
	}
}

func TestHandler_WithGroup(t *testing.T) {
	logger, _ := glog.NewDefault()
	handler := NewHandler(logger)

	newHandler := handler.WithGroup("group")
	if newHandler == handler {
		t.Errorf("WithGroup() did not return a new handler")
	}
}

func TestLevelConverter(t *testing.T) {
	tests := []struct {
		level    slog.Level
		expected glog.Level
	}{
		{slog.LevelDebug, glog.LevelDebug},
		{slog.LevelInfo, glog.LevelInfo},
		{slog.LevelWarn, glog.LevelWarn},
		{slog.LevelError, glog.LevelError},
	}

	for _, tt := range tests {
		t.Run(tt.level.String(), func(t *testing.T) {
			if got := LevelConverter(tt.level); got != tt.expected {
				t.Errorf("LevelConverter() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestAttr2Field(t *testing.T) {
	tests := []struct {
		attr     slog.Attr
		expected zapcore.Field
	}{
		{slog.Attr{Key: "key", Value: slog.StringValue("value")}, zap.String("key", "value")},
		{slog.Attr{Key: "key", Value: slog.IntValue(1)}, zap.Int64("key", 1)},
		{slog.Attr{Key: "key", Value: slog.GroupValue()}, zap.Skip()},
	}

	for _, tt := range tests {
		t.Run(tt.attr.Key, func(t *testing.T) {
			if got := attr2Field(tt.attr); got != tt.expected {
				t.Errorf("Attr2Field() = %v, want %v", got, tt.expected)
			}
		})
	}
}
