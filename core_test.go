package glog

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestCoreConfig_buildEncoder(t *testing.T) {
	cfg := CoreConfig{
		Encoding:      "json",
		EncoderConfig: zapcore.EncoderConfig{},
	}

	enc, err := cfg.buildEncoder()
	assert.NoError(t, err, "Expected no error when building JSON encoder")
	assert.IsType(t, zapcore.NewJSONEncoder(zapcore.EncoderConfig{}), enc, "Expected JSON encoder")

	cfg.Encoding = "console"
	enc, err = cfg.buildEncoder()
	assert.NoError(t, err, "Expected no error when building Console encoder")
	assert.IsType(t, zapcore.NewConsoleEncoder(zapcore.EncoderConfig{}), enc, "Expected Console encoder")

	cfg.Encoding = "unsupported"
	enc, err = cfg.buildEncoder()
	assert.Error(t, err, "Expected error for unsupported encoding")
}

func TestCoreConfigEntryTime(t *testing.T) {
	for _, encoding := range []string{"json", "console"} {
		t.Run(encoding, func(t *testing.T) {
			cfg := NewDefaultConfig().Core
			cfg.Encoding = encoding
			enc, err := cfg.buildEncoder()
			require.NoError(t, err)
			var calls int
			bound := enc.Clone()
			zap.Object("bound", zapcore.ObjectMarshalerFunc(func(e zapcore.ObjectEncoder) error {
				calls++
				e.AddInt("n", calls)
				return nil
			})).AddTo(bound)
			zap.Namespace("group").AddTo(bound)
			require.Equal(t, 1, calls)

			fields := []Field{zap.Time("attrTime", time.Time{}), zap.Int("site", 2)}
			for _, when := range []time.Time{time.Time{}, time.Unix(1, 0).UTC(), {}} {
				ent := zapcore.Entry{Time: when, Level: LevelInfo, LoggerName: "worker", Message: "msg", Stack: "trace"}
				buf, err := bound.EncodeEntry(ent, fields)
				require.NoError(t, err)
				got := buf.String()
				buf.Free()

				// The wire format should match stock zap with only the entry time key toggled.
				wantCfg := cfg.EncoderConfig
				if when.IsZero() {
					wantCfg.TimeKey = ""
				}
				newEncoder := zapcore.NewJSONEncoder
				if encoding == "console" {
					newEncoder = zapcore.NewConsoleEncoder
				}
				wantEnc := newEncoder(wantCfg)
				zap.Object("bound", zapcore.ObjectMarshalerFunc(func(e zapcore.ObjectEncoder) error {
					e.AddInt("n", 1)
					return nil
				})).AddTo(wantEnc)
				zap.Namespace("group").AddTo(wantEnc)
				want, err := wantEnc.EncodeEntry(ent, fields)
				require.NoError(t, err)
				require.Equal(t, want.String(), got)
				want.Free()
			}
			require.Equal(t, 1, calls)
		})
	}
}

func TestCoreConfigEntryLayout(t *testing.T) {
	when := time.Unix(1, 0).UTC()
	for _, encoding := range []string{"json", "console"} {
		for _, tt := range []struct {
			name   string
			time   time.Time
			stack  string
			fields []Field
		}{
			{"empty", time.Time{}, "", nil},
			{"metadata only", when, "", nil},
			{"stack only", time.Time{}, "trace", nil},
			{"stack after metadata", when, "trace", nil},
			{"fields then stack", time.Time{}, "trace", []Field{zap.Int("n", 1)}},
			{"metadata then fields", when, "", []Field{zap.Int("n", 1)}},
		} {
			t.Run(encoding+"/"+tt.name, func(t *testing.T) {
				cfg := CoreConfig{Encoding: encoding, EncoderConfig: EncoderConfig{
					TimeKey: "ts", StacktraceKey: "stack", ConsoleSeparator: " | ", LineEnding: "\r\n",
					EncodeTime: func(ts time.Time, enc zapcore.PrimitiveArrayEncoder) {
						require.False(t, ts.IsZero(), "absent timestamps must not invoke the time encoder")
						enc.AppendInt64(ts.Unix())
					},
				}}
				enc, err := cfg.buildEncoder()
				require.NoError(t, err)
				ent := zapcore.Entry{Time: tt.time, Stack: tt.stack}
				got, err := enc.EncodeEntry(ent, tt.fields)
				require.NoError(t, err)
				defer got.Free()

				ref := zapcore.NewJSONEncoder
				if encoding == "console" {
					ref = zapcore.NewConsoleEncoder
				}
				if tt.time.IsZero() {
					cfg.EncoderConfig.TimeKey = ""
				}
				want, err := ref(cfg.EncoderConfig).EncodeEntry(ent, tt.fields)
				require.NoError(t, err)
				defer want.Free()
				require.Equal(t, want.String(), got.String())
			})
		}
	}
}

func TestCoreConfig_openSinks(t *testing.T) {
	cfg := CoreConfig{
		OutputPaths: []string{"stdout"},
	}

	sink, err := cfg.openSinks()
	assert.NoError(t, err, "Expected no error when opening stdout sink")
	assert.NotNil(t, sink, "Expected valid WriteSyncer sink")

	cfg.OutputPaths = []string{""}
	sink, err = cfg.openSinks()
	assert.Error(t, err, "Expected error when opening invalid path sink")
}

func TestCoreConfig_Build(t *testing.T) {
	lvl := zapcore.InfoLevel
	cfg := CoreConfig{
		Encoding:      "json",
		EncoderConfig: zapcore.EncoderConfig{},
		OutputPaths:   []string{"stdout"},
	}

	core, err := cfg.Build(lvl)
	assert.NoError(t, err, "Expected no error when building Core")
	assert.NotNil(t, core, "Expected valid Core")

	core, err = cfg.Build(nil)
	assert.Error(t, err, "A core without a level enabler cannot log")
	assert.Nil(t, core)

	cfg.Encoding = "unsupported"
	core, err = cfg.Build(lvl)
	assert.Error(t, err, "Expected error when building Core with unsupported encoding")
}
