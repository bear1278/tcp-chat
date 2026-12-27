package domain

import (
	"fmt"
	"github.com/google/uuid"
	"net"
	"strings"
	"time"
)

type HealthStatus struct {
	Status            string `json:"status"`
	ActiveConnections int    `json:"active_connections"`
	UptimeSeconds     int64  `json:"uptime_seconds"`
}

type ServerStats struct {
	ActiveConnections      int   `json:"active_connections"`
	TotalMessagesProcessed int64 `json:"total_messages_processed"`
	UptimeSeconds          int64 `json:"uptime_seconds"`
	ErrorCount             int   `json:"error_count"`
}

type Client struct {
	ID       string
	Conn     net.Conn
	JoinTime time.Time
}

type ChatMessage struct {
	Timestamp   time.Time
	ClientID    string
	Content     string
	MessageType string
}

func (c *Client) SendMessage(message ChatMessage) error {
	_, err := c.Conn.Write([]byte(FormatMessage(message) + "\n"))
	return err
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
