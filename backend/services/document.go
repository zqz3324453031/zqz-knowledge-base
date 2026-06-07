package services

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// DocumentService handles document parsing and chunking
type DocumentService struct {
	uploadDir string
	chunkSize int
	chunkOverlap int
}

func NewDocumentService(uploadDir string) *DocumentService {
	os.MkdirAll(uploadDir, 0755)
	return &DocumentService{
		uploadDir:     uploadDir,
		chunkSize:     800,  // characters per chunk
		chunkOverlap:  80,   // overlap between chunks
	}
}

// ParsedDocument is the result of parsing a file
type ParsedDocument struct {
	ID       string
	Filename string
	Size     int64
	Chunks   []string
}

// ParseFile reads and chunks a document file
func (d *DocumentService) ParseFile(filePath, originalName string) (*ParsedDocument, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return nil, err
	}

	ext := strings.ToLower(filepath.Ext(originalName))
	var content string

	switch ext {
	case ".txt", ".md", ".go", ".py", ".js", ".ts", ".java", ".yaml", ".yml", ".json", ".xml", ".html", ".css":
		content, err = d.readText(file)
	case ".pdf":
		content, err = d.readText(file) // basic PDF text extraction
	default:
		content, err = d.readText(file) // try as text
	}

	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	if strings.TrimSpace(content) == "" {
		return nil, fmt.Errorf("file is empty or could not be parsed")
	}

	chunks := d.chunkText(content)

	return &ParsedDocument{
		ID:       uuid.New().String(),
		Filename: originalName,
		Size:     stat.Size(),
		Chunks:   chunks,
	}, nil
}

func (d *DocumentService) readText(r io.Reader) (string, error) {
	var builder strings.Builder
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // 1MB buffer
	for scanner.Scan() {
		builder.WriteString(scanner.Text())
		builder.WriteString("\n")
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return builder.String(), nil
}

// chunkText splits text into overlapping chunks, respecting character boundaries
func (d *DocumentService) chunkText(text string) []string {
	text = strings.TrimSpace(text)
	if len(text) == 0 {
		return nil
	}

	var chunks []string
	runes := []rune(text)

	if len(runes) <= d.chunkSize {
		return []string{text}
	}

	// Pre-split by double newlines (paragraph boundaries) to get cleaner chunks
	paragraphs := splitParagraphs(runes)

	for _, para := range paragraphs {
		if len(para) <= d.chunkSize {
			if len(para) > 0 {
				chunks = append(chunks, string(para))
			}
			continue
		}

		// Split long paragraphs into overlapping chunks
		start := 0
		for start < len(para) {
			end := start + d.chunkSize
			if end > len(para) {
				end = len(para)
			} else {
				// Try to break at a sentence boundary
				for i := end; i > start+d.chunkSize/2; i-- {
					r := para[i-1]
					if r == '.' || r == '。' || r == '!' || r == '！' || r == '?' || r == '？' || r == '\n' {
						end = i
						break
					}
				}
			}

			chunk := string(para[start:end])
			if trimmed := strings.TrimSpace(chunk); len(trimmed) > 0 {
				chunks = append(chunks, trimmed)
			}

			start = end - d.chunkOverlap
			if start <= 0 || start >= len(para) {
				break
			}
			// Prevent infinite loop
			if start <= len(para)*d.chunkOverlap/d.chunkSize {
				start = end
			}
		}
	}

	// If no chunks were created, fallback
	if len(chunks) == 0 && len(runes) > 0 {
		chunks = append(chunks, text)
	}

	return chunks
}

// splitParagraphs splits text by double newlines
func splitParagraphs(runes []rune) [][]rune {
	text := string(runes)
	parts := strings.Split(text, "\n\n")
	result := make([][]rune, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if len(trimmed) > 0 {
			result = append(result, []rune(trimmed))
		}
	}
	return result
}

// helper to count runes
func runeLen(s string) int {
	return utf8.RuneCountInString(s)
}
