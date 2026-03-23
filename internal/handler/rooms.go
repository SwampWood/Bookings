package handler

import (
	"errors"
	"fmt"
	"log"
	"regexp"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/service"
	"github.com/gin-gonic/gin"
)

type getRoomsResponse struct {
	Data []models.Room
}

func (h *Handler) getRooms(ctx *gin.Context) {
	rooms, err := h.services.Room.GetRooms()
	if err != nil {
		ctx.JSON(500, gin.H{
			"error": gin.H{
				"code":    "INTERNAL_ERROR",
				"message": fmt.Sprintf("internal server error: %s", err.Error()),
			},
		})
		return
	}

	ctx.JSON(200, getRoomsResponse{
		Data: rooms,
	})
}

func (h *Handler) createRoom(ctx *gin.Context) {
	var input models.Room
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(400, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "invalid request body",
			},
		})
		return
	}

	id, err := h.services.Room.CreateRoom(input)
	if err != nil {
		ctx.JSON(500, gin.H{
			"error": gin.H{
				"code":    "INTERNAL_ERROR",
				"message": fmt.Sprintf("internal server error: %s", err.Error()),
			},
		})
		return
	}

	ctx.JSON(200, gin.H{
		"room_id": id,
	})
}

func (h *Handler) createSchedule(ctx *gin.Context) {
	roomId := ctx.Param("roomId")
	if roomId == "" {
		ctx.JSON(400, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "roomId is required",
			},
		})
		return
	}

	var input models.Schedule
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(400, gin.H{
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

	log.Printf("Creating schedule for room: %s", roomId)
	schedule, err := h.services.Schedule.CreateSchedule(roomId, input)
	if err != nil {
		if errors.Is(err, service.ErrRoomNotFound) {
			ctx.JSON(404, gin.H{
				"error": gin.H{
					"code":    "ROOM_NOT_FOUND",
					"message": "room not found",
				},
			})
		} else if errors.Is(err, service.ErrScheduleExists) {
			ctx.JSON(409, gin.H{
				"error": gin.H{
					"code":    "SCHEDULE_EXISTS",
					"message": "schedule for this room already exists and cannot be changed",
				},
			})
		} else {
			ctx.JSON(500, gin.H{
				"error": gin.H{
					"code":    "INTERNAL_ERROR",
					"message": fmt.Sprintf("internal server error: %s", err.Error()),
				},
			})
		}
		return
	}

	ctx.JSON(201, gin.H{
		"schedule": schedule,
	})
}

func validateSchedule(input models.Schedule, ctx *gin.Context) error {
	// days validation
	seen := make(map[int]bool)
	for _, day := range input.DaysOfWeek {
		if day < 1 || day > 7 || seen[day] {
			ctx.JSON(400, gin.H{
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
		ctx.JSON(400, gin.H{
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
	matched, _ := regexp.MatchString(`^([01][0-9]|2[0-3]):[0-5][0-9]$`, time)
	return matched
}

func (h *Handler) getSlots(ctx *gin.Context) {

}
