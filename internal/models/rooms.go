package models

import "time"

type Room struct {
	Id          int       `json:"id" db:"id"`
	Name        string    `json:"name" binding:"required" db:"name"`
	Description string    `json:"description,omitempty" db:"description"`
	Capacity    int       `json:"capacity,omitempty" db:"capacity"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
}
