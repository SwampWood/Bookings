package config

import (
	"log"
	"os"
)

type Config struct {
	ServerPort  string
	DatabaseURL string
	JWTSecret   string
}

func LoadConfig() Config {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://booker:password123@localhost:5432/booker_db?sslmode=disable"
		log.Println("Убрать дефолтное значение перед сдачей")
	}

	return Config{
		ServerPort:  os.Getenv("SERVER_PORT"),
		DatabaseURL: dbURL,
		JWTSecret:   os.Getenv("JWT_SECRET"),
	}
}
