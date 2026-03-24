package service

import (
	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/repository"
)

type BookingService struct {
	repo repository.Booking
}

func NewBookingService(repo repository.Booking) *BookingService {
	return &BookingService{repo: repo}
}

func (service *BookingService) GetBookings() ([]models.Booking, error) {
	return []models.Booking{}, nil
}

func (service *BookingService) CreateBooking(booking models.Booking) (models.Booking, error) {
	tx, err := service.repo.BeginTx()
	defer tx.Rollback()
	if err != nil {
		return models.Booking{}, err
	}

	err = service.repo.CheckSlotFree(tx, booking.SlotId)
	if err != nil {
		return models.Booking{}, err
	}

	result, err := service.repo.CreateBooking(tx, booking)
	if err != nil {
		return models.Booking{}, err
	}

	tx.Commit()
	return result, nil
}

func (service *BookingService) GetBookingsByUser(userId string) ([]models.Booking, error) {
	return service.repo.GetRelevantBookingsByUser(userId)
}

func (service *BookingService) CancelBooking(bookingId, userId string) (models.Booking, error) {
	tx, err := service.repo.BeginTx()
	defer tx.Rollback()
	if err != nil {
		return models.Booking{}, err
	}

	err = service.repo.CheckBookingOwnership(tx, bookingId, userId)
	if err != nil {
		return models.Booking{}, err
	}

	result, err := service.repo.CancelBooking(tx, bookingId)
	if err != nil {
		return models.Booking{}, err
	}

	tx.Commit()
	return result, nil
}
