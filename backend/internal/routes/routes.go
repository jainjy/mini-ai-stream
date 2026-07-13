package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/andrianina/mini-ai-stream/internal/handlers"
	"github.com/andrianina/mini-ai-stream/internal/middleware"
)

// Setup configures all routes and middleware for the application.
func Setup(
	r *gin.Engine,
	corsCfg middleware.CORSConfig,
	healthHandler *handlers.HealthHandler,
	chatHandler *handlers.ChatHandler,
	conversationHandler *handlers.ConversationHandler,
) {
	// Apply global middleware
	r.Use(middleware.NewCORS(corsCfg))
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())

	// Health check
	r.GET("/health", healthHandler.Health)

	// Chat routes
	chatGroup := r.Group("/chat")
	{
		chatGroup.POST("", chatHandler.Chat)
	}

	// Conversation routes
	convGroup := r.Group("/conversation")
	{
		convGroup.POST("", conversationHandler.CreateConversation)
		convGroup.GET("", conversationHandler.ListConversations)
		convGroup.GET("/:id", conversationHandler.GetConversation)
		convGroup.DELETE("/:id", conversationHandler.DeleteConversation)
	}
}
