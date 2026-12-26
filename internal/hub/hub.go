package hub

import (
	"bufio"
	"fmt"
	"github.com/bear1278/tcp-chat/internal/chatMessage"
	"github.com/bear1278/tcp-chat/internal/client"
	"github.com/bear1278/tcp-chat/internal/history"
	"log"
	"net"
	"strings"
	"time"
)

type Request struct {
	Response chan []string
}

type Hub struct {
	clients        map[string]*client.Client
	broadcast      chan chatMessage.ChatMessage
	register       chan *client.Client
	unregister     chan *client.Client
	requests       chan Request
	messageHistory *history.MessageHistory
}

func NewHub(his *history.MessageHistory) *Hub {
	return &Hub{
		broadcast:      make(chan chatMessage.ChatMessage),
		register:       make(chan *client.Client),
		unregister:     make(chan *client.Client),
		clients:        make(map[string]*client.Client),
		requests:       make(chan Request),
		messageHistory: his,
	}
}

func (h *Hub) SendUserList(client *client.Client) {
	clients := h.GetActiveClients()
	sb := strings.Builder{}
	sb.WriteString("List of clients:\n")
	for _, c := range clients {
		sb.WriteString(fmt.Sprintf(c))
	}
	msg := chatMessage.ParseIncomingMessage(sb.String(), client.ID)
	msg.MessageType = "system"
	client.SendMessage(msg)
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
func (h *Hub) BroadcastMessage(msg chatMessage.ChatMessage) {
	for id, client := range h.clients {
		if id == msg.ClientID {
			continue
		}
		err := client.SendMessage(msg)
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

func (h *Hub) SetupClientConnection(conn net.Conn) *client.Client {
	client := &client.Client{
		ID:       client.GenerateClientID(),
		Conn:     conn,
		JoinTime: time.Now(),
	}
	err := conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	if err != nil {
		log.Println("Error setting read deadline:", err)
		return nil
	}
	msg := chatMessage.ChatMessage{
		Timestamp:   time.Now(),
		MessageType: "system",
		Content:     "Hello",
	}
	err = client.SendMessage(msg)
	if err != nil {
		log.Println("Error:", err)
		return nil
	}
	msg = chatMessage.ChatMessage{
		Timestamp:   time.Now(),
		MessageType: "system",
		Content:     history.FormatHistory(h.messageHistory.GetRecent()),
	}
	err = client.SendMessage(msg)
	if err != nil {
		log.Println("Error:", err)
		return nil
	}
	h.register <- client
	return client
}

func (h *Hub) HandleClientMessages(client *client.Client) {
	defer func() {
		h.CleanupClient(client)
	}()
	scanner := bufio.NewScanner(client.Conn)
	log.Println(h.GetClientCount())
	for scanner.Scan() {
		text := scanner.Text()
		log.Println(text)
		h.HandleCommand(client, text)
	}
}

func (h *Hub) CleanupClient(client *client.Client) {
	log.Println("Closing connection")
	client.Conn.Close()
	h.unregister <- client
	h.broadcast <- chatMessage.ChatMessage{
		Timestamp:   time.Now(),
		MessageType: "system",
		Content:     fmt.Sprintf("User %s has been disconnected", client.ID),
	}
}

func (h *Hub) HandleCommand(client *client.Client, command string) {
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
		output = fmt.Sprintf("%d", time.Now().Format("15:04:05"))
	default:
		msg := chatMessage.ParseIncomingMessage(command, client.ID)
		h.messageHistory.Add(msg)
		h.broadcast <- msg
		return
	}
	msg := chatMessage.ParseIncomingMessage(output, client.ID)
	msg.MessageType = "system"
	client.SendMessage(msg)
}
