package services

import (
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/andrianina/mini-ai-stream/internal/models"
	apperrors "github.com/andrianina/mini-ai-stream/pkg/errors"
)

// ConversationService manages conversations in memory.
type ConversationService struct {
	mu            sync.RWMutex
	conversations map[string]*models.Conversation
}

// NewConversationService creates a new ConversationService.
func NewConversationService() *ConversationService {
	return &ConversationService{
		conversations: make(map[string]*models.Conversation),
	}
}

// Create creates a new conversation with an optional title.
func (s *ConversationService) Create(title string) *models.Conversation {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	conv := &models.Conversation{
		ID:        uuid.New().String(),
		Title:     title,
		Messages:  make([]models.Message, 0),
		CreatedAt: now,
		UpdatedAt: now,
	}

	s.conversations[conv.ID] = conv
	return conv
}

// Get retrieves a conversation by its ID.
func (s *ConversationService) Get(id string) (*models.Conversation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	conv, exists := s.conversations[id]
	if !exists {
		return nil, apperrors.ErrConversationNotFound
	}

	return conv, nil
}

// List returns all conversations.
func (s *ConversationService) List() []*models.Conversation {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*models.Conversation, 0, len(s.conversations))
	for _, conv := range s.conversations {
		result = append(result, conv)
	}

	return result
}

// Delete removes a conversation by its ID.
func (s *ConversationService) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.conversations[id]; !exists {
		return apperrors.ErrConversationNotFound
	}

	delete(s.conversations, id)
	return nil
}

// AddMessage adds a message to a conversation.
func (s *ConversationService) AddMessage(conversationID string, role string, content string) (*models.Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	conv, exists := s.conversations[conversationID]
	if !exists {
		return nil, apperrors.ErrConversationNotFound
	}

	msg := models.Message{
		ID:        uuid.New().String(),
		Role:      role,
		Content:   content,
		CreatedAt: time.Now(),
	}

	conv.Messages = append(conv.Messages, msg)
	conv.UpdatedAt = time.Now()

	return &msg, nil
}

// GenerateTitle generates a title for a conversation based on the first message.
func (s *ConversationService) GenerateTitle(conversationID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	conv, exists := s.conversations[conversationID]
	if !exists {
		return apperrors.ErrConversationNotFound
	}

	if len(conv.Messages) == 0 {
		return nil
	}

	// Use the first user message as the title (truncated)
	title := conv.Messages[0].Content
	if len(title) > 50 {
		title = title[:50] + "..."
	}
	conv.Title = title

	return nil
}
