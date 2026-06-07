package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// EmbeddingService generates embeddings for text
type EmbeddingService struct {
	apiKey  string
	apiURL  string
	model   string
	client  *http.Client
}

type embedRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type embedResponse struct {
	Data []struct {
		Embedding []float64 `json:"embedding"`
		Index     int       `json:"index"`
	} `json:"data"`
}

// We use a local embedding approach with Anthropic-compatible API
// Falls back to a simple TF-IDF-like approach when API key is not set

func NewEmbeddingService(apiKey, apiURL, model string) *EmbeddingService {
	return &EmbeddingService{
		apiKey: apiKey,
		apiURL: apiURL,
		model:  model,
		client: &http.Client{},
	}
}

// GenerateEmbedding creates a vector for a single text
func (e *EmbeddingService) GenerateEmbedding(text string) ([]float64, error) {
	embeddings, err := e.GenerateEmbeddings([]string{text})
	if err != nil {
		return nil, err
	}
	if len(embeddings) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}
	return embeddings[0], nil
}

// GenerateEmbeddings creates vectors for multiple texts in batch
func (e *EmbeddingService) GenerateEmbeddings(texts []string) ([][]float64, error) {
	if e.apiKey == "" {
		return e.localEmbed(texts)
	}

	reqBody := embedRequest{
		Model: e.model,
		Input: texts,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	// Try Anthropic-style embedding endpoint first
	req, err := http.NewRequest("POST", e.apiURL, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", e.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := e.client.Do(req)
	if err != nil {
		// Fallback to local embedding
		return e.localEmbed(texts)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("embedding API error (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var result embedResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	embeddings := make([][]float64, len(result.Data))
	for _, d := range result.Data {
		embeddings[d.Index] = d.Embedding
	}
	return embeddings, nil
}

// localEmbed provides a hash-based fixed-dimension embedding.
// Uses character n-grams with binary presence for consistent matching
// across different vocabularies — crucial for Chinese text search.
const localEmbedDim = 256

func (e *EmbeddingService) localEmbed(texts []string) ([][]float64, error) {
	embeddings := make([][]float64, len(texts))
	for i, text := range texts {
		embeddings[i] = hashEmbed(text)
	}
	return embeddings, nil
}

// hashEmbed creates a fixed-size embedding by hashing character n-grams
// to buckets with binary presence (not TF), so vector magnitude reflects
// unique features rather than text length.
func hashEmbed(text string) []float64 {
	vec := make([]float64, localEmbedDim)
	seen := make(map[int]bool)
	runes := []rune(text)
	if len(runes) == 0 {
		return vec
	}

	// 1. Character bigrams: "定价", "方案" etc. — primary feature
	for i := 0; i < len(runes)-1; i++ {
		bigram := string(runes[i : i+2])
		bucket := hashString(bigram) % localEmbedDim
		if !seen[bucket] {
			seen[bucket] = true
			vec[bucket] = 1.0
		}
	}

	// 2. Individual characters: 每个字
	for _, r := range runes {
		bucket := hashString(string(r)) % localEmbedDim
		if !seen[bucket] {
			seen[bucket] = true
			vec[bucket] = 0.6
		}
	}

	return vec
}

// hashString is a simple FNV-1a hash
func hashString(s string) int {
	h := uint32(2166136261)
	for _, b := range []byte(s) {
		h ^= uint32(b)
		h *= 16777619
	}
	return int(h)
}

// tokenize splits text into simple tokens
func tokenize(text string) []string {
	var tokens []string
	word := ""
	for _, r := range text {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			word += string(r)
		} else if r >= 0x4e00 && r <= 0x9fff {
			// Chinese character: each char is a token
			if word != "" {
				tokens = append(tokens, word)
				word = ""
			}
			tokens = append(tokens, string(r))
		} else {
			if word != "" {
				tokens = append(tokens, word)
				word = ""
			}
		}
	}
	if word != "" {
		tokens = append(tokens, word)
	}
	return tokens
}
