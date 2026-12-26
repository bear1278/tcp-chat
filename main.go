package main

import (
	"fmt"
	"github.com/bear1278/tcp-chat/internal/history"
	"github.com/bear1278/tcp-chat/internal/hub"
	"net"
)

func main() {
	his := history.NewMessageHistory(50)
	h := hub.NewHub()
	go h.Run()
	err := StartEchoServer(":8080", h, his)
	if err != nil {
		fmt.Println(err)
	}

}

func StartEchoServer(port string, h *hub.Hub, his *history.MessageHistory) error {
	listener, err := net.Listen("tcp", port)
	if err != nil {
		return err
	}
	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		client := h.SetupClientConnection(conn, his)
		if client == nil {
			continue
		}
		go h.HandleClientMessages(client, his)
	}
}
