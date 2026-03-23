package main

import (
	"log"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/config"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/handler"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/repository"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/server"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/service"
)

func main() {
	config := config.LoadConfig()

	db, err := repository.NewPostgressDB(config)
	if err != nil {
		log.Fatalf("Failed to initialize db: %s", err.Error())
	}

	repo := repository.NewRepository(db)
	services := service.NewService(repo, config.JWTSecret)
	handlers := handler.NewHandler(services)
	srvr := new(server.Server)
	if err := srvr.Run(config.ServerPort, handlers.InitRoutes()); err != nil {
		log.Fatalf("Error occurred while running server: %s", err.Error())
	}
}
