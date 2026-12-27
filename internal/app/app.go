package app

import (
	"context"
	"github.com/bear1278/tcp-chat/internal/config"
	"github.com/bear1278/tcp-chat/internal/hub"
	"github.com/bear1278/tcp-chat/internal/server"
	"net"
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
	logger := hub.SetupLogging("")
	h := hub.NewHub(logger)
	server.StartHTTPMonitoring(h, "8081")
	go h.Run(ctx)
	err := startEchoServer(":"+cfg.Port, h, ctx, cfg)
	if err != nil {
		logger.Println(err)
	}
}

func startEchoServer(port string, h *hub.Hub, ctx context.Context, cfg config.ServerConfig) error {
	listener, err := net.Listen("tcp", port)
	if err != nil {
		return err
	}
	defer listener.Close()
	go func() { <-ctx.Done(); listener.Close() }()
	var sem chan struct{}
	if cfg.MaxConnections > 0 {
		sem = make(chan struct{}, cfg.MaxConnections)
	}
	for {
		if sem != nil {
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return nil
			}
		}
		h.Logger.Println(h.GetClientCount())
		conn, err := listener.Accept()
		if err != nil {
			if sem != nil {
				<-sem
			}
			if ctx.Err() != nil {
				return nil // listener закрыт при shutdown — это не ошибка
			}
			return err
		}
		client := h.SetupClientConnection(conn)
		if client == nil {
			conn.Close()
			if sem != nil {
				<-sem
			}
			continue
		}
		go func() {
			h.HandleClientMessages(client)
			if sem != nil {
				<-sem
			}
		}()
	}
}
