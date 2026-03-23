package service

import (
	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/repository"
)

type RoomsService struct {
	repo repository.Room
}

func NewRoomsService(repo repository.Room) *RoomsService {
	return &RoomsService{repo: repo}
}

func (service *RoomsService) CreateRoom(room models.Room) (int, error) {
	return service.repo.Create(room)
}
