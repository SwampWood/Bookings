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
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
		log.Println("Убрать дефолтное значение перед сдачей")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://booker:password123@localhost:5432/booker_db?sslmode=disable"
		log.Println("Убрать дефолтное значение перед сдачей")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "your-secret-key2"
		log.Println("Убрать дефолтное значение перед сдачей")
	}

	return Config{
		ServerPort:  port,
		DatabaseURL: dbURL,
		JWTSecret:   jwtSecret,
	}
}
