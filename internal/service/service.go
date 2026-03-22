package service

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

func NewService() *Service {
	return &Service{}
}
