package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/andrianina/mini-ai-stream/internal/services"
	"github.com/andrianina/mini-ai-stream/internal/utils"
	apperrors "github.com/andrianina/mini-ai-stream/pkg/errors"
	"go.uber.org/zap"
)

// ConversationHandler handles conversation-related HTTP requests.
type ConversationHandler struct {
	conversationService *services.ConversationService
}

// NewConversationHandler creates a new ConversationHandler.
func NewConversationHandler(conversationService *services.ConversationService) *ConversationHandler {
	return &ConversationHandler{
		conversationService: conversationService,
	}
}

// CreateConversation handles POST /conversation request to create a new conversation.
func (h *ConversationHandler) CreateConversation(c *gin.Context) {
	var req struct {
		Title string `json:"title"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		// Allow empty body for creating a conversation without title
		req.Title = ""
	}

	conv := h.conversationService.Create(req.Title)
	utils.GetLogger().Info("Created conversation", zap.String("id", conv.ID))

	utils.SuccessResponse(c, http.StatusCreated, conv)
}

// ListConversations handles GET /conversation request to list all conversations.
func (h *ConversationHandler) ListConversations(c *gin.Context) {
	conversations := h.conversationService.List()
	utils.SuccessResponse(c, http.StatusOK, conversations)
}

// GetConversation handles GET /conversation/:id request to get a specific conversation.
func (h *ConversationHandler) GetConversation(c *gin.Context) {
	id := c.Param("id")

	conv, err := h.conversationService.Get(id)
	if err != nil {
		utils.NotFound(c, "Conversation not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, conv)
}

// DeleteConversation handles DELETE /conversation/:id request to delete a conversation.
func (h *ConversationHandler) DeleteConversation(c *gin.Context) {
	id := c.Param("id")

	if err := h.conversationService.Delete(id); err != nil {
		if err == apperrors.ErrConversationNotFound {
			utils.NotFound(c, "Conversation not found")
			return
		}
		utils.InternalError(c, "Failed to delete conversation")
		return
	}

	utils.GetLogger().Info("Deleted conversation", zap.String("id", id))
	utils.SuccessResponse(c, http.StatusOK, gin.H{"message": "Conversation deleted"})
}
