package config

import "os"

type Config struct {
	ServerPort    string
	ChromaURL     string
	ClaudeAPIKey  string
	ClaudeAPIURL  string
	EmbeddingModel string
	UploadDir     string
	MaxFileSize   int64
}

func Load() *Config {
	return &Config{
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		ChromaURL:     getEnv("CHROMA_URL", "http://localhost:8000"),
		ClaudeAPIKey:  getEnv("CLAUDE_API_KEY", ""),
		ClaudeAPIURL:  getEnv("CLAUDE_API_URL", "https://api.anthropic.com/v1/messages"),
		EmbeddingModel: getEnv("EMBEDDING_MODEL", "claude-3-embedding"),
		UploadDir:     getEnv("UPLOAD_DIR", "./uploads"),
		MaxFileSize:   50 * 1024 * 1024, // 50MB
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
