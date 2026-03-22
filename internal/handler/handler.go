package handler

import "github.com/gin-gonic/gin"

type Handler struct {
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()

	router.POST("/dummyLogin", h.dummyLogin)

	rooms := router.Group("/rooms")
	{
		rooms.GET("/list", h.getRooms)
		rooms.POST("/create", h.createRoom)

		roomsWithId := rooms.Group("/:roomId")
		{
			roomsWithId.POST("/schedule/create", h.createSchedule)
			roomsWithId.GET("/slots/list", h.getSlots)
		}
	}

	bookings := router.Group("/bookings")
	{
		bookings.GET("/list", h.getBookings)
		bookings.POST("/create", h.createBooking)
		bookings.GET("/my", h.myBookings)
		bookings.POST("/:bookingID/cancel", h.cancelBooking)
	}

	return router
}
