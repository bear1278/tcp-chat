package main

import (
	"context"
	"github.com/bear1278/tcp-chat/internal/app"
	"github.com/bear1278/tcp-chat/internal/config"
	"github.com/bear1278/tcp-chat/internal/hub"
	"github.com/bear1278/tcp-chat/internal/server"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := config.ParseCommandLineArgs()
	config.PrintStartupBanner(cfg)
	ctx, cancel := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM,
	)
	defer cancel()
	logger := hub.SetupLogging("")
	h := hub.NewHub(logger)
	server.StartHTTPMonitoring(h, "8081")
	go h.Run(ctx)
	err := app.StartEchoServer(":"+cfg.Port, h, ctx, cfg)
	if err != nil {
		logger.Println(err)
	}
}
