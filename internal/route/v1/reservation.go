package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/marwuint/charge/internal/models"
	"github.com/marwuint/charge/internal/models/responses"
	"github.com/marwuint/charge/internal/service/reservation_service"
	"go.mongodb.org/mongo-driver/mongo"
)

type ReservationController interface {
	GetReservations(*gin.Context)
	GetUsersReservations(*gin.Context)
	AddReservation(*gin.Context)
	CancelReservation(*gin.Context)
}

type reservationController struct {
	reservationService reservation_service.ReservationService
}

func NewReservationController(reservationService reservation_service.ReservationService) ReservationController {
	return &reservationController{
		reservationService: reservationService,
	}
}

func (r reservationController) GetReservations(c *gin.Context) {
	reservations, err := r.reservationService.GetAll()
	if err != nil {
		c.JSON(responses.SERVER_ERROR, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"reservations": reservations})
}

func (r reservationController) GetUsersReservations(c *gin.Context) {
	userId := c.Param("userId")
	reservations, err := r.reservationService.GetByUserId(userId)
	if err != nil {
		c.JSON(responses.SERVER_ERROR, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"reservations": reservations})
}

func (r reservationController) AddReservation(c *gin.Context) {
	var reservation models.Reservation
	if err := c.BindJSON(&reservation); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := r.reservationService.Add(&reservation)
	switch {
	case err == nil:
		c.JSON(200, gin.H{"reservation": reservation})
	case err.Error() == "already reserved":
		c.JSON(responses.ALREADY_RESERVED, gin.H{"error": responses.ALREADY_RESERVED_MSG})
	case err == mongo.ErrNoDocuments:
		c.JSON(responses.CONNECTOR_NOT_FOUND, gin.H{"error": responses.CONNECTOR_NOT_FOUND_MSG})
	default:
		c.JSON(responses.SERVER_ERROR, gin.H{"error": err.Error()})

	}
}

func (r reservationController) CancelReservation(c *gin.Context) {
	reservationId := c.Param("id")
	err := r.reservationService.Cancel(reservationId)
	switch err {
	case nil:
		c.JSON(200, gin.H{"reservation": "reservation cancelled"})
	case mongo.ErrNoDocuments:
		c.JSON(responses.NOT_FOUND, gin.H{"error": responses.NOT_FOUND_MSG})
	default:
		c.JSON(responses.SERVER_ERROR, gin.H{"error": err.Error()})
	}
}
