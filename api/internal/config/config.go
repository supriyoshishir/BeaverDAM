package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Auth     AuthConfig
	Storage  StorageConfig
	Queue    QueueConfig
	AI       AIConfig
	Worker   WorkerConfig
	Email    EmailConfig
}

type EmailConfig struct {
	ConnectionString string // ACS connection string (endpoint=...;accesskey=...)
	FromAddress      string // verified ACS sender address
	UseLog           bool   // true = dev log sender (no real delivery)
}

type AIConfig struct {
	VisionEndpoint string
	VisionKey      string
	UseMock        bool // true = deterministic mock vision (local dev/tests)
}

type WorkerConfig struct {
	HealthPort       string
	SubscriptionName string // Service Bus subscription name
	ScanMode         string // "defender" (async Defender for Storage) | "allow_all" (dev)
}

type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	AppBaseURL   string // public base URL for share links, e.g. https://app.beaverdam.com
}

type DatabaseConfig struct {
	URL            string
	MaxConnections int32
	MinConnections int32
	ConnectTimeout time.Duration
}

type AuthConfig struct {
	JWTSecret   string
	TokenExpiry time.Duration
}

type StorageConfig struct {
	AccountName string
	AccountKey  string
	Endpoint    string
	Container   string
	UseEmulator bool // true = connect to Azurite instead of real Azure
}

type QueueConfig struct {
	ConnectionString string
}

func Load() (*Config, error) {
	dbURL, err := requireEnv("DATABASE_URL")
	if err != nil {
		return nil, err
	}
	jwtSecret, err := requireEnv("JWT_SECRET")
	if err != nil {
		return nil, err
	}

	return &Config{
		Server: ServerConfig{
			Port:         getEnv("PORT", "8080"),
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			AppBaseURL:   getEnv("APP_BASE_URL", "https://app.beaverdam.com"),
		},
		Database: DatabaseConfig{
			URL:            dbURL,
			MaxConnections: int32(getEnvInt("DB_MAX_CONNS", 25)),
			MinConnections: int32(getEnvInt("DB_MIN_CONNS", 5)),
			ConnectTimeout: 10 * time.Second,
		},
		Auth: AuthConfig{
			JWTSecret:   jwtSecret,
			TokenExpiry: getEnvDuration("JWT_EXPIRY", 15*time.Minute),
		},
		Storage: StorageConfig{
			AccountName: getEnv("AZURE_STORAGE_ACCOUNT", "devstoreaccount1"),
			AccountKey:  getEnv("AZURE_STORAGE_KEY", ""),
			Endpoint:    getEnv("AZURE_STORAGE_ENDPOINT", "http://localhost:10000/devstoreaccount1"),
			Container:   getEnv("AZURE_STORAGE_CONTAINER", "assets"),
			UseEmulator: getEnvBool("AZURE_STORAGE_EMULATOR", true),
		},
		Queue: QueueConfig{
			ConnectionString: getEnv("AZURE_SERVICE_BUS_CONNECTION_STRING", ""),
		},
		AI: AIConfig{
			VisionEndpoint: getEnv("AZURE_VISION_ENDPOINT", ""),
			VisionKey:      getEnv("AZURE_VISION_KEY", ""),
			UseMock:        getEnvBool("AI_USE_MOCK", true),
		},
		Worker: WorkerConfig{
			HealthPort:       getEnv("WORKER_HEALTH_PORT", "8081"),
			SubscriptionName: getEnv("SERVICE_BUS_SUBSCRIPTION", "worker"),
			ScanMode:         getEnv("SCAN_MODE", "allow_all"),
		},
		Email: EmailConfig{
			ConnectionString: getEnv("ACS_CONNECTION_STRING", ""),
			FromAddress:      getEnv("EMAIL_FROM_ADDRESS", ""),
			UseLog:           getEnvBool("EMAIL_USE_LOG", true),
		},
	}, nil
}

func requireEnv(key string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", fmt.Errorf("required environment variable %q is not set", key)
	}
	return v, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v == "true" || v == "1" || v == "yes"
}
