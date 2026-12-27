package hub

import (
	"bufio"
	"context"
	"fmt"
	"github.com/bear1278/tcp-chat/internal/domain"
	"github.com/bear1278/tcp-chat/internal/history"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

type Request struct {
	Response chan []string
}

type Hub struct {
	clients     map[string]*domain.Client
	broadcast   chan domain.ChatMessage
	register    chan *domain.Client
	unregister  chan *domain.Client
	requests    chan Request
	history     *history.MessageHistory
	Logger      *log.Logger
	ServerStats domain.ServerStats
}

func NewHub(logger *log.Logger) *Hub {
	his := history.NewMessageHistory(50)
	return &Hub{
		broadcast:   make(chan domain.ChatMessage),
		register:    make(chan *domain.Client),
		unregister:  make(chan *domain.Client),
		clients:     make(map[string]*domain.Client),
		requests:    make(chan Request),
		history:     his,
		Logger:      logger,
		ServerStats: domain.ServerStats{},
	}
}

func (h *Hub) SendUserList(client *domain.Client) {
	clients := h.GetActiveClients()
	sb := strings.Builder{}
	sb.WriteString("List of clients:\n")
	for _, c := range clients {
		sb.WriteString(fmt.Sprintf(c))
	}
	msg := domain.ParseIncomingMessage(sb.String(), client.ID)
	msg.MessageType = "system"
	err := client.SendMessage(msg)
	if err != nil {
		h.ServerStats.ErrorCount++
		h.Logger.Println(err)
	}
}

func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			err := h.Shutdown(ctx)
			if err != nil {
				h.ServerStats.ErrorCount++
				h.Logger.Println(err)
			}
			return
		case client := <-h.register:
			h.Logger.Println("Register client")
			h.clients[client.ID] = client
		case client := <-h.unregister:
			h.Logger.Println("Unregister client")
			if _, ok := h.clients[client.ID]; ok {
				delete(h.clients, client.ID)
			}
		case message := <-h.broadcast:
			h.Logger.Println("Broadcast message")
			h.ServerStats.TotalMessagesProcessed++
			h.BroadcastMessage(message)
		case request := <-h.requests:
			response := make([]string, 0)
			for id, _ := range h.clients {
				response = append(response, id)
			}
			request.Response <- response
		}
	}
}
func (h *Hub) BroadcastMessage(msg domain.ChatMessage) {
	for id, client := range h.clients {
		if id == msg.ClientID {
			continue
		}
		err := client.SendMessage(msg)
		if err != nil {
			h.ServerStats.ErrorCount++
			h.Logger.Println("Error writing to client:", err)
		}
	}
}

func (h *Hub) GetActiveClients() []string {
	req := Request{Response: make(chan []string)}
	h.requests <- req
	return <-req.Response
}

func (h *Hub) GetClientCount() int {
	return len(h.GetActiveClients())
}

func (h *Hub) SetupClientConnection(conn net.Conn) *domain.Client {
	client := &domain.Client{
		ID:       domain.GenerateClientID(),
		Conn:     conn,
		JoinTime: time.Now(),
	}
	err := conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	if err != nil {
		h.ServerStats.ErrorCount++
		h.Logger.Println("Error setting read deadline:", err)
		return nil
	}
	msg := domain.ChatMessage{
		Timestamp:   time.Now(),
		MessageType: "system",
		Content:     "Hello",
	}
	err = client.SendMessage(msg)
	if err != nil {
		h.ServerStats.ErrorCount++
		h.Logger.Println("Error:", err)
		return nil
	}
	msg = domain.ChatMessage{
		Timestamp:   time.Now(),
		MessageType: "system",
		Content:     history.FormatHistory(h.history.GetRecent()),
	}
	err = client.SendMessage(msg)
	if err != nil {
		h.ServerStats.ErrorCount++
		h.Logger.Println("Error:", err)
		return nil
	}
	h.register <- client
	return client
}

func (h *Hub) HandleClientMessages(client *domain.Client) {
	defer func() {
		if r := recover(); r != nil {
			h.Logger.Printf("recovered: %v", r)
		}
	}()
	defer func() {
		h.CleanupClient(client)
	}()

	scanner := bufio.NewScanner(client.Conn)
	h.Logger.Println(h.GetClientCount())
	for scanner.Scan() {
		text := scanner.Text()
		h.Logger.Println(text)
		h.HandleCommand(client, text)
	}
	if err := scanner.Err(); err != nil {
		h.ServerStats.ErrorCount++
		h.Logger.Printf("connection %s fall: %v", client.ID, err)
	} else {
		h.ServerStats.ErrorCount++
		h.Logger.Printf("Client %s has been disconnected (EOF)", client.ID)
	}
}

func (h *Hub) CleanupClient(client *domain.Client) {
	h.Logger.Println("Closing connection")
	client.Conn.Close()
	h.unregister <- client
	h.broadcast <- domain.ChatMessage{
		Timestamp:   time.Now(),
		MessageType: "system",
		Content:     fmt.Sprintf("User %s has been disconnected", client.ID),
	}
}

func (h *Hub) HandleCommand(client *domain.Client, command string) {
	output := "Invalid command"
	switch command {
	case "/help":
		output = "/users: list of users\n/quit: disconnect\n/help: display this help\n/time: current time"
	case "/quit":
		h.CleanupClient(client)
		return
	case "/users":
		h.SendUserList(client)
		return
	case "/time":
		output = fmt.Sprintf("%s", time.Now().Format("15:04:05"))
	default:
		msg := domain.ParseIncomingMessage(command, client.ID)
		h.history.Add(msg)
		h.broadcast <- msg
		return
	}
	msg := domain.ParseIncomingMessage(output, client.ID)
	msg.MessageType = "system"
	err := client.SendMessage(msg)
	if err != nil {
		h.ServerStats.ErrorCount++
		h.Logger.Println("Error writing to client:", err)
	}
}

func SetupLogging(level string) *log.Logger {
	return log.New(os.Stdout, "[TCP-CHAT] "+level, log.LstdFlags)
}

func (h *Hub) Shutdown(ctx context.Context) error {
	h.BroadcastMessage(domain.ChatMessage{
		Timestamp:   time.Now(),
		MessageType: "system",
		Content:     "Server shutting down!",
	})
	close(h.broadcast)
	for _, client := range h.clients {
		if err := client.Conn.Close(); err != nil {
			h.ServerStats.ErrorCount++
			h.Logger.Println("Error closing client connection:", err)
		}
	}
	h.clients = make(map[string]*domain.Client)
	return nil
}

func setupSignalHandling() chan os.Signal {
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt)
	signal.Notify(signalChan, syscall.SIGTERM)
	return signalChan
}
