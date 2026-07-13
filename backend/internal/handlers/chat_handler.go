package handlers

import (
	"github.com/gin-gonic/gin"

	"github.com/andrianina/mini-ai-stream/internal/models"
	"github.com/andrianina/mini-ai-stream/internal/services"
	"github.com/andrianina/mini-ai-stream/internal/stream"
	"github.com/andrianina/mini-ai-stream/internal/utils"
	"go.uber.org/zap"
)

// ChatHandler handles chat-related HTTP requests with streaming responses.
type ChatHandler struct {
	chatService *services.ChatService
	validator   *utils.CustomValidator
}

// NewChatHandler creates a new ChatHandler.
func NewChatHandler(chatService *services.ChatService, validator *utils.CustomValidator) *ChatHandler {
	return &ChatHandler{
		chatService: chatService,
		validator:   validator,
	}
}

// Chat handles the POST /chat endpoint.
// It validates the request, sets up SSE headers, and streams the response.
func (h *ChatHandler) Chat(c *gin.Context) {
	var req models.ChatRequest

	// Bind and validate JSON body
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// Validate using custom validator
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	// Set personality to default if not provided
	personality := req.Personality
	if personality == "" {
		personality = utils.DefaultPersonality
	}

	logger := utils.GetLogger()
	logger.Info("Chat request received",
		zap.String("personality", personality),
		zap.String("conversation_id", req.ConversationID),
		zap.Int("message_length", len(req.Message)),
	)

	// Set up SSE streaming headers
	stream.SetupHeaders(c)

	// Create stream writer
	writer, err := stream.NewWriter(c)
	if err != nil {
		utils.GetLogger().Error("Failed to create stream writer", zap.Error(err))
		utils.InternalError(c, "Streaming not supported")
		return
	}

	// Handle chat - this starts streaming in the background
	h.chatService.HandleChat(writer, req.Message, personality, req.ConversationID)

	// Keep the connection open while the stream is happening
	select {
	case <-c.Request.Context().Done():
		logger.Info("Client disconnected from stream")
	}
}
