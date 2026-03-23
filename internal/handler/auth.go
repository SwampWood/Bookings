package handler

import (
	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/gin-gonic/gin"
)

func (h *Handler) dummyLogin(ctx *gin.Context) {
	var input models.DummyLoginRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(400, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "invalid request body",
			},
		})
		return
	}

	if input.Role != "admin" && input.Role != "user" {
		ctx.JSON(400, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "invalid request body",
			},
		})
		return
	}

	token, err := h.services.Authorization.GenerateToken(input.Role)
	if err != nil {
		ctx.JSON(500, gin.H{
			"error": gin.H{
				"code":    "INTERNAL_ERROR",
				"message": "internal server error",
			},
		})
		return
	}

	ctx.JSON(200, gin.H{
		"token": token,
	})
}

func (h *Handler) ping(ctx *gin.Context) {
	userID, _ := ctx.Get("user_id")
	role, _ := ctx.Get("role")

	ctx.JSON(200, gin.H{
		"message": "pong",
		"user_id": userID,
		"role":    role,
	})
}
