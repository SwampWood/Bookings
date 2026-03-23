package handler

import (
	"fmt"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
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
	if err := ctx.BindJSON(&input); err != nil {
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

}

func (h *Handler) getSlots(ctx *gin.Context) {

}
