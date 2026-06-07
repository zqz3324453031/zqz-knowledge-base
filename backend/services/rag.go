package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"rag-server/models"

	"github.com/google/uuid"
)

// RAGService orchestrates the RAG pipeline
type RAGService struct {
	vectorStore   *VectorStore
	embedding     *EmbeddingService
	docService    *DocumentService
	claudeAPIKey  string
	claudeAPIURL  string
	client        *http.Client
}

func NewRAGService(
	vs *VectorStore,
	es *EmbeddingService,
	ds *DocumentService,
	claudeKey, claudeURL string,
) *RAGService {
	return &RAGService{
		vectorStore:  vs,
		embedding:    es,
		docService:   ds,
		claudeAPIKey: claudeKey,
		claudeAPIURL: claudeURL,
		client:       &http.Client{},
	}
}

// ProcessDocument parses, embeds, and stores a document
func (r *RAGService) ProcessDocument(filePath, filename string) (*ParsedDocument, error) {
	doc, err := r.docService.ParseFile(filePath, filename)
	if err != nil {
		return nil, err
	}

	// Generate embeddings for each chunk
	embeddings, err := r.embedding.GenerateEmbeddings(doc.Chunks)
	if err != nil {
		return nil, fmt.Errorf("embedding generation failed: %w", err)
	}

	// Store chunks with embeddings
	chunks := make([]VectorChunk, len(doc.Chunks))
	for i, content := range doc.Chunks {
		chunks[i] = VectorChunk{
			ID:         uuid.New().String(),
			DocumentID: doc.ID,
			Filename:   filename,
			Content:    content,
			Embedding:  embeddings[i],
			Index:      i,
		}
	}

	if err := r.vectorStore.Add(chunks); err != nil {
		return nil, fmt.Errorf("failed to store chunks: %w", err)
	}

	return doc, nil
}

// Query performs RAG: embed query, search vector store, generate answer
func (r *RAGService) Query(question string) (string, []models.SourceInfo, error) {
	// 1. Embed the question
	queryEmbedding, err := r.embedding.GenerateEmbedding(question)
	if err != nil {
		return "", nil, fmt.Errorf("query embedding failed: %w", err)
	}

	// 2. Search vector store
	results, err := r.vectorStore.Search(queryEmbedding, 5)
	if err != nil {
		return "", nil, fmt.Errorf("vector search failed: %w", err)
	}

	// 3. Build context from results
	var contextBuilder strings.Builder
	sources := make([]models.SourceInfo, 0, len(results))
	for i, res := range results {
		if res.Similarity < 0.03 {
			continue
		}
		contextBuilder.WriteString(fmt.Sprintf("[文档片段 %d] (来源: %s)\n%s\n\n",
			i+1, res.Chunk.Filename, res.Chunk.Content))
		sources = append(sources, models.SourceInfo{
			DocumentID: res.Chunk.DocumentID,
			Filename:   res.Chunk.Filename,
			Content:    truncateStr(res.Chunk.Content, 200),
			Similarity: res.Similarity,
		})
	}

	context := contextBuilder.String()
	if context == "" {
		context = "暂无相关文档内容。"
	}

	// 4. Generate answer using Claude API (or fallback)
	answer, err := r.generateAnswer(context, question)
	if err != nil {
		// Fallback: answer based on retrieved context directly
		answer = r.fallbackAnswer(context, question)
	}

	return answer, sources, nil
}

// generateAnswer calls Claude API to generate a contextual answer
func (r *RAGService) generateAnswer(context, question string) (string, error) {
	if r.claudeAPIKey == "" {
		return "", fmt.Errorf("no API key configured, using fallback")
	}

	systemPrompt := `你是一个专业的知识库问答助手。请根据提供的文档片段回答用户的问题。

规则：
1. 如果文档片段中包含答案，请用中文准确回答，引用相关文档名称
2. 如果文档片段不包含足够信息，请诚实地说"根据已有文档无法回答此问题"
3. 回答要简洁清晰，尽量分点列出关键信息
4. 在回答末尾注明引用的文档名称`

	reqBody := map[string]interface{}{
		"model": "claude-sonnet-4-6",
		"max_tokens": 2048,
		"system": systemPrompt,
		"messages": []map[string]interface{}{
			{
				"role": "user",
				"content": fmt.Sprintf("文档内容：\n%s\n\n用户问题：%s", context, question),
			},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", r.claudeAPIURL, bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", r.claudeAPIKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := r.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Claude API error (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if len(result.Content) > 0 {
		return result.Content[0].Text, nil
	}
	return "", fmt.Errorf("empty response from Claude")
}

// fallbackAnswer provides a simple answer based on retrieved context
func (r *RAGService) fallbackAnswer(context, question string) string {
	if context == "暂无相关文档内容。" {
		return "当前知识库中没有找到与您问题相关的文档。请先上传一些文档到知识库中。"
	}
	return fmt.Sprintf(
		"根据知识库中的文档内容，以下是可能与您问题相关的信息：\n\n%s\n\n---\n💡 提示：配置 CLAUDE_API_KEY 环境变量即可获得更智能的 AI 回答。",
		context,
	)
}

// DeleteDocument removes a document and its chunks
func (r *RAGService) DeleteDocument(docID string) error {
	return r.vectorStore.DeleteByDocumentID(docID)
}

// GetDocuments returns all stored documents
func (r *RAGService) GetDocuments() []struct {
	DocumentID string `json:"document_id"`
	Filename   string `json:"filename"`
	Chunks     int    `json:"chunks"`
} {
	return r.vectorStore.GetDocuments()
}

// GetStats returns storage statistics
func (r *RAGService) GetStats() (chunks int, docs int) {
	return r.vectorStore.Stats()
}

func truncateStr(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
