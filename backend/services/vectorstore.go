package services

import (
	"encoding/json"
	"math"
	"os"
	"sort"
	"sync"
)

// VectorStore is an in-memory vector database with file persistence
type VectorStore struct {
	mu       sync.RWMutex
	chunks   []VectorChunk
	filePath string
}

// VectorChunk is a chunk stored in the vector store
type VectorChunk struct {
	ID         string    `json:"id"`
	DocumentID string    `json:"document_id"`
	Filename   string    `json:"filename"`
	Content    string    `json:"content"`
	Embedding  []float64 `json:"embedding"`
	Index      int       `json:"index"`
}

// SearchResult from vector similarity search
type SearchResult struct {
	Chunk      VectorChunk
	Similarity float64
}

func NewVectorStore(filePath string) (*VectorStore, error) {
	vs := &VectorStore{
		chunks:   make([]VectorChunk, 0),
		filePath: filePath,
	}
	// Try to load existing data
	if err := vs.load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return vs, nil
}

// Add inserts chunks with their embeddings into the store
func (vs *VectorStore) Add(chunks []VectorChunk) error {
	vs.mu.Lock()
	defer vs.mu.Unlock()

	vs.chunks = append(vs.chunks, chunks...)
	return vs.saveUnsafe()
}

// Search finds the top-k most similar chunks to the query embedding
func (vs *VectorStore) Search(queryEmbedding []float64, topK int) ([]SearchResult, error) {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	if len(vs.chunks) == 0 {
		return nil, nil
	}

	results := make([]SearchResult, 0, len(vs.chunks))
	for _, chunk := range vs.chunks {
		if len(chunk.Embedding) == 0 {
			continue
		}
		sim := cosineSimilarity(queryEmbedding, chunk.Embedding)
		results = append(results, SearchResult{
			Chunk:      chunk,
			Similarity: sim,
		})
	}

	// Sort by similarity descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})

	if topK > len(results) {
		topK = len(results)
	}
	return results[:topK], nil
}

// DeleteByDocumentID removes all chunks for a document
func (vs *VectorStore) DeleteByDocumentID(docID string) error {
	vs.mu.Lock()
	defer vs.mu.Unlock()

	filtered := make([]VectorChunk, 0, len(vs.chunks))
	for _, c := range vs.chunks {
		if c.DocumentID != docID {
			filtered = append(filtered, c)
		}
	}
	vs.chunks = filtered
	return vs.saveUnsafe()
}

// Stats returns total chunks and documents count
func (vs *VectorStore) Stats() (chunks int, docs int) {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	chunks = len(vs.chunks)
	docSet := make(map[string]bool)
	for _, c := range vs.chunks {
		docSet[c.DocumentID] = true
	}
	return chunks, len(docSet)
}

// GetDocuments returns unique documents info
func (vs *VectorStore) GetDocuments() []struct {
	DocumentID string `json:"document_id"`
	Filename   string `json:"filename"`
	Chunks     int    `json:"chunks"`
} {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	type docInfo struct {
		filename string
		chunks   int
	}
	docs := make(map[string]*docInfo)
	for _, c := range vs.chunks {
		if d, ok := docs[c.DocumentID]; ok {
			d.chunks++
		} else {
			docs[c.DocumentID] = &docInfo{filename: c.Filename, chunks: 1}
		}
	}

	result := make([]struct {
		DocumentID string `json:"document_id"`
		Filename   string `json:"filename"`
		Chunks     int    `json:"chunks"`
	}, 0, len(docs))
	for id, info := range docs {
		result = append(result, struct {
			DocumentID string `json:"document_id"`
			Filename   string `json:"filename"`
			Chunks     int    `json:"chunks"`
		}{id, info.filename, info.chunks})
	}
	return result
}

func (vs *VectorStore) saveUnsafe() error {
	data, err := json.Marshal(vs.chunks)
	if err != nil {
		return err
	}
	return os.WriteFile(vs.filePath, data, 0644)
}

func (vs *VectorStore) load() error {
	data, err := os.ReadFile(vs.filePath)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &vs.chunks)
}

// cosineSimilarity between two vectors
func cosineSimilarity(a, b []float64) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}

	// If dimensions differ, use the smaller one
	n := len(a)
	if len(b) < n {
		n = len(b)
	}

	var dotProduct, normA, normB float64
	for i := 0; i < n; i++ {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}
	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}
