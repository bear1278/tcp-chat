package history

import (
	"github.com/bear1278/tcp-chat/internal/domain"
	"strings"
	"sync"
)

type MessageHistory struct {
	History []domain.ChatMessage
	Size    int
	Head    int
	mu      sync.Mutex
}

func NewMessageHistory(size int) *MessageHistory {
	return &MessageHistory{
		History: make([]domain.ChatMessage, size),
		Size:    size,
		Head:    0,
	}
}

func (m *MessageHistory) Add(msg domain.ChatMessage) {
	m.mu.Lock()
	m.History[m.Head%m.Size] = msg
	m.Head++
	m.mu.Unlock()
}

func (m *MessageHistory) GetRecent() []domain.ChatMessage {
	m.mu.Lock()
	recent := make([]domain.ChatMessage, 0)
	tempHead := m.Head
	if m.Head <= m.Size-1 {
		tempHead = 0
	}
	first := true
	for (tempHead%m.Size != m.Head%m.Size || first) && m.History[tempHead%m.Size] != (domain.ChatMessage{}) {
		recent = append(recent, m.History[tempHead%m.Size])
		first = false
		tempHead++
	}
	m.mu.Unlock()
	return recent
}

func FormatHistory(history []domain.ChatMessage) string {
	sb := strings.Builder{}
	sb.WriteString("History: \n")
	for _, msg := range history {
		sb.WriteString(domain.FormatMessage(msg))
	}
	return sb.String()
}
