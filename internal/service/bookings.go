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

func (service *BookingService) GetBookings(pagination models.Pagination) ([]models.Booking, error) {
	return service.repo.GetBookingsPaginated(pagination)
}

func (service *BookingService) GetBookingsCount() (int, error) {
	return service.repo.GetBookingsCount()
}

func (service *BookingService) CreateBooking(booking models.Booking) (models.Booking, error) {
	tx, err := service.repo.BeginTx()
	if err != nil {
		return models.Booking{}, err
	}
	defer func() {
		if tx != nil {
			tx.Rollback()
		}
	}()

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

	if err := tx.Commit(); err != nil {
		return models.Booking{}, err
	}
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
