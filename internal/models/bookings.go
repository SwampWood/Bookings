package models

import "time"

type Booking struct {
	Id        string    `json:"id" db:"id"`
	SlotId    string    `json:"slotId" db:"slot_id" binding:"required"`
	UserId    string    `json:"userId" db:"user_id"`
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}
