package chatMessage

import (
	"fmt"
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
