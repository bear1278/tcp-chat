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

func handleClient(conn net.Conn, clientID string) {
	defer func() {
		log.Println("Closing connection")
		conn.Close()
	}()
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		text := scanner.Text()
		log.Println(text)
		msg := ParseIncomingMessage(text, clientID)
		formatted := FormatMessage(msg)
		_, err := conn.Write([]byte(formatted + "\n"))
		if err != nil {
			return
		}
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
	err := StartEchoServer(":8080")
	if err != nil {
		fmt.Println(err)
	}
}

func StartEchoServer(port string) error {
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
		go handleClient(client.Conn, client.ID)
	}
}
