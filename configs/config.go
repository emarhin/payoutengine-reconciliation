package configs

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort        string
	DatabaseURL    string
	RedisURL       string
	TheTellerAPI   string
}

func LoadConfig() *Config {

	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found")
	}

	return &Config{
		AppPort:      os.Getenv("APP_PORT"),
		DatabaseURL:  os.Getenv("DB_URL"),
		RedisURL:     os.Getenv("REDIS_URL"),
		TheTellerAPI: os.Getenv("THETELLER_API_KEY"),
	}
}