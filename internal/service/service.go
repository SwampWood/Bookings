package service

import (
	"time"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/repository"
)

type Authorization interface {
	GenerateToken(role string) (string, error)
	ParseToken(token string) (string, string, error)
}

type Room interface {
	CreateRoom(room models.Room) (models.Room, error)
	GetRooms() ([]models.Room, error)
}

type Schedule interface {
	CreateSchedule(string, models.Schedule) (models.Schedule, error)
}

type Slot interface {
	GetSlots(string, time.Time) ([]models.Slot, error)
}

type Booking interface {
	CreateBooking(models.Booking) (models.Booking, error)
	GetBookingsCount() (int, error)
	GetBookings(models.Pagination) ([]models.Booking, error)
	GetBookingsByUser(string) ([]models.Booking, error)
	CancelBooking(string, string) (models.Booking, error)
}

type Service struct {
	Authorization
	Room
	Schedule
	Slot
	Booking
}

func NewService(repo *repository.Repository, jwtSecret string) *Service {
	return &Service{
		Authorization: NewAuthService(jwtSecret),
		Room:          NewRoomsService(repo),
		Schedule:      NewScheduleService(repo),
		Slot:          NewSlotService(repo),
		Booking:       NewBookingService(repo),
	}
}
