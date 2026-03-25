package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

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

	log.Println("Booker started")
	go func() {
		if err := srvr.Run(config.ServerPort, handlers.InitRoutes()); err != nil {
			log.Fatalf("Error occurred while running server: %s", err.Error())
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	log.Println("Booker finished")

	if err := srvr.Shutdown(context.Background()); err != nil {
		log.Printf("\033[31mError occurred on server shutdown: %s\033[0m", err.Error())
	}

	if err := db.Close(); err != nil {
		log.Printf("\033[31mError occurred on db close: %s\033[0m", err.Error())
	}
}
