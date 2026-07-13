package services

import (
	"github.com/andrianina/mini-ai-stream/internal/stream"
	"github.com/andrianina/mini-ai-stream/internal/utils"
	"go.uber.org/zap"
)

// ChatService orchestrates the chat flow: generating a response and streaming it.
type ChatService struct {
	fakeAI          *FakeAIService
	streamSvc       *StreamService
	conversationSvc *ConversationService
}

// NewChatService creates a new ChatService.
func NewChatService(fakeAI *FakeAIService, streamSvc *StreamService, conversationSvc *ConversationService) *ChatService {
	return &ChatService{
		fakeAI:          fakeAI,
		streamSvc:       streamSvc,
		conversationSvc: conversationSvc,
	}
}

// HandleChat processes a user message, generates a simulated response, and streams it back.
// It takes the user message, personality, conversation ID, and a stream writer.
// Returns the conversation ID and the generated message ID.
func (s *ChatService) HandleChat(writer *stream.Writer, message string, personality string, conversationID string) (string, string) {
	logger := utils.GetLogger()

	// Create conversation if not provided
	var convID string
	if conversationID == "" {
		conv := s.conversationSvc.Create("")
		convID = conv.ID
		logger.Info("Created new conversation", zap.String("conversation_id", convID))
	} else {
		convID = conversationID
	}

	// Add the user message to the conversation
	_, err := s.conversationSvc.AddMessage(convID, "user", message)
	if err != nil {
		logger.Error("Failed to add user message", zap.Error(err))
		return convID, ""
	}

	// Generate title from first message if title is empty
	if err := s.conversationSvc.GenerateTitle(convID); err != nil {
		logger.Warn("Failed to generate title", zap.Error(err))
	}

	// Generate a simulated AI response
	response := s.fakeAI.GenerateResponse(message, personality)

	// Add the assistant message to the conversation
	assistantMsg, err := s.conversationSvc.AddMessage(convID, "assistant", response)
	if err != nil {
		logger.Error("Failed to add assistant message", zap.Error(err))
		return convID, ""
	}

	// Stream the response back to the client
	messageID := assistantMsg.ID
	go s.streamSvc.StreamResponse(writer, response, messageID)

	return convID, messageID
}
