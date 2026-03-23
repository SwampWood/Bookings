package repository

import "github.com/jmoiron/sqlx"

type Room interface {
}

type Schedule interface {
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
	return &Repository{}
}
