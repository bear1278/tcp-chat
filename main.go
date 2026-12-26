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
}

func NewHub() *Hub {
	return &Hub{
		broadcast:  make(chan ChatMessage),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[string]*Client),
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
		}
	}
}
func (h *Hub) BroadcastMessage(msg ChatMessage) {
	for id, client := range h.clients {
		if id == msg.ClientID {
			continue
		}
		formatted := FormatMessage(msg)
		_, err := client.Conn.Write([]byte(formatted + "\n"))
		if err != nil {
			log.Println("Error writing to client:", err)
		}
	}
}

func HandleClient(client *Client) error {
	scanner := bufio.NewScanner(client.Conn)
	for scanner.Scan() {
		text := scanner.Text()
		msg := ParseIncomingMessage(text, client.ID)
		formatted := FormatMessage(msg)
		_, err := client.Conn.Write([]byte(formatted + "\n"))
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
		client := &Client{
			ID:       GenerateClientID(),
			Conn:     conn,
			JoinTime: time.Now(),
		}
		go h.handleClient(client.Conn, client.ID)
	}
}
