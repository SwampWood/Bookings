package models

import "time"

type Room struct {
	Id          string    `json:"id" db:"id"`
	Name        string    `json:"name" binding:"required" db:"name"`
	Description string    `json:"description,omitempty" db:"description"`
	Capacity    int       `json:"capacity,omitempty" db:"capacity"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
}

type Schedule struct {
	Id         string    `json:"id" db:"id"`
	RoomId     string    `json:"room_id" db:"room_id"`
	DaysOfWeek []int     `json:"daysOfWeek" binding:"required" db:"days_of_week"`
	StartTime  string    `json:"startTime" binding:"required" db:"start_time"`
	EndTime    string    `json:"endTime" binding:"required" db:"end_time"`
	CreatedAt  time.Time `json:"createdAt" db:"created_at"`
}

type Slot struct {
	Id        string    `json:"id" db:"id"`
	RoomId    string    `json:"room_id" db:"room_id"`
	StartTime time.Time `json:"startTime" db:"start_time"`
	EndTime   time.Time `json:"endTime" db:"end_time"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}
