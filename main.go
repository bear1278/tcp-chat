package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/google/uuid"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

var startTime = time.Now()

func startHTTPMonitoring(hub *Hub, port string) {
	http.HandleFunc("/stats", handleStatsEndpoint(hub))
	http.HandleFunc("/health", handleHealthEndpoint(hub))
	go http.ListenAndServe(":"+port, nil)
}

type HealthStatus struct {
	Status            string `json:"status"`
	ActiveConnections int    `json:"active_connections"`
	UptimeSeconds     int64  `json:"uptime_seconds"`
}

func handleHealthEndpoint(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		health := HealthStatus{
			Status:            "healthy",
			ActiveConnections: hub.GetClientCount(),
			UptimeSeconds:     int64(time.Since(startTime).Seconds()),
		}
		resp, err := json.Marshal(health)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		fmt.Fprint(w, string(resp))
	}
}

type ServerConfig struct {
	Port               string
	MaxConnections     int
	LogLevel           string
	MessageHistorySize int
}

func parseCommandLineArgs() ServerConfig {
	port := flag.String("port", "8080", "server port")
	maxConnections := flag.Int("max-connections", 0, "maximum number of concurrent connections")
	LogLevel := flag.String("log-level", "info", "log level")
	MessageHistorySize := flag.Int("message-history-size", 50, "message history size")
	flag.Parse()
	return ServerConfig{
		Port:               *port,
		MaxConnections:     *maxConnections,
		LogLevel:           *LogLevel,
		MessageHistorySize: *MessageHistorySize,
	}
}

func handleStatsEndpoint(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hub.serverStats.ActiveConnections = hub.GetClientCount()
		hub.serverStats.UptimeSeconds = int64(time.Since(startTime).Seconds())
		resp, err := json.Marshal(hub.serverStats)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
		}
		fmt.Fprint(w, string(resp))
	}
}

func printStartupBanner(config ServerConfig) {
	fmt.Println("╔══════════════════════════════════════╗\n║         TCP Chat Server              ║\n╚══════════════════════════════════════╝")
	fmt.Println(fmt.Sprintf("Port:\t%s", config.Port))
	fmt.Println(fmt.Sprintf("Max Connections:\t%d", config.MaxConnections))
	fmt.Println(fmt.Sprintf("Log Level:\t%s", config.LogLevel))
	fmt.Println("Connect using: telnet localhost 9090")
}

type ServerStats struct {
	ActiveConnections      int   `json:"active_connections"`
	TotalMessagesProcessed int64 `json:"total_messages_processed"`
	UptimeSeconds          int64 `json:"uptime_seconds"`
	ErrorCount             int   `json:"error_count"`
}

func main() {
	cfg := parseCommandLineArgs()
	printStartupBanner(cfg)
	ctx, cancel := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM,
	)
	defer cancel()
	logger := setupLogging("")
	h := NewHub(logger)
	startHTTPMonitoring(h, "8081")
	go h.Run(ctx)
	err := StartEchoServer(":"+cfg.Port, h, ctx, cfg)
	if err != nil {
		fmt.Println(err)
	}

}

func StartEchoServer(port string, h *Hub, ctx context.Context, cfg ServerConfig) error {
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
		h.logger.Println(h.GetClientCount())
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
		client := h.setupClientConnection(conn)
		if client == nil {
			conn.Close()
			if sem != nil {
				<-sem
			}
			continue
		}
		go func() {
			h.handleClientMessages(client)
			if sem != nil {
				<-sem
			}
		}()
	}
}

type Request struct {
	Response chan []string
}

type Hub struct {
	clients     map[string]*Client
	broadcast   chan ChatMessage
	register    chan *Client
	unregister  chan *Client
	requests    chan Request
	history     *MessageHistory
	logger      *log.Logger
	serverStats ServerStats
}

func NewHub(logger *log.Logger) *Hub {
	his := NewMessageHistory(50)
	return &Hub{
		broadcast:   make(chan ChatMessage),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		clients:     make(map[string]*Client),
		requests:    make(chan Request),
		history:     his,
		logger:      logger,
		serverStats: ServerStats{},
	}
}

func (h *Hub) SendUserList(client *Client) {
	clients := h.GetActiveClients()
	sb := strings.Builder{}
	sb.WriteString("List of clients:\n")
	for _, c := range clients {
		sb.WriteString(fmt.Sprintf(c))
	}
	msg := ParseIncomingMessage(sb.String(), client.ID)
	msg.MessageType = "system"
	err := client.SendMessage(msg)
	if err != nil {
		h.serverStats.ErrorCount++
		h.logger.Println(err)
	}
}

