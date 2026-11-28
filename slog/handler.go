//go:build go1.21

package slog

import (
	"context"
	"log/slog"
	"slices"

	"github.com/ace-zhaoy/glog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Handler struct {
	l      *glog.Logger
	groups []glog.Field // namespaces not yet populated by WithAttrs
}

var _ slog.Handler = (*Handler)(nil)

func NewHandler(l *glog.Logger) *Handler {
	return &Handler{
		l: l,
	}
}

func (h *Handler) Enabled(_ context.Context, lvl slog.Level) bool {
	return h.l.Enabled(LevelConverter(lvl))
}

func (h *Handler) Handle(ctx context.Context, record slog.Record) error {
	ce, fields := h.l.CheckRecord(ctx, LevelConverter(record.Level), record.Message, record.Time, record.PC)
	if ce == nil {
		return nil
	}

	record.Attrs(func(attr slog.Attr) bool {
		if f := attr2Field(attr); f.Type != zapcore.SkipType {
			fields = append(fields, f)
		}
		return true
	})
	if len(fields) != 0 && len(h.groups) != 0 {
		fields = append(slices.Clip(h.groups), fields...)
	}
	ce.Write(fields...)
	return nil
}

func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}

	fields := make([]any, 0, len(h.groups)+len(attrs))
	for _, group := range h.groups {
		fields = append(fields, group)
	}
	for _, attr := range attrs {
		if f := attr2Field(attr); f.Type != zapcore.SkipType {
			fields = append(fields, f)
		}
	}
	if len(fields) == len(h.groups) {
		return h
	}
	return &Handler{l: h.l.With(fields...)}
}

func (h *Handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	return &Handler{l: h.l, groups: append(slices.Clip(h.groups), glog.Namespace(name))}
}

func LevelConverter(lvl slog.Level) glog.Level {
	switch {
	case lvl >= slog.LevelError:
		return glog.LevelError
	case lvl >= slog.LevelWarn:
		return glog.LevelWarn
	case lvl >= slog.LevelInfo:
		return glog.LevelInfo
	default:
		return glog.LevelDebug
	}
}

func attr2Field(attr slog.Attr) glog.Field {
	attr.Value = attr.Value.Resolve()
	if attr.Equal(slog.Attr{}) {
		return zap.Skip()
	}

	switch attr.Value.Kind() {
	case slog.KindBool:
		return zap.Bool(attr.Key, attr.Value.Bool())
	case slog.KindDuration:
		return zap.Duration(attr.Key, attr.Value.Duration())
	case slog.KindFloat64:
		return zap.Float64(attr.Key, attr.Value.Float64())
	case slog.KindInt64:
		return zap.Int64(attr.Key, attr.Value.Int64())
	case slog.KindString:
		return zap.String(attr.Key, attr.Value.String())
	case slog.KindTime:
		return zap.Time(attr.Key, attr.Value.Time())
	case slog.KindUint64:
		return zap.Uint64(attr.Key, attr.Value.Uint64())
	case slog.KindGroup:
		var val group
		for _, child := range attr.Value.Group() {
			if f := attr2Field(child); f.Type != zapcore.SkipType {
				val = append(val, f)
			}
		}
		if len(val) == 0 {
			return zap.Skip()
		}
		if attr.Key == "" {
			return zap.Inline(val)
		}
		return zap.Object(attr.Key, val)
	default:
		return zap.Any(attr.Key, attr.Value.Any())
	}
}

type group []glog.Field

func (g group) MarshalLogObject(enc zapcore.ObjectEncoder) error {
	for _, f := range g {
		f.AddTo(enc)
	}
	return nil
}
