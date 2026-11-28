package log

import (
	"testing"

	"github.com/ace-zhaoy/glog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest/observer"
)

func setTestLogger(t *testing.T, l *glog.Logger) {
	t.Helper()
	previous := Logger()
	t.Cleanup(func() { SetLogger(previous) })
	SetLogger(l)
}

func TestDefaultFormatting(t *testing.T) {
	core, logs := observer.New(glog.LevelInfo)
	setTestLogger(t, Logger().WithOptions(glog.WrapCore(func(glog.Core) glog.Core { return core })))
	Info("request %d", 42)
	Info("request", "id", 42)

	entries := logs.All()
	require.Len(t, entries, 2)
	assert.Equal(t, "request 42", entries[0].Message)
	assert.Empty(t, entries[0].Context)
	assert.Equal(t, []glog.Field{glog.Int("id", 42)}, entries[1].Context)
}

func TestLogger(t *testing.T) {
	l := &glog.Logger{}
	setTestLogger(t, l)
	assert.Equal(t, l, Logger(), "Expected logger to be set and retrieved correctly")
}

func TestSetLogger(t *testing.T) {
	l := &glog.Logger{}
	setTestLogger(t, l)
	assert.Equal(t, l, Logger(), "Expected logger to be set and retrieved correctly")
}

func TestWithFormatEnable(t *testing.T) {
	l := &glog.Logger{}
	setTestLogger(t, l)
	assert.NotNil(t, WithFormatEnable(), "Expected WithFormatEnable to return a logger")
}

func TestWithFormatDisable(t *testing.T) {
	l := &glog.Logger{}
	setTestLogger(t, l)
	assert.NotNil(t, WithFormatDisable(), "Expected WithFormatDisable to return a logger")
}
