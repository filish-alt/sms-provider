package utils

import (
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration
type Config struct {
	// Server
	Port string
	Env  string // development, staging, production

	// Database
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// SMPP Configuration
	SMPPHost        string
	SMPPPort        int
	SMPPSystemID    string
	SMPPPassword    string
	SMPPSystemType  string
	SMPPBindMode    string // transmitter, receiver, transceiver
	SMPPEnquireLink int    // seconds between enquire_link
	SMPPPoolSize    int    // number of connections in pool
	SMPPRateLimit   int    // messages per second
	SMPPSourceTON   int    // source address TON
	SMPPSourceNPI   int    // source address NPI
	SMPPDestTON     int    // destination address TON
	SMPPDestNPI     int    // destination address NPI

	// Kafka Configuration
	KafkaBrokers  []string
	KafkaTopicSMS string
	KafkaTopicDLR string

	SecretKey  string
	Expiration time.Duration
	RefreshExp time.Duration

	// Auth Service
	AuthAPIURL   string
	AppAuthToken string
	ServiceID    string // Service ID for this application in the central auth service
}

// AppConfig is the global configuration instance
var AppConfig *Config

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	config := &Config{
		// Server
		Port: getEnv("PORT", "8080"),
		Env:  getEnv("ENV", "development"),

		// Database
		DBHost:     getEnv("POSTGRES_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("POSTGRES_USER", "postgres"),
		DBPassword: getEnv("POSTGRES_PASSWORD", ""),
		DBName:     getEnv("POSTGRES_DATABASE", "cheche_sms"),
		DBSSLMode:  getEnv("DB_SSL_MODE", "disable"),

		// SMPP
		SMPPHost:        getEnv("SMPP_HOST", ""),
		SMPPPort:        getEnvInt("SMPP_PORT", 2775),
		SMPPSystemID:    getEnv("SMPP_SYSTEM_ID", ""),
		SMPPPassword:    getEnv("SMPP_PASSWORD", ""),
		SMPPSystemType:  getEnv("SMPP_SYSTEM_TYPE", ""),
		SMPPBindMode:    getEnv("SMPP_BIND_MODE", "transceiver"),
		SMPPEnquireLink: getEnvInt("SMPP_ENQUIRE_LINK", 30),
		SMPPPoolSize:    getEnvInt("SMPP_POOL_SIZE", 5),
		SMPPRateLimit:   getEnvInt("SMPP_RATE_LIMIT", 100),
		SMPPSourceTON:   getEnvInt("SMPP_SOURCE_TON", 5), // alphanumeric
		SMPPSourceNPI:   getEnvInt("SMPP_SOURCE_NPI", 0),
		SMPPDestTON:     getEnvInt("SMPP_DEST_TON", 1), // international
		SMPPDestNPI:     getEnvInt("SMPP_DEST_NPI", 1), // E.164

		// Kafka
		KafkaBrokers:  []string{getEnv("KAFKA_BROKERS", "localhost:9092")},
		KafkaTopicSMS: getEnv("KAFKA_TOPIC_SMS", "sms-notifications"),
		KafkaTopicDLR: getEnv("KAFKA_TOPIC_DLR", "sms-dlrs"),

		SecretKey:  getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		Expiration: getDurationEnv("JWT_EXPIRATION", 24*time.Hour),
		RefreshExp: getDurationEnv("JWT_REFRESH_EXPIRATION", 7*24*time.Hour),

		// Auth Service
		AuthAPIURL:   getEnv("AUTH_API_URL", "https://auth.cheche.et/api/v1"),
		AppAuthToken: getEnv("APP_AUTH_TOKEN", "Y2hlY2hlLWNlbnRyYWwtYXV0aAo="),
		ServiceID:    getEnv("APP_SERVICE_ID", "403aefaa-593a-4ddc-a20d-3c9dd0155789"),
	}

	AppConfig = config
	return config
}

// getEnv gets an environment variable with a default fallback
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt gets an environment variable as int with a default fallback
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
