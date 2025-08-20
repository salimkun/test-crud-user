package config

import (
	"log"

	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBURL       string
	RedisAddr   string
	RabbitMQURL string
	AppPort     string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	cfg := &Config{
		DBURL:       os.Getenv("DB_URL"),
		RedisAddr:   os.Getenv("REDIS_ADDR"),
		RabbitMQURL: os.Getenv("RABBITMQ_URL"),
		AppPort:     os.Getenv("APP_PORT"),
	}
	log.Printf("Loaded DB_URL: %s", cfg.DBURL)
	return cfg
}
