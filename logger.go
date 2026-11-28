package glog

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/ace-zhaoy/glog/stacktrace"
	"go.uber.org/zap/zapcore"
)

const (
	callerSkipOffset = 3
)

func NewDefault(opts ...Option) (*Logger, error) {
	return NewDefaultConfig().Build(opts...)
}

type Logger struct {
	core       Core
	name       string
	addCaller  bool
	stackLevel LevelEnabler
	callerSkip int

	formatEnabled   bool
	contextHandlers []ContextHandler
}

func NewLogger(core Core, opts ...Option) *Logger {
	l := &Logger{
		core: core,
	}
	return l.WithOptions(opts...)
}

func (l *Logger) clone() *Logger {
	c := *l
	contextHandlers := make([]ContextHandler, len(l.contextHandlers))
	copy(contextHandlers, l.contextHandlers)
	c.contextHandlers = contextHandlers
	return &c
}

func (l *Logger) formatMessage(msg string, args []any) (message string, formatted bool) {
	message = msg
	if !l.formatEnabled || len(args) == 0 {
		return
	}

	for i := 0; i < len(args); i++ {
		if _, ok := args[i].(Field); ok {
			return
		}
	}

	if countPercent(msg) != len(args) {
		return
	}

	return fmt.Sprintf(msg, args...), true
}

func (l *Logger) With(args ...any) *Logger {
	if len(args) == 0 {
		return l
	}
	log := l.clone()
	log.core = l.core.With(argsToFields(args))
	return log
}

func (l *Logger) WithOptions(opts ...Option) *Logger {
	if len(opts) == 0 {
		return l
	}
	log := l.clone()
	for _, opt := range opts {
		opt.apply(log)
	}
	return log
}

func (l *Logger) WithFormat(formatEnabled bool) *Logger {
	if l.formatEnabled == formatEnabled {
		return l
	}
	log := l.clone()
	log.formatEnabled = formatEnabled
	return log
}

func (l *Logger) WithFormatEnable() *Logger {
	return l.WithFormat(true)
}

func (l *Logger) WithFormatDisable() *Logger {
	return l.WithFormat(false)
}

func (l *Logger) WithContext(ctx context.Context) *Logger {
	if ctx == nil || len(l.contextHandlers) == 0 {
		return l
	}

	log := l.clone()
	log.core = l.core.With(l.contextRecord(ctx, 0).Fields())

	return log
}

func (l *Logger) contextRecord(ctx context.Context, extra int) *Record {
	record := NewRecordWithCapacity(len(l.contextHandlers) + extra)
	if ctx != nil {
		for _, handler := range l.contextHandlers {
			handler(ctx, record)
		}
	}
	return record
}

func (l *Logger) Enabled(lvl Level) bool {
	return l.core.Enabled(lvl)
}

func (l *Logger) checkAt(lvl Level, msg string, t time.Time) *zapcore.CheckedEntry {
	return l.core.Check(zapcore.Entry{
		LoggerName: l.name,
		Time:       t,
		Level:      lvl,
		Message:    msg,
	}, nil)
}

func (l *Logger) check(lvl Level, msg string) *zapcore.CheckedEntry {
	ce := l.checkAt(lvl, msg, time.Now())
	if ce == nil {
		return nil
	}

	addStack := l.stackLevel != nil && l.stackLevel.Enabled(ce.Level)
	if !l.addCaller && !addStack {
		return ce
	}

	stackDepth := stacktrace.First
	if addStack {
		stackDepth = stacktrace.Full
	}

	stack := stacktrace.Capture(l.callerSkip+callerSkipOffset, stackDepth)
	defer stack.Free()

	frame, _ := stack.Next()
	l.setSource(ce, frame, addStack, stack)
	return ce
}

