package repository

import (
	"time"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/jmoiron/sqlx"
)

const (
	tableRooms     = "rooms"
	tableSchedules = "schedules"
	tableSlots     = "slots"
	tableBookings  = "bookings"
)

type Room interface {
	Create(models.Room) (models.Room, error)
	GetAllRooms() ([]models.Room, error)
}

type Schedule interface {
	CreateSchedule(string, models.Schedule) (models.Schedule, error)
}

type Slot interface {
	GetAllSlots(string, time.Time) ([]models.Slot, error)
}

type Booking interface {
	BeginTx() (*sqlx.Tx, error)
	CheckSlotFree(*sqlx.Tx, string) error
	CreateBooking(*sqlx.Tx, models.Booking) (models.Booking, error)
	CheckBookingOwnership(*sqlx.Tx, string, string) error
	CancelBooking(*sqlx.Tx, string) (models.Booking, error)
	GetRelevantBookingsByUser(string) ([]models.Booking, error)
	GetBookingsCount() (int, error)
	GetBookingsPaginated(models.Pagination) ([]models.Booking, error)
}

type Repository struct {
	Room
	Schedule
	Slot
	Booking
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Room:     NewRoomPostgres(db),
		Schedule: NewSchedulePostgres(db),
		Slot:     NewSlotPostgres(db),
		Booking:  NewBookingPostgres(db),
	}
}
