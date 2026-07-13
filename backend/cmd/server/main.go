package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"github.com/andrianina/mini-ai-stream/internal/config"
	"github.com/andrianina/mini-ai-stream/internal/handlers"
	"github.com/andrianina/mini-ai-stream/internal/middleware"
	"github.com/andrianina/mini-ai-stream/internal/routes"
	"github.com/andrianina/mini-ai-stream/internal/services"
	"github.com/andrianina/mini-ai-stream/internal/utils"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		panic("Failed to load configuration: " + err.Error())
	}

	// Initialize logger
	utils.InitLogger(cfg.LogLevel, cfg.LogFormat)
	defer utils.SyncLogger()

	logger := utils.GetLogger()
	logger.Info("Starting "+cfg.AppName,
		zap.String("env", cfg.AppEnv),
		zap.String("address", cfg.Address()),
	)

	// Initialize services
	fakeAIService := services.NewFakeAIService()
	streamService := services.NewStreamService(cfg.StreamChunkSize, cfg.StreamDelayMS)
	conversationService := services.NewConversationService()
	chatService := services.NewChatService(fakeAIService, streamService, conversationService)

	// Initialize validator
	validator := utils.NewValidator()

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler()
	chatHandler := handlers.NewChatHandler(chatService, validator)
	conversationHandler := handlers.NewConversationHandler(conversationService)

	// Initialize Gin router
	ginMode := gin.DebugMode
	if cfg.AppEnv == "production" {
		ginMode = gin.ReleaseMode
	}
	gin.SetMode(ginMode)

	r := gin.New()

	// Setup routes
	corsCfg := middleware.CORSConfig{
		AllowedOrigins: cfg.CORSAllowedOrigins,
	}
	routes.Setup(r, corsCfg, healthHandler, chatHandler, conversationHandler)

	// Start server in a goroutine
	go func() {
		logger.Info("Server listening on " + cfg.Address())
		if err := r.Run(cfg.Address()); err != nil {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")
	logger.Info("Server stopped")
}
