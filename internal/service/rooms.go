package service

import (
	"time"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/repository"
)

type RoomsService struct {
	repo repository.Room
}

func NewRoomsService(repo repository.Room) *RoomsService {
	return &RoomsService{repo: repo}
}

func (service *RoomsService) CreateRoom(room models.Room) (models.Room, error) {
	return service.repo.Create(room)
}

func (service *RoomsService) GetRooms() ([]models.Room, error) {
	return service.repo.GetAllRooms()
}

type ScheduleService struct {
	repo repository.Schedule
}

func NewScheduleService(repo repository.Schedule) *ScheduleService {
	return &ScheduleService{repo: repo}
}

func (service *ScheduleService) CreateSchedule(roomId string, schedule models.Schedule) (models.Schedule, error) {
	return service.repo.CreateSchedule(roomId, schedule)
}

type SlotService struct {
	repo repository.Slot
}

func NewSlotService(repo repository.Slot) *SlotService {
	return &SlotService{repo: repo}
}

func (service *SlotService) GetSlots(roomId string, date time.Time) ([]models.Slot, error) {
	return service.repo.GetAllSlots(roomId, date)
}
