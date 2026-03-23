package service

import "github.com/avito-internships/test-backend-1-SwampWood/internal/repository"

type Authorization interface {
	GenerateToken(userId string) (string, error)
}

type Room interface {
}

type Schedule interface {
}

type Slot interface {
}

type Booking interface {
}

type Service struct {
	Auth Authorization
	Room
	Schedule
	Slot
	Booking
}

func NewService(repo *repository.Repository, jwtSecret string) *Service {
	return &Service{Auth: NewAuthService(jwtSecret)}
}
