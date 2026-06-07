package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"rag-server/config"
	"rag-server/handlers"
	"rag-server/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	// Ensure data directory exists
	dataDir := "data"
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	// Ensure upload temp directory exists
	os.MkdirAll(cfg.UploadDir, 0755)

	// Initialize services
	embeddingService := services.NewEmbeddingService(
		cfg.ClaudeAPIKey,
		"https://api.anthropic.com/v1/embeddings",
		cfg.EmbeddingModel,
	)

	vectorStore, err := services.NewVectorStore(filepath.Join(dataDir, "vectors.json"))
	if err != nil {
		log.Fatalf("Failed to initialize vector store: %v", err)
	}

	docService := services.NewDocumentService(cfg.UploadDir)

	ragService := services.NewRAGService(
		vectorStore,
		embeddingService,
		docService,
		cfg.ClaudeAPIKey,
		cfg.ClaudeAPIURL,
	)

	conversationService, err := services.NewConversationService(filepath.Join(dataDir, "conversations.json"))
	if err != nil {
		log.Fatalf("Failed to initialize conversation service: %v", err)
	}

	// Initialize handlers
	docHandler := handlers.NewDocumentHandler(ragService, cfg.UploadDir)
	chatHandler := handlers.NewChatHandler(ragService, conversationService)

	// Setup Gin router
	router := gin.Default()

	// CORS for Vue frontend
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// API routes
	api := router.Group("/api")
	{
		// Health
		api.GET("/health", chatHandler.HealthCheck)

		// Documents
		api.POST("/documents/upload", docHandler.Upload)
		api.GET("/documents", docHandler.List)
		api.DELETE("/documents/:id", docHandler.Delete)

		// Chat
		api.POST("/chat", chatHandler.SendMessage)
		api.GET("/conversations", chatHandler.ListConversations)
		api.GET("/conversations/:id", chatHandler.GetConversation)
	}

	// Serve uploaded files (if needed for reference)
	router.Static("/uploads", cfg.UploadDir)

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	fmt.Printf(`
╔══════════════════════════════════════════════╗
║         RAG Knowledge Base Server            ║
║           Go + Vue + Docker                   ║
╠══════════════════════════════════════════════╣
║  Server:  http://localhost%s                ║
║  Health:  http://localhost%s/api/health     ║
║  API:     http://localhost%s/api/*          ║
╚══════════════════════════════════════════════╝
`, addr, addr, addr)

	log.Printf("Starting server on port %s", cfg.ServerPort)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
