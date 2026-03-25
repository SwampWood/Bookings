package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/avito-internships/test-backend-1-SwampWood/internal/models"
	"github.com/avito-internships/test-backend-1-SwampWood/internal/repository"
	"github.com/gin-gonic/gin"
)

const (
	defaultPage = 1
	maxSize     = 100
	defaultSize = 20
)

func (h *Handler) getBookings(ctx *gin.Context) {
	pagination, ok := h.formPagination(ctx)
	if !ok {
		return
	}

	bookings, err := h.services.Booking.GetBookings(pagination)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"code":    "INTERNAL_ERROR",
				"message": fmt.Sprintf("internal server error: %s", err.Error()),
			},
		})
		return
	}

	if bookings == nil {
		bookings = make([]models.Booking, 0)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"bookings":   bookings,
		"pagination": pagination,
	})
}

func (h *Handler) formPagination(ctx *gin.Context) (models.Pagination, bool) {
	var page, pageSize int
	var err error

	pageStr := ctx.Query("page")
	if pageStr == "" {
		page = defaultPage
	} else {
		page, err = strconv.Atoi(pageStr)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": gin.H{
					"code":    "INVALID_REQUEST",
					"message": "page param is malformed",
				},
			})
			return models.Pagination{}, false
		}
	}

	sizeStr := ctx.Query("pageSize")
	if sizeStr == "" {
		pageSize = defaultSize
	} else {
		pageSize, err = strconv.Atoi(sizeStr)
		if err != nil || pageSize > maxSize {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": gin.H{
					"code":    "INVALID_REQUEST",
					"message": "pageSize param is malformed",
				},
			})
			return models.Pagination{}, false
		}
	}

	totalBookings, err := h.services.Booking.GetBookingsCount()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"code":    "INTERNAL_ERROR",
				"message": fmt.Sprintf("internal server error: %s", err.Error()),
			},
		})
		return models.Pagination{}, false
	}

	return models.Pagination{
		Page:     page,
		PageSize: pageSize,
		Total:    totalBookings,
	}, true
}

func (h *Handler) createBooking(ctx *gin.Context) {
	userIdRaw, _ := ctx.Get("user_id")
	var input models.Booking
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "invalid request body",
			},
		})
		return
	}
	input.UserId = userIdRaw.(string)

	booking, err := h.services.Booking.CreateBooking(input)
	if err != nil {
		if errors.Is(err, repository.ErrSlotNotFound) || errors.Is(err, repository.ErrSlotExpired) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": gin.H{
					"code":    "SLOT_NOT_FOUND",
					"message": "slot not found",
				},
			})
		} else if errors.Is(err, repository.ErrSlotBooked) {
			ctx.JSON(http.StatusConflict, gin.H{
				"error": gin.H{
					"code":    "SLOT_ALREADY_BOOKED",
					"message": "booking for this slot already exists and isn't cancelled",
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
		"booking": booking,
	})
}

func (h *Handler) myBookings(ctx *gin.Context) {
	userIdRaw, _ := ctx.Get("user_id")
	userId := userIdRaw.(string)
	bookings, err := h.services.Booking.GetBookingsByUser(userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"code":    "INTERNAL_ERROR",
				"message": fmt.Sprintf("internal server error: %s", err.Error()),
			},
		})
		return
	}

	if bookings == nil {
		bookings = make([]models.Booking, 0)
	}
	ctx.JSON(http.StatusOK, gin.H{
		"bookings": bookings,
	})
}

func (h *Handler) cancelBooking(ctx *gin.Context) {
	userIdRaw, _ := ctx.Get("user_id")
	userId := userIdRaw.(string)
	bookingId := ctx.Param("bookingId")
	booking, err := h.services.Booking.CancelBooking(bookingId, userId)
	if err != nil {
		if errors.Is(err, repository.ErrForbidden) {
			ctx.JSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "FORBIDDEN",
					"message": err.Error(),
				},
			})
		} else if errors.Is(err, repository.ErrBookingNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": gin.H{
					"code":    "BOOKING_NOT_FOUND",
					"message": "booking not found",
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

	ctx.JSON(http.StatusOK, gin.H{
		"booking": booking,
	})
}
