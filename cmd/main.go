package main

import (
	"log"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/handler"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/server"
)

func main() {
	handlers := new(handler.Handler)
	srvr := new(server.Server)
	if err := srvr.Run("8080", handlers.InitRoutes()); err != nil {
		log.Fatalf("Error occurred while running server: %s", err.Error())
	}
}
