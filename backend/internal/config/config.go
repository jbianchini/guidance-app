package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime configuration for the GuideLocal Go orchestrator.
type Config struct {
	BackendHost              string
	BackendPort              int
	SQLitePath               string
	FrameBufferSize          int
	MaxFrameBytes            int
	OllamaBaseURL            string
	OllamaModel              string
	OllamaTimeout            time.Duration
	OllamaMock               bool
	PerceptionBaseURL        string
	PerceptionTimeout        time.Duration
	PerceptionEnabled        bool
	ProactiveCooldownSeconds int
	StaticDir                string
}

// Load reads optional .env files and environment variables with safe local defaults.
func Load() Config {
	loadDotEnv(".env")
	loadDotEnv("../.env")

	return Config{
		BackendHost:              getEnv("BACKEND_HOST", "127.0.0.1"),
		BackendPort:              getEnvInt("BACKEND_PORT", 8080),
		SQLitePath:               getEnv("SQLITE_PATH", "./data/guidelocal.db"),
		FrameBufferSize:          getEnvInt("FRAME_BUFFER_SIZE", 10),
		MaxFrameBytes:            getEnvInt("MAX_FRAME_BYTES", 5*1024*1024),
		OllamaBaseURL:            strings.TrimRight(getEnv("OLLAMA_BASE_URL", "http://127.0.0.1:11434"), "/"),
		OllamaModel:              getEnv("OLLAMA_MODEL", "qwen3-vl:4b"),
		OllamaTimeout:            time.Duration(getEnvInt("OLLAMA_TIMEOUT_SECONDS", 60)) * time.Second,
		OllamaMock:               getEnvBool("OLLAMA_MOCK", false),
		PerceptionBaseURL:        strings.TrimRight(getEnv("PERCEPTION_BASE_URL", "http://127.0.0.1:8001"), "/"),
		PerceptionTimeout:        time.Duration(getEnvInt("PERCEPTION_TIMEOUT_MS", 3000)) * time.Millisecond,
		PerceptionEnabled:        getEnvBool("PERCEPTION_ENABLED", true),
		ProactiveCooldownSeconds: getEnvInt("PROACTIVE_COOLDOWN_SECONDS", 45),
		StaticDir:                getEnv("STATIC_DIR", "../frontend/dist"),
	}
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		switch strings.ToLower(v) {
		case "true", "1", "yes", "on":
			return true
		case "false", "0", "no", "off":
			return false
		}
	}
	return fallback
}
