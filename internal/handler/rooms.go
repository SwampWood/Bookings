package handler

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/repository"
	"github.com/gin-gonic/gin"
)

var (
	timeRegex      = `^([01][0-9]|2[0-3]):[0-5][0-9]$`
	exampleISO8601 = "2006-01-02"
)

type getRoomsResponse struct {
	Data []models.Room
}

func (h *Handler) getRooms(ctx *gin.Context) {
	rooms, err := h.services.Room.GetRooms()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"code":    "INTERNAL_ERROR",
				"message": fmt.Sprintf("internal server error: %s", err.Error()),
			},
		})
		return
	}

	if rooms == nil {
		rooms = make([]models.Room, 0)
	}

	ctx.JSON(http.StatusOK, getRoomsResponse{
		Data: rooms,
	})
}

func (h *Handler) createRoom(ctx *gin.Context) {
	var input models.Room
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "invalid request body",
			},
		})
		return
	}

	room, err := h.services.Room.CreateRoom(input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"code":    "INTERNAL_ERROR",
				"message": fmt.Sprintf("internal server error: %s", err.Error()),
			},
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"room": room,
	})
}

func (h *Handler) createSchedule(ctx *gin.Context) {
	roomId := ctx.Param("roomId")
	if roomId == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "roomId is required",
			},
		})
		return
	}

	var input models.Schedule
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "invalid request body",
			},
		})
		return
	}

	if err := validateSchedule(input, ctx); err != nil {
		return
	}

	schedule, err := h.services.Schedule.CreateSchedule(roomId, input)
	if err != nil {
		if errors.Is(err, repository.ErrRoomNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": gin.H{
					"code":    "ROOM_NOT_FOUND",
					"message": "room not found",
				},
			})
		} else if errors.Is(err, repository.ErrScheduleExists) {
			ctx.JSON(http.StatusConflict, gin.H{
				"error": gin.H{
					"code":    "SCHEDULE_EXISTS",
					"message": "schedule for this room already exists and cannot be changed",
				},
			})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": gin.H{
					"code":    "INTERNAL_ERROR",
					"message": fmt.Sprintf("internal server error: %s", err.Error()),
				},
			})
		}
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"schedule": schedule,
	})
}

func validateSchedule(input models.Schedule, ctx *gin.Context) error {
	// days validation
	seen := make(map[int]bool)
	for _, day := range input.DaysOfWeek {
		if day < 1 || day > 7 || seen[day] {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": gin.H{
					"code":    "INVALID_REQUEST",
					"message": "invalid days_of_week format",
				},
			})
			return errors.New("Schedule validation failed")
		}

		seen[day] = true
	}

	// time validation
	if !isValidTime(input.StartTime) || !isValidTime(input.EndTime) || input.StartTime >= input.EndTime {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "invalid time format",
			},
		})
		return errors.New("Schedule validation failed")
	}

	return nil
}

func isValidTime(time string) bool {
	matched, _ := regexp.MatchString(timeRegex, time)
	return matched
}

func (h *Handler) getSlots(ctx *gin.Context) {
	roomId := ctx.Param("roomId")
	if roomId == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "roomId is required",
			},
		})
		return
	}

	date := ctx.Query("date")
	if date == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "date is required",
			},
		})
		return
	}

	formattedDate, ok := isValidDate(date)
	if !ok {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "date must be in YYYY-MM-DD format",
			},
		})
		return
	}

	slots, err := h.services.Slot.GetSlots(roomId, formattedDate)
	if err != nil {
		if errors.Is(err, repository.ErrRoomNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": gin.H{
					"code":    "ROOM_NOT_FOUND",
					"message": "room not found",
				},
			})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": gin.H{
					"code":    "INTERNAL_ERROR",
					"message": fmt.Sprintf("internal server error: %s", err.Error()),
				},
			})
		}
		return
	}

	if slots == nil {
		slots = make([]models.Slot, 0)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"slots": slots,
	})
}

func isValidDate(date string) (time.Time, bool) {
	resultingDate, err := time.Parse(exampleISO8601, date)
	if err != nil {
		return time.Time{}, false
	}
	return resultingDate, true
}
