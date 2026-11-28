package glog

import (
	"errors"
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Core = zapcore.Core

type EncoderConfig = zapcore.EncoderConfig

type CoreConfig struct {
	Encoding      string        `json:"encoding" yaml:"encoding"`
	EncoderConfig EncoderConfig `json:"encoderConfig" yaml:"encoderConfig"`
	OutputPaths   []string      `json:"outputPaths" yaml:"outputPaths"`
}

func (c *CoreConfig) buildEncoder() (zapcore.Encoder, error) {
	var newEncoder func(EncoderConfig) zapcore.Encoder
	switch c.Encoding {
	case "json":
		newEncoder = zapcore.NewJSONEncoder
	case "console":
		newEncoder = zapcore.NewConsoleEncoder
	default:
		return nil, fmt.Errorf("unsupported encoding: %s", c.Encoding)
	}
	cfg := c.EncoderConfig
	if cfg.TimeKey == "" || (c.Encoding == "console" && cfg.EncodeTime == nil) {
		return newEncoder(cfg), nil
	}
	return newEntryTimeEncoder(newEncoder, cfg, c.Encoding == "console"), nil
}

func (c *CoreConfig) openSinks() (zapcore.WriteSyncer, error) {
	sink, _, err := zap.Open(c.OutputPaths...)
	return sink, err
}

func (c *CoreConfig) Build(lvl LevelEnabler) (core Core, err error) {
	if lvl == nil {
		return nil, errors.New("missing level enabler")
	}
	enc, err := c.buildEncoder()
	if err != nil {
		return
	}
	sink, err := c.openSinks()
	if err != nil {
		return
	}
	core = zapcore.NewCore(enc, sink, lvl)
	return
}
