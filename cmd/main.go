package main

import (
	"log"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/handler"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/repository"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/server"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/service"
)

func main() {
	repo := repository.NewRepository()
	services := service.NewService(repo)
	handlers := handler.NewHandler(services)
	srvr := new(server.Server)
	if err := srvr.Run("8080", handlers.InitRoutes()); err != nil {
		log.Fatalf("Error occurred while running server: %s", err.Error())
	}
}
