package services

import (
	"encoding/json"
	"os"
	"sync"
	"time"

	"rag-server/models"

	"github.com/google/uuid"
)

// ConversationService manages chat conversations with file persistence
type ConversationService struct {
	mu            sync.RWMutex
	conversations map[string]*models.Conversation
	filePath      string
}

func NewConversationService(filePath string) (*ConversationService, error) {
	cs := &ConversationService{
		conversations: make(map[string]*models.Conversation),
		filePath:      filePath,
	}
	if err := cs.load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return cs, nil
}

// Create starts a new conversation
func (cs *ConversationService) Create(title string) *models.Conversation {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	now := time.Now()
	conv := &models.Conversation{
		ID:        uuid.New().String(),
		Title:     title,
		Messages:  make([]models.ChatMessage, 0),
		CreatedAt: now,
		UpdatedAt: now,
	}
	cs.conversations[conv.ID] = conv
	cs.saveUnsafe()
	return conv
}

// Get retrieves a conversation by ID
func (cs *ConversationService) Get(id string) (*models.Conversation, bool) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	conv, ok := cs.conversations[id]
	return conv, ok
}

// AddMessage appends a message to a conversation
func (cs *ConversationService) AddMessage(convID, role, content string) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	conv, ok := cs.conversations[convID]
	if !ok {
		conv = &models.Conversation{
			ID:        convID,
			Title:     truncateForTitle(content, 40),
			Messages:  make([]models.ChatMessage, 0),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		cs.conversations[convID] = conv
	}

	conv.Messages = append(conv.Messages, models.ChatMessage{
		Role:    role,
		Content: content,
	})
	conv.UpdatedAt = time.Now()

	if conv.Title == "" || len(conv.Messages) == 2 {
		conv.Title = truncateForTitle(content, 40)
	}

	return cs.saveUnsafe()
}

// List returns all conversations (newest first)
func (cs *ConversationService) List() []*models.Conversation {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	result := make([]*models.Conversation, 0, len(cs.conversations))
	for _, conv := range cs.conversations {
		result = append(result, conv)
	}

	// Sort by updated time descending
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].UpdatedAt.After(result[i].UpdatedAt) {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	return result
}

func (cs *ConversationService) saveUnsafe() error {
	data, err := json.Marshal(cs.conversations)
	if err != nil {
		return err
	}
	return os.WriteFile(cs.filePath, data, 0644)
}

func (cs *ConversationService) load() error {
	data, err := os.ReadFile(cs.filePath)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &cs.conversations)
}

func truncateForTitle(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
