package repository

import (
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
	Create(models.Room) (string, error)
	GetAll() ([]models.Room, error)
}

type Schedule interface {
	CreateSchedule(string, models.Schedule) (models.Schedule, error)
}

type Slot interface {
}

type Booking interface {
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
	}
}
