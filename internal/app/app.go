package app

import (
	"context"
	"github.com/bear1278/tcp-chat/internal/config"
	"github.com/bear1278/tcp-chat/internal/hub"
	"github.com/bear1278/tcp-chat/internal/server"
	"os"
	"os/signal"
	"syscall"
)

func Run() {
	cfg := config.ParseCommandLineArgs()
	config.PrintStartupBanner(cfg)
	ctx, cancel := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM,
	)
	defer cancel()
	logger := hub.SetupLogging()
	h := hub.NewHub(logger, cfg.MessageHistorySize)
	server.StartHTTPMonitoring(h, "8081")
	go h.Run(ctx)
	err := server.StartEchoServer(":"+cfg.Port, h, ctx, cfg)
	if err != nil {
		logger.Println(err)
	}
}
