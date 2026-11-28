package glog

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestConfig_Build(t *testing.T) {
	cfg := NewDefaultConfig()
	logger, err := cfg.Build()
	if err != nil {
		t.Errorf("Expected no error, but got %v", err)
	}
	if logger == nil {
		t.Error("Expected logger to be created, but got nil")
	}

	stackLevel := LevelError
	cfg = &Config{
		Level:      LevelInfo,
		AddCaller:  true,
		StackLevel: &stackLevel,
		Sampling: &SamplingConfig{
			Initial:    50,
			Thereafter: 50,
		},
		Core: CoreConfig{
			Encoding: "json",
		},
	}
	logger, err = cfg.Build()
	if err != nil {
		t.Errorf("Expected no error, but got %v", err)
	}
	if logger == nil {
		t.Error("Expected logger to be created, but got nil")
	}
}

func TestConfigOmittedLevel(t *testing.T) {
	cfg := Config{Core: CoreConfig{Encoding: "json"}}
	logger, err := cfg.Build()
	require.NoError(t, err)
	require.True(t, logger.Enabled(LevelInfo))
	require.False(t, logger.Enabled(LevelDebug))
}

func TestConfigLazyFields(t *testing.T) {
	for _, tt := range []struct {
		name     string
		disabled bool
		want     []string
	}{
		{"lazy", false, []string{"first", "second"}},
		{"eager", true, []string{"original", "original"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{LazyDisabled: tt.disabled, InitialFields: map[string]any{"initial": "value"}}
			var out bytes.Buffer
			core := zapcore.NewCore(zapcore.NewJSONEncoder(EncoderConfig{}), zapcore.AddSync(&out), LevelInfo)
			value := bytes.NewBufferString("original")
			logger := NewLogger(core, cfg.buildOptions()...).With(Stringer("bound", value))
			for i, s := range []string{"first", "second"} {
				value.Reset()
				value.WriteString(s)
				logger.Info("message", "site", s)
				require.JSONEq(t, `{"initial":"value","bound":"`+tt.want[i]+`","site":"`+s+`"}`, out.String())
				out.Reset()
			}
		})
	}
}
