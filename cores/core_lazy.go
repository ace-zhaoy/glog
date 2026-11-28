package cores

import (
	"go.uber.org/zap/zapcore"
)

type LazyCore struct {
	core zapcore.Core

	fields []zapcore.Field
}

var _ zapcore.Core = (*LazyCore)(nil)

// NewLazyCore defers binding fields to the underlying core until each entry is checked.
func NewLazyCore(core zapcore.Core, fields ...zapcore.Field) *LazyCore {
	return &LazyCore{
		core:   core,
		fields: append([]zapcore.Field(nil), fields...),
	}
}

func (l *LazyCore) appendFields(fields []zapcore.Field) []zapcore.Field {
	// Never append into the backing array shared by other writes.
	return append(l.fields[:len(l.fields):len(l.fields)], fields...)
}

func (l *LazyCore) Enabled(lvl zapcore.Level) bool {
	return l.core.Enabled(lvl)
}

func (l *LazyCore) With(fields []zapcore.Field) zapcore.Core {
	return &LazyCore{core: l.core, fields: l.appendFields(fields)}
}

func (l *LazyCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if len(l.fields) == 0 {
		return l.core.Check(ent, ce)
	}
	if !l.Enabled(ent.Level) {
		return ce
	}
	return l.core.With(l.fields).Check(ent, ce)
}

func (l *LazyCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	if len(l.fields) != 0 {
		fields = l.appendFields(fields)
	}
	return l.core.Write(ent, fields)
}

func (l *LazyCore) Sync() error {
	return l.core.Sync()
}
