package cores

import (
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestLazyCoreCheckedFields(t *testing.T) {
	infoCore, infoLogs := observer.New(zapcore.InfoLevel)
	errorCore, errorLogs := observer.New(zapcore.ErrorLevel)
	sampled := zapcore.NewSamplerWithOptions(infoCore, time.Hour, 1, 0)
	base := []zapcore.Field{zap.String("base", "original")}
	logger := zap.New(NewLazyCore(zapcore.NewTee(sampled, errorCore), base...))
	base[0] = zap.String("base", "changed")
	child := logger.With(zap.String("child", "value"))

	child.Info("repeated", zap.String("site", "first"))
	child.Info("repeated", zap.String("site", "dropped"))
	logger.Error("parent")

	entries := infoLogs.All()
	require.Len(t, entries, 2)
	assert.Equal(t, []zapcore.Field{
		zap.String("base", "original"), zap.String("child", "value"), zap.String("site", "first"),
	}, entries[0].Context)
	assert.Equal(t, []zapcore.Field{zap.String("base", "original")}, entries[1].Context)
	require.Len(t, errorLogs.All(), 1)
	assert.Equal(t, entries[1], errorLogs.All()[0])
}

func TestLazyCoreConcurrentWrites(t *testing.T) {
	core, logs := observer.New(zapcore.InfoLevel)
	base := make([]zapcore.Field, 1, 2)
	base[0] = zap.String("base", "value")
	lazy := NewLazyCore(core, base...)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			if err := lazy.Write(zapcore.Entry{Message: id}, []zapcore.Field{zap.String("id", id)}); err != nil {
				t.Error(err)
			}
		}(strconv.Itoa(i))
	}
	wg.Wait()

	require.Len(t, logs.All(), 16)
	for _, entry := range logs.All() {
		assert.Equal(t, []zapcore.Field{base[0], zap.String("id", entry.Message)}, entry.Context)
	}
	assert.Equal(t, zapcore.Field{}, base[:2][1])
}

type mockCore struct {
	enabled bool
	fields  []zapcore.Field
}

func (m *mockCore) Enabled(lvl zapcore.Level) bool {
	return m.enabled
}

func (m *mockCore) With(fields []zapcore.Field) zapcore.Core {
	return &mockCore{
		enabled: m.enabled,
		fields:  append(m.fields, fields...),
	}
}

func (m *mockCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	return ce
}

func (m *mockCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	m.fields = append(m.fields, fields...)
	return nil
}

func (m *mockCore) Sync() error {
	return nil
}

func TestNewLazyCore(t *testing.T) {
	core := &mockCore{}
	lazyCore := NewLazyCore(core)
	assert.NotNil(t, lazyCore, "Expected NewLazyCore to return a non-nil LazyCore")
}

func TestLazyCore_Enabled(t *testing.T) {
	core := &mockCore{enabled: true}
	lazyCore := NewLazyCore(core)
	assert.True(t, lazyCore.Enabled(zapcore.DebugLevel), "Expected Enabled to return true")
}

func TestLazyCore_With(t *testing.T) {
	core := &mockCore{}
	lazyCore := NewLazyCore(core)
	newCore := lazyCore.With([]zapcore.Field{zapcore.Field{Key: "key", Type: zapcore.StringType, String: "value"}})
	assert.NotNil(t, newCore, "Expected With to return a non-nil Core")
}

func TestLazyCore_Check(t *testing.T) {
	core := &mockCore{}
	lazyCore := NewLazyCore(core)
	entry := zapcore.Entry{}
	checkedEntry := &zapcore.CheckedEntry{}
	result := lazyCore.Check(entry, checkedEntry)
	assert.Equal(t, checkedEntry, result, "Expected Check to return the same CheckedEntry")
}

func TestLazyCore_Write(t *testing.T) {
	core := &mockCore{}
	lazyCore := NewLazyCore(core)
	entry := zapcore.Entry{}
	fields := []zapcore.Field{zapcore.Field{Key: "key", Type: zapcore.StringType, String: "value"}}
	err := lazyCore.Write(entry, fields)
	assert.NoError(t, err, "Expected Write to not return an error")
	assert.Equal(t, fields, core.fields, "Expected fields to be written to the core")
}

func TestLazyCore_Sync(t *testing.T) {
	core := &mockCore{}
	lazyCore := NewLazyCore(core)
	err := lazyCore.Sync()
	assert.NoError(t, err, "Expected Sync to not return an error")
}
