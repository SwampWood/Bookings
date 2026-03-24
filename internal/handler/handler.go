package handler

import (
	"github.com/avito-internships/test-backend-1-SwampWood/internal/service"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	services *service.Service
}

func NewHandler(services *service.Service) *Handler {
	return &Handler{
		services: services,
	}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()

	router.POST("/dummyLogin", h.dummyLogin)

	rooms := router.Group("/rooms", h.authValidate)
	{
		rooms.GET("/list", h.getRooms)
		rooms.POST("/create", h.requireRole("admin"), h.createRoom)

		roomsWithId := rooms.Group("/:roomId")
		{
			roomsWithId.POST("/schedule/create", h.requireRole("admin"), h.createSchedule)
			roomsWithId.GET("/slots/list", h.getSlots)
		}
	}

	bookings := router.Group("/bookings", h.authValidate)
	{
		bookings.GET("/list", h.requireRole("admin"), h.getBookings)
		bookings.POST("/create", h.requireRole("user"), h.createBooking)
		bookings.GET("/my", h.requireRole("user"), h.myBookings)
		bookings.POST("/:bookingId/cancel", h.requireRole("user"), h.cancelBooking)
	}

	auth := router.Group("/", h.authValidate)
	{
		auth.GET("/ping", h.ping)
	}

	return router
}
