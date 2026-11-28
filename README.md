# glog

A user-friendly logging library based on `zapcore.Core` that automatically loads values from `context.Context`.

## Features

- Supports extracting field values from `context.Context` and recording them in logs
- User-friendly API
- Supports printf-style formatting
- Based on `zapcore.Core`

## Installation

To install the package, use the following command:

```sh
go get github.com/ace-zhaoy/glog
```

## Usage

### Quick Usage
#### Default Logger
```go
package main

import (
	"github.com/ace-zhaoy/glog/log"
)

func main() {
	log.Info("This is an info message with context")
}

// Output:
// {"level":"info","ts":"2024-10-01T21:44:08.2737888+08:00","caller":"glog/main.go:9","msg":"This is an info message with context"}
```

```go
package main

import (
	"github.com/ace-zhaoy/glog/log"
	"github.com/ace-zhaoy/glog"
)

func main() {
	log.Info("This is an info message")
	// msg: "This is an info message"
	
	log.Info("This is an info message. params: %d %s", 123, "value2")
	// msg: "This is an info message. params: 123 value2"
	
	log.Info("This is an info message", "key1", "value1", "key2", "value2")
	// msg: "This is an info message", key1: "value1", key2: "value2"
	
	log.Info("This is an info message.", glog.String("key1", "value1"))
	// msg: "This is an info message.", key1: "value1"
}

```

#### Set Default Logger
```go
package main

import (
	"context"
	"github.com/ace-zhaoy/glog"
	"github.com/ace-zhaoy/glog/log"
)

func main() {
	logger := log.Logger()
	logger = logger.WithOptions(
		glog.WithContextHandlers(
			glog.BuildContextHandler("request-id", "req_id"),
		),
	)
	log.SetLogger(logger)

	ctx := context.WithValue(context.Background(), "request-id", "123456")
	log.InfoContext(ctx, "This is an info message with context")
}

// Output:
// {"level":"info","ts":"2024-10-01T21:41:36.825259+08:00","caller":"glog/main.go:19","msg":"This is an info message with context","req_id":"123456"}
```
  

### Basic Usage

```go
package main

import (
	"github.com/ace-zhaoy/glog"
	"go.uber.org/zap/zapcore"
)

func main() {
	logger, err := glog.NewDefault()
	if err != nil {
		panic(err)
	}

	logger.Info("This is an info message")
	logger.Warn("This is a warning message")
	logger.Error("This is an error message")
}
```

### Contextual Logging

```go
package main

import (
	"context"
	"github.com/ace-zhaoy/glog"
)

func main() {
	logger, err := glog.NewDefault(
		glog.WithContextHandlers(
			glog.BuildContextHandler("request_id"),
		),
	)
	if err != nil {
		panic(err)
	}

	ctx := context.WithValue(context.Background(), "request_id", "12345")
	logger.WithContext(ctx).Info("This is an info message with context")
	logger.InfoContext(ctx, "This is an info message")
}
```

### Field binding

Loggers built with `Config.Build` (including `NewDefault`) bind `InitialFields` and
`Logger.With` fields lazily. For example, a `glog.Stringer` field is evaluated for
each entry that passes the configured level and sampler. Set `LazyDisabled: true`
to capture its value at binding time instead. `NewLogger` uses the binding
behavior of the core you supply.

When `Config.Level` is omitted, the minimum level is Info. `NewDefaultConfig`
explicitly sets it to Debug.

### Using `log/slog` (Go 1.21+)

```go
import (
	"log/slog"

	"github.com/ace-zhaoy/glog"
	glogslog "github.com/ace-zhaoy/glog/slog"
)

// Given a *glog.Logger:
func logRequest(logger *glog.Logger) {
	slog.New(glogslog.NewHandler(logger)).Info("request finished", "status", 200)
}
```

The adapter uses the timestamp and source PC from the `slog.Record`, so no
`AddCallerSkip` adjustment is needed. An absent PC produces no caller or stack;
when stack logging is enabled, a record can supply only its original call-site
frame. The configured JSON and console encoders omit a zero record timestamp.

### Customizing Logger

```go
package main

import (
	"github.com/ace-zhaoy/glog"
	"go.uber.org/zap/zapcore"
	"os"
)

func main() {
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(zapcore.EncoderConfig{}),
		zapcore.AddSync(os.Stdout),
		zapcore.DebugLevel,
	)

	logger := glog.NewLogger(core)
	logger.Info("This is a custom logger message")
}
```

## Testing

To run the tests, use the following command:

```sh
go test ./...
```

## License

This project is licensed under the MIT License.