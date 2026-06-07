package models

import "time"

// Document represents an uploaded knowledge base document
type Document struct {
	ID        string    `json:"id"`
	Filename  string    `json:"filename"`
	Size      int64     `json:"size"`
	Chunks    int       `json:"chunks"`
	CreatedAt time.Time `json:"created_at"`
}

// Chunk is a text segment with its embedding vector
type Chunk struct {
	ID         string    `json:"id"`
	DocumentID string    `json:"document_id"`
	Content    string    `json:"content"`
	Embedding  []float32 `json:"embedding,omitempty"`
	Index      int       `json:"index"`
}

// ChatMessage is a single turn in a conversation
type ChatMessage struct {
	Role    string `json:"role"` // "user" or "assistant"
	Content string `json:"content"`
}

// ChatRequest is the incoming chat request
type ChatRequest struct {
	ConversationID string `json:"conversation_id"`
	Message        string `json:"message"`
}

// ChatResponse is the RAG-augmented response
type ChatResponse struct {
	ConversationID string       `json:"conversation_id"`
	Message        string       `json:"message"`
	Sources        []SourceInfo `json:"sources"`
}

// SourceInfo shows which document chunks were used
type SourceInfo struct {
	DocumentID   string  `json:"document_id"`
	Filename     string  `json:"filename"`
	Content      string  `json:"content"`
	Similarity   float64 `json:"similarity"`
}

// Conversation stores chat history
type Conversation struct {
	ID        string        `json:"id"`
	Title     string        `json:"title"`
	Messages  []ChatMessage `json:"messages"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// UploadResponse returned after document upload
type UploadResponse struct {
	Document Document `json:"document"`
	Message  string   `json:"message"`
}

// ErrorResponse for API errors
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}
