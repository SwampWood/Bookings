package repository

import "errors"

var (
	ErrRoomNotFound   = errors.New("room not found")
	ErrScheduleExists = errors.New("shedule for this room already exists")
)
