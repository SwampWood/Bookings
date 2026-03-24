package repository

import "errors"

var (
	ErrRoomNotFound    = errors.New("room not found")
	ErrScheduleExists  = errors.New("shedule for this room already exists")
	ErrSlotNotFound    = errors.New("slot not found")
	ErrSlotExpired     = errors.New("slot time is already unavailable")
	ErrSlotBooked      = errors.New("slot already booked")
	ErrBookingNotFound = errors.New("booking not found")
	ErrForbidden       = errors.New("cannot cancel another user's booking")
)
