package handlers

import (
	"net/http"

	"rag-server/models"
	"rag-server/services"

	"github.com/gin-gonic/gin"
)

// ChatHandler handles chat and RAG query requests
type ChatHandler struct {
	ragService        *services.RAGService
	conversationService *services.ConversationService
}

func NewChatHandler(rag *services.RAGService, conv *services.ConversationService) *ChatHandler {
	return &ChatHandler{
		ragService:        rag,
		conversationService: conv,
	}
}

// SendMessage handles a chat message with RAG
func (h *ChatHandler) SendMessage(c *gin.Context) {
	var req models.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_request",
			Message: "请求格式错误",
		})
		return
	}

	if req.Message == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "empty_message",
			Message: "消息不能为空",
		})
		return
	}

	// Save user message
	if req.ConversationID == "" {
		conv := h.conversationService.Create(req.Message)
		req.ConversationID = conv.ID
	}
	h.conversationService.AddMessage(req.ConversationID, "user", req.Message)

	// Perform RAG query
	answer, sources, err := h.ragService.Query(req.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "rag_error",
			Message: "查询失败: " + err.Error(),
		})
		return
	}

	// Save assistant response
	h.conversationService.AddMessage(req.ConversationID, "assistant", answer)

	c.JSON(http.StatusOK, models.ChatResponse{
		ConversationID: req.ConversationID,
		Message:        answer,
		Sources:        sources,
	})
}

// ListConversations returns all conversations
func (h *ChatHandler) ListConversations(c *gin.Context) {
	convs := h.conversationService.List()
	c.JSON(http.StatusOK, gin.H{"conversations": convs})
}

// GetConversation returns a single conversation with messages
func (h *ChatHandler) GetConversation(c *gin.Context) {
	id := c.Param("id")
	conv, ok := h.conversationService.Get(id)
	if !ok {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "not_found",
			Message: "对话不存在",
		})
		return
	}
	c.JSON(http.StatusOK, conv)
}

// HealthCheck simple status endpoint
func (h *ChatHandler) HealthCheck(c *gin.Context) {
	chunks, docs := h.ragService.GetStats()
	c.JSON(http.StatusOK, gin.H{
		"status":       "ok",
		"chunks":       chunks,
		"documents":    docs,
		"service":      "RAG Knowledge Base",
	})
}
