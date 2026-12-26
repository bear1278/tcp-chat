package main

import (
	"bufio"
	"fmt"
	"github.com/google/uuid"
	"log"
	"net"
	"strings"
	"time"
)

type ChatMessage struct {
	Timestamp   time.Time
	ClientID    string
	Content     string
	MessageType string
}

type Client struct {
	ID       string
	Conn     net.Conn
	JoinTime time.Time
}

type Hub struct {
	clients    map[string]*Client
	broadcast  chan ChatMessage
	register   chan *Client
	unregister chan *Client
	requests   chan Request
}

type Request struct {
	Response chan []string
}

type MessageHistory struct {
	History []ChatMessage
	Size    int
	Head    int
}

func NewMessageHistory(size int) *MessageHistory {
	return &MessageHistory{
		History: make([]ChatMessage, size),
		Size:    size,
		Head:    0,
	}
}

func (c *Client) sendMessage(message ChatMessage) error {
	_, err := c.Conn.Write([]byte(FormatMessage(message) + "\n"))
	return err
}

func (m *MessageHistory) Add(msg ChatMessage) {
	m.History[m.Head%m.Size] = msg
	m.Head++
}

func (m *MessageHistory) GetRecent() []ChatMessage {
	recent := make([]ChatMessage, 0)
	tempHead := m.Head
	for tempHead%m.Size != m.Head%m.Size && tempHead >= 0 {
		recent = append(recent, m.History[tempHead%m.Size])
	}
	return recent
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
	client.sendMessage(msg)
}

func NewHub() *Hub {
	return &Hub{
		broadcast:  make(chan ChatMessage),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[string]*Client),
		requests:   make(chan Request),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			log.Println("Register client")
			h.clients[client.ID] = client
		case client := <-h.unregister:
			log.Println("Unregister client")
			if _, ok := h.clients[client.ID]; ok {
				delete(h.clients, client.ID)
			}
		case message := <-h.broadcast:
			log.Println("Broadcast message")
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
		err := client.sendMessage(msg)
		if err != nil {
			log.Println("Error writing to client:", err)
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

func HandleClient(client *Client) error {
	scanner := bufio.NewScanner(client.Conn)
	for scanner.Scan() {
		text := scanner.Text()
		msg := ParseIncomingMessage(text, client.ID)
		err := client.sendMessage(msg)
		if err != nil {
			return err
		}
	}
	return nil
}

func (h *Hub) handleClient(conn net.Conn, clientID string) {
	client := &Client{
		ID:       clientID,
		Conn:     conn,
		JoinTime: time.Now(),
	}
	h.register <- client
	defer func() {
		log.Println("Closing connection")
		conn.Close()
		h.unregister <- client
	}()
	scanner := bufio.NewScanner(conn)
	log.Println(h.GetClientCount())
	for scanner.Scan() {
		text := scanner.Text()
		log.Println(text)
		msg := ParseIncomingMessage(text, clientID)
		h.broadcast <- msg
	}
}

func GenerateClientID() string {
	return uuid.NewString()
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

func main() {
	hub := NewHub()
	go hub.Run()
	err := StartEchoServer(":8080", hub)
	if err != nil {
		fmt.Println(err)
	}

}

func StartEchoServer(port string, h *Hub) error {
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
		client := h.setupClientConnection(conn)
		if client == nil {
			continue
		}
		go h.handleClientMessages(client)
		go h.handleClient(client.Conn, client.ID)
	}
}

func (h *Hub) setupClientConnection(conn net.Conn) *Client {
	client := &Client{
		ID:       GenerateClientID(),
		Conn:     conn,
		JoinTime: time.Now(),
	}
	err := conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	if err != nil {
		log.Println("Error setting read deadline:", err)
		return nil
	}
	msg := ChatMessage{
		Timestamp:   time.Now(),
		MessageType: "system",
		Content:     "Hello",
	}
	err = client.sendMessage(msg)
	if err != nil {
		log.Println("Error:", err)
		return nil
	}
	h.register <- client
	return client
}

func (h *Hub) handleClientMessages(client *Client) {
	defer func() {
		h.cleanupClient(client)
	}()
	scanner := bufio.NewScanner(client.Conn)
	log.Println(h.GetClientCount())
	for scanner.Scan() {
		text := scanner.Text()
		log.Println(text)
		h.HandleCommand(client, text)
		client.Conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	}
}

func (h *Hub) cleanupClient(client *Client) {
	log.Println("Closing connection")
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
		h.cleanupClient(client)
		return
	case "/users":
		h.SendUserList(client)
		return
	case "/time":
		output = fmt.Sprintf("%d", time.Now().Format("15:04:05"))
	default:
		msg := ParseIncomingMessage(output, client.ID)
		h.broadcast <- msg
	}
	msg := ParseIncomingMessage(output, client.ID)
	msg.MessageType = "system"
	client.sendMessage(msg)
}
