package client

import (
	"github.com/bear1278/tcp-chat/internal/chatMessage"
	"github.com/google/uuid"
	"net"
	"time"
)

type Client struct {
	ID       string
	Conn     net.Conn
	JoinTime time.Time
}

func (c *Client) SendMessage(message chatMessage.ChatMessage) error {
	_, err := c.Conn.Write([]byte(chatMessage.FormatMessage(message) + "\n"))
	return err
}

func GenerateClientID() string {
	return uuid.NewString()
}
