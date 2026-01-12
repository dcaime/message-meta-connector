package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                string
	AppEnv              string
	WhatsAppAPIURL      string
	WhatsAppPhoneNumber string
	WhatsAppAccessToken string
}

func LoadConfig() *Config {
	// Cargar .env en desarrollo
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	return &Config{
		Port:                getEnv("PORT", ""),
		AppEnv:              getEnv("APP_ENV", "development"),
		WhatsAppAPIURL:      getEnv("API_BASE_URL", ""),
		WhatsAppPhoneNumber: getEnv("WHATSAPP_PHONE_NUMBER_ID", ""),
		WhatsAppAccessToken: getEnv("API_KEY", ""),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
