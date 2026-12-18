package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port            string
	DbHost          string
	DbUser          string
	DbPassword      string
	DbName          string
	DbPort          string
	JwtSecret       string
	RedisAddr       string
	RedisPassword   string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	BaseURL         string
}

func Load() *Config {
	err := godotenv.Load()

	if err != nil {
		log.Println("Error loading .env")
	}

	accessTTL, err := time.ParseDuration(LoadEnv("ACCESS_TOKEN_TTL", "15m"))
	if err != nil {
		accessTTL = time.Minute * 15
	}

	refreshTTL, err := time.ParseDuration(LoadEnv("REFRESH_TOKEN_TTL", "168h"))
	if err != nil {
		refreshTTL = time.Hour * 168
	}

	return &Config{
		Port:            LoadEnv("PORT", "3000"),
		DbHost:          LoadEnv("DB_HOST", "localhost"),
		DbUser:          LoadEnv("DB_USER", "postgres"),
		DbPassword:      LoadEnv("DB_PASSWORD", ""),
		DbName:          LoadEnv("DB_NAME", "url_shorter_db"),
		DbPort:          LoadEnv("DB_PORT", "5432"),
		JwtSecret:       LoadEnv("JWT_SECRET", "STRONG_SECRET"),
		RedisAddr:       LoadEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:   LoadEnv("REDIS_PASSWORD", ""),
		AccessTokenTTL:  accessTTL,
		RefreshTokenTTL: refreshTTL,
		BaseURL:         LoadEnv("BASE_URL", "http://localhost:3000"),
	}
}

func LoadEnv(key, replacement string) string {
	val := os.Getenv(key)

	if val == "" {
		return replacement
	}

	return val
}
