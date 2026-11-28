package glog

import (
	"go.uber.org/zap/buffer"
	"go.uber.org/zap/zapcore"
)

// Zap's Go 1.18-compatible encoders always write a configured time key. Keep
// entry metadata separate so omitting it never replays With fields or moves
// them out of an open namespace.
type entryTimeEncoder struct {
	zapcore.Encoder
	timed, untimed zapcore.Encoder
	console        bool
	separator      string
	lineEnding     string
}

func newEntryTimeEncoder(newEncoder func(EncoderConfig) zapcore.Encoder, cfg EncoderConfig, console bool) *entryTimeEncoder {
	e := &entryTimeEncoder{console: console, separator: cfg.ConsoleSeparator}
	if e.separator == "" {
		e.separator = "\t"
	}
	if !cfg.SkipLineEnding {
		e.lineEnding = cfg.LineEnding
		if e.lineEnding == "" {
			e.lineEnding = zapcore.DefaultLineEnding
		}
	}
	cfg.SkipLineEnding = true
	header := cfg
	header.StacktraceKey = ""
	e.timed = newEncoder(header)
	header.TimeKey = ""
	e.untimed = newEncoder(header)

	cfg.LevelKey, cfg.TimeKey, cfg.NameKey = "", "", ""
	cfg.CallerKey, cfg.FunctionKey, cfg.MessageKey = "", "", ""
	e.Encoder = newEncoder(cfg)
	return e
}

func (e *entryTimeEncoder) Clone() zapcore.Encoder {
	clone := *e
	clone.Encoder = e.Encoder.Clone()
	return &clone
}

func (e *entryTimeEncoder) EncodeEntry(ent zapcore.Entry, fields []zapcore.Field) (*buffer.Buffer, error) {
	header := e.timed
	if ent.Time.IsZero() {
		header = e.untimed
	}
	line, err := header.EncodeEntry(ent, nil)
	if err != nil {
		return nil, err
	}
	body, err := e.Encoder.EncodeEntry(ent, fields)
	if err != nil {
		line.Free()
		return nil, err
	}
	if e.console {
		// A fields object needs a separator; a bare stack already starts with a newline.
		if line.Len() != 0 && body.Len() != 0 && body.Bytes()[0] == '{' {
			line.AppendString(e.separator)
		}
		line.Write(body.Bytes())
	} else if line.Len() == 2 { // empty metadata object
		line, body = body, line
	} else if body.Len() > 2 {
		// Join the two JSON objects without decoding or reordering their fields.
		line.Bytes()[line.Len()-1] = ','
		line.Write(body.Bytes()[1:])
	}
	body.Free()
	line.AppendString(e.lineEnding)
	return line, nil
}
