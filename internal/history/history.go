package history

import (
	"github.com/bear1278/tcp-chat/internal/chatMessage"
	"strings"
	"sync"
)

type MessageHistory struct {
	History []chatMessage.ChatMessage
	Size    int
	Head    int
	mu      sync.Mutex
}

func NewMessageHistory(size int) *MessageHistory {
	return &MessageHistory{
		History: make([]chatMessage.ChatMessage, size),
		Size:    size,
		Head:    0,
	}
}

func (m *MessageHistory) Add(msg chatMessage.ChatMessage) {
	m.mu.Lock()
	m.History[m.Head%m.Size] = msg
	m.Head++
	m.mu.Unlock()
}

func (m *MessageHistory) GetRecent() []chatMessage.ChatMessage {
	m.mu.Lock()
	recent := make([]chatMessage.ChatMessage, 0)
	tempHead := m.Head
	for tempHead%m.Size != m.Head%m.Size && tempHead >= 0 {
		recent = append(recent, m.History[tempHead%m.Size])
		tempHead++
	}
	m.mu.Unlock()
	return recent
}

func FormatHistory(history []chatMessage.ChatMessage) string {
	sb := strings.Builder{}
	sb.WriteString("History: \n")
	for _, msg := range history {
		sb.WriteString(chatMessage.FormatMessage(msg))
	}
	return sb.String()
}
