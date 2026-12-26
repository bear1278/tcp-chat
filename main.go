package main

import (
	"bufio"
	"fmt"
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
	conn, err := listener.Accept()
	if err != nil {
		return err
	}
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		text := scanner.Text()
		msg := ParseIncomingMessage(text, "1")
		formatted := FormatMessage(msg)
		_, err = conn.Write([]byte(formatted + "\n"))
		if err != nil {
			return err
		}
	}
	return nil
}
