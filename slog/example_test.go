//go:build go1.21

package slog_test

import (
	"context"
	"log/slog"

	"github.com/ace-zhaoy/glog"
	glogslog "github.com/ace-zhaoy/glog/slog"
)

func ExampleHandler() {
	cfg := glog.NewDefaultConfig()
	cfg.Core.OutputPaths = []string{"stdout"}
	cfg.Core.EncoderConfig.TimeKey = ""
	cfg.AddCaller = false
	logger, err := cfg.Build(
		glog.WithContextHandlers(
			glog.BuildContextHandler("req-id", "req_id"),
			glog.BuildContextHandler("user-id", "user_id"),
		),
	)
	if err != nil {
		panic(err)
	}
	log := slog.New(glogslog.NewHandler(logger))

	ctx := context.WithValue(context.Background(), "req-id", "123")
	ctx = context.WithValue(ctx, "user-id", "456")

	log.InfoContext(ctx, "request started")
	log.WithGroup("request").InfoContext(ctx, "request finished", "status", 200)

	// Output:
	// {"level":"info","msg":"request started","req_id":"123","user_id":"456"}
	// {"level":"info","msg":"request finished","request":{"req_id":"123","user_id":"456","status":200}}
}
