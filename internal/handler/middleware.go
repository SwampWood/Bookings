package handler

import (
	"fmt"
	"log"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	authorizationHeader = "Authorization"
	idCtx               = "userId"
)

func (h *Handler) authValidate(ctx *gin.Context) {
	header := ctx.GetHeader(authorizationHeader)
	if header == "" {
		ctx.AbortWithStatusJSON(401, gin.H{
			"error": gin.H{
				"code":    "UNAUTHORIZED",
				"message": "empty auth header",
			},
		})
		return
	}

	headerParts := strings.Split(header, " ")
	if len(headerParts) != 2 {
		ctx.AbortWithStatusJSON(401, gin.H{
			"error": gin.H{
				"code":    "UNAUTHORIZED",
				"message": "invalid auth header",
			},
		})
		return
	}

	userId, role, err := h.services.Authorization.ParseToken(headerParts[1])
	if err != nil {
		ctx.AbortWithStatusJSON(401, gin.H{
			"error": gin.H{
				"code":    "UNAUTHORIZED",
				"message": err.Error(),
			},
		})
		return
	}

	ctx.Set("user_id", userId)
	ctx.Set("role", role)
}

func (h *Handler) requireRole(roleRequired string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		role, ok := ctx.Get("role")
		log.Println("Role given: ")
		if !ok || role != roleRequired {
			ctx.AbortWithStatusJSON(403, gin.H{
				"error": gin.H{
					"code":    "FORBIDDEN",
					"message": fmt.Sprintf("%s role required", roleRequired),
				},
			})
			return
		}
	}
}