func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			err := h.Shutdown(ctx)
			if err != nil {
				h.serverStats.ErrorCount++
				h.logger.Println(err)
			}
			return
		case client := <-h.register:
			h.logger.Println("Register client")
			h.clients[client.ID] = client
		case client := <-h.unregister:
			h.logger.Println("Unregister client")
			if _, ok := h.clients[client.ID]; ok {
				delete(h.clients, client.ID)
			}
		case message := <-h.broadcast:
			h.logger.Println("Broadcast message")
			h.serverStats.TotalMessagesProcessed++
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
func (h *Hub) BroadcastMessage(msg ChatMessage) {
	for id, client := range h.clients {
		if id == msg.ClientID {
			continue
		}
		err := client.SendMessage(msg)
		if err != nil {
			h.serverStats.ErrorCount++
			h.logger.Println("Error writing to client:", err)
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

func (h *Hub) setupClientConnection(conn net.Conn) *Client {
	client := &Client{
		ID:       GenerateClientID(),
		Conn:     conn,
		JoinTime: time.Now(),
	}
	err := conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	if err != nil {
		h.serverStats.ErrorCount++
		h.logger.Println("Error setting read deadline:", err)
		return nil
	}
	msg := ChatMessage{
		Timestamp:   time.Now(),
		MessageType: "system",
		Content:     "Hello",
	}
	err = client.SendMessage(msg)
	if err != nil {
		h.serverStats.ErrorCount++
		h.logger.Println("Error:", err)
		return nil
	}
	msg = ChatMessage{
		Timestamp:   time.Now(),
		MessageType: "system",
		Content:     FormatHistory(h.history.GetRecent()),
	}
	err = client.SendMessage(msg)
	if err != nil {
		h.serverStats.ErrorCount++
		h.logger.Println("Error:", err)
		return nil
	}
	h.register <- client
	return client
}

func (h *Hub) handleClientMessages(client *Client) {
	defer func() {
		if r := recover(); r != nil {
			h.logger.Printf("recovered: %v", r)
		}
	}()
	defer func() {
		h.CleanupClient(client)
	}()

	scanner := bufio.NewScanner(client.Conn)
	h.logger.Println(h.GetClientCount())
	for scanner.Scan() {
		text := scanner.Text()
		h.logger.Println(text)
		h.HandleCommand(client, text)
	}
	if err := scanner.Err(); err != nil {
		h.serverStats.ErrorCount++
		h.logger.Printf("connection %s fall: %v", client.ID, err)
	} else {
		h.serverStats.ErrorCount++
		h.logger.Printf("Client %s has been disconnected (EOF)", client.ID)
	}
}

func (h *Hub) CleanupClient(client *Client) {
	h.logger.Println("Closing connection")
	client.Conn.Close()
	h.unregister <- client
	h.broadcast <- ChatMessage{
		Timestamp:   time.Now(),
		MessageType: "system",
		Content:     fmt.Sprintf("User %s has been disconnected", client.ID),
	}
}

func (h *Hub) HandleCommand(client *Client, command string) {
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
		msg := ParseIncomingMessage(command, client.ID)
		h.history.Add(msg)
		h.broadcast <- msg
		return
	}
	msg := ParseIncomingMessage(output, client.ID)
	msg.MessageType = "system"
	err := client.SendMessage(msg)
	if err != nil {
		h.serverStats.ErrorCount++
		h.logger.Println("Error writing to client:", err)
	}
}

type MessageHistory struct {
	History []ChatMessage
	Size    int
	Head    int
	mu      sync.Mutex
}

func NewMessageHistory(size int) *MessageHistory {
	return &MessageHistory{
		History: make([]ChatMessage, size),
		Size:    size,
		Head:    0,
	}
}

func (m *MessageHistory) Add(msg ChatMessage) {
	m.mu.Lock()
	m.History[m.Head%m.Size] = msg
	m.Head++
	m.mu.Unlock()
}

func (m *MessageHistory) GetRecent() []ChatMessage {
	m.mu.Lock()
	recent := make([]ChatMessage, 0)
	tempHead := m.Head
	if m.Head <= m.Size-1 {
		tempHead = 0
	}
	first := true
	for (tempHead%m.Size != m.Head%m.Size || first) && m.History[tempHead%m.Size] != (ChatMessage{}) {
		recent = append(recent, m.History[tempHead%m.Size])
		first = false
		tempHead++
	}
	m.mu.Unlock()
	return recent
}

func FormatHistory(history []ChatMessage) string {
	sb := strings.Builder{}
	sb.WriteString("History: \n")
	for _, msg := range history {
		sb.WriteString(FormatMessage(msg))
	}
	return sb.String()
}

type Client struct {
	ID       string
	Conn     net.Conn
	JoinTime time.Time
}

func (c *Client) SendMessage(message ChatMessage) error {
	_, err := c.Conn.Write([]byte(FormatMessage(message) + "\n"))
	return err
}

func GenerateClientID() string {
	return uuid.NewString()
}

type ChatMessage struct {
	Timestamp   time.Time
	ClientID    string
	Content     string
	MessageType string
}

func FormatMessage(msg ChatMessage) string {
	builder := strings.Builder{}
	builder.WriteString(fmt.Sprintf("[%s] ", msg.Timestamp.Format("15:04:05")))
	if msg.MessageType == "system" {
		builder.WriteString("*** ")
	} else {
		builder.WriteString(fmt.Sprintf("<%s>: ", msg.ClientID))
	}
	builder.WriteString(msg.Content)
	return builder.String()
}

func ParseIncomingMessage(raw string, senderID string) ChatMessage {
	return ChatMessage{
		Timestamp:   time.Now(),
		ClientID:    senderID,
		Content:     raw,
		MessageType: "user",
	}
}

func setupLogging(level string) *log.Logger {
	return log.New(os.Stdout, "[TCP-CHAT] "+level, log.LstdFlags)
}

func setupSignalHandling() chan os.Signal {
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt)
	signal.Notify(signalChan, syscall.SIGTERM)
	return signalChan
}

func (h *Hub) Shutdown(ctx context.Context) error {
	h.BroadcastMessage(ChatMessage{
		Timestamp:   time.Now(),
		MessageType: "system",
		Content:     "Server shutting down!",
	})
	close(h.broadcast)
	for _, client := range h.clients {
		if err := client.Conn.Close(); err != nil {
			h.serverStats.ErrorCount++
			h.logger.Println("Error closing client connection:", err)
		}
	}
	h.clients = make(map[string]*Client)
	return nil
}
