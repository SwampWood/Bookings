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
		log.Println("Set default port")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://booker:password123@localhost:5432/booker_db?sslmode=disable"
		log.Println("Set default db url")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "your-secret-key2"
		log.Println("Set default jwt secret")
	}

	return Config{
		ServerPort:  port,
		DatabaseURL: dbURL,
		JWTSecret:   jwtSecret,
	}
}