func (l *Logger) setSource(ce *zapcore.CheckedEntry, frame runtime.Frame, addStack bool, rest *stacktrace.Stack) {
	if frame.PC == 0 {
		return
	}
	if l.addCaller {
		ce.Caller = zapcore.EntryCaller{
			Defined:  true,
			PC:       frame.PC,
			File:     frame.File,
			Line:     frame.Line,
			Function: frame.Function,
		}
	}

	if addStack {
		formatter := stacktrace.GetFormatter()
		defer formatter.Free()

		formatter.FormatFrame(frame)
		if rest != nil {
			formatter.FormatStack(rest)
		}

		ce.Stack = formatter.String()
	}
}

// CheckRecord checks externally captured log metadata and returns the context
// fields for the accepted entry. The caller must Write a non-nil entry.
// pc is a return PC from runtime.Callers; zero means the source is unknown.
func (l *Logger) CheckRecord(ctx context.Context, lvl Level, msg string, t time.Time, pc uintptr) (*zapcore.CheckedEntry, []Field) {
	ce := l.checkAt(lvl, msg, t)
	if ce == nil {
		return nil, nil
	}
	if pc != 0 {
		addStack := l.stackLevel != nil && l.stackLevel.Enabled(ce.Level)
		if l.addCaller || addStack {
			frame, _ := runtime.CallersFrames([]uintptr{pc}).Next()
			l.setSource(ce, frame, addStack, nil)
		}
	}
	return ce, l.contextRecord(ctx, 0).Fields()
}

func (l *Logger) log(ctx context.Context, lvl Level, msg string, args ...any) {
	if !l.core.Enabled(lvl) {
		return
	}

	msg, msgFormatted := l.formatMessage(msg, args)
	ce := l.check(lvl, msg)
	if ce == nil {
		return
	}

	var fields []Field
	if !msgFormatted {
		fields = argsToFields(args)
	}

	record := l.contextRecord(ctx, len(fields))
	record.AddFields(fields...)

	ce.Write(record.Fields()...)
}

func (l *Logger) logFields(ctx context.Context, lvl Level, msg string, fields ...Field) {
	if !l.core.Enabled(lvl) {
		return
	}

	ce := l.check(lvl, msg)
	if ce == nil {
		return
	}

	record := l.contextRecord(ctx, len(fields))
	record.AddFields(fields...)

	ce.Write(record.Fields()...)
}

func (l *Logger) LogFields(ctx context.Context, lvl Level, msg string, fields ...Field) {
	l.logFields(ctx, lvl, msg, fields...)
}

func (l *Logger) LogContext(ctx context.Context, lvl Level, msg string, args ...any) {
	l.log(ctx, lvl, msg, args...)
}

func (l *Logger) Log(lvl Level, msg string, args ...any) {
	l.log(nil, lvl, msg, args...)
}

func (l *Logger) Debug(msg string, args ...any) {
	l.log(nil, LevelDebug, msg, args...)
}

func (l *Logger) DebugContext(ctx context.Context, msg string, args ...any) {
	l.log(ctx, LevelDebug, msg, args...)
}

func (l *Logger) Info(msg string, args ...any) {
	l.log(nil, LevelInfo, msg, args...)
}

func (l *Logger) InfoContext(ctx context.Context, msg string, args ...any) {
	l.log(ctx, LevelInfo, msg, args...)
}

func (l *Logger) Warn(msg string, args ...any) {
	l.log(nil, LevelWarn, msg, args...)
}

func (l *Logger) WarnContext(ctx context.Context, msg string, args ...any) {
	l.log(ctx, LevelWarn, msg, args...)
}

func (l *Logger) Error(msg string, args ...any) {
	l.log(nil, LevelError, msg, args...)
}

func (l *Logger) ErrorContext(ctx context.Context, msg string, args ...any) {
	l.log(ctx, LevelError, msg, args...)
}

func (l *Logger) Sync() error {
	return l.core.Sync()
}

func countPercent(s string) int {
	count, length := 0, len(s)
	for i := 0; i < length; i++ {
		if s[i] == '%' {
			if i+1 < length && s[i+1] == '%' {
				i++
			} else {
				count++
			}
		}
	}
	return count
}
