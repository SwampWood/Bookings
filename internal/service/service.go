package service

import "github.com/avito-internships/test-backend-1-SwampWood/internal/repository"

type Room interface {
}

type Schedule interface {
}

type Slot interface {
}

type Booking interface {
}

type Service struct {
	Room
	Schedule
	Slot
	Booking
}

func NewService(repo *repository.Repository) *Service {
	return &Service{}
}
