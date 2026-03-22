package repository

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

func NewRepository() *Repository {
	return &Repository{}
}
