package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port       string
	DbHost     string
	DbUser     string
	DbPassword string
	DbName     string
	DbPort     string
}

func Load() *Config {
	err := godotenv.Load()

	if err != nil {
		log.Println("Error loading .env")
	}

	return &Config{
		Port:       LoadEnv("PORT", "3000"),
		DbHost:     LoadEnv("DB_HOST", "localhost"),
		DbUser:     LoadEnv("DB_USER", "postgres"),
		DbPassword: LoadEnv("DB_PASSWORD", ""),
		DbName:     LoadEnv("DB_NAME", "url_shorter_db"),
		DbPort:     LoadEnv("DB_PORT", "5432"),
	}
}

func LoadEnv(key, replacement string) string {
	val := os.Getenv(key)

	if val == "" {
		return replacement
	}

	return val
}
