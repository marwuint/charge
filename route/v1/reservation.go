package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/marwuint/charge/service/reservation_service"
	"github.com/marwuint/charge/shared/e"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetReservations(c *gin.Context) {
	reservations, err := reservation_service.Reservation{}.GetAll()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"reservations": reservations})
}

func GetUsersReservations(c *gin.Context) {
	userId := c.Param("userId")
	reservations, err := reservation_service.Reservation{UserId: userId}.GetByUserId()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"reservations": reservations})
}

func AddReservation(c *gin.Context) {
	var reservation reservation_service.Reservation
	if err := c.ShouldBind(&reservation); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := reservation.Add(); err != nil {
		if err.Error() == "already reserved" {
			c.JSON(e.ALREADY_RESERVED, gin.H{"error": e.ALREADY_RESERVED_MSG})
		} else if err == mongo.ErrNoDocuments {
			c.JSON(e.CONNECTOR_NOT_FOUND, gin.H{"error": e.CONNECTOR_NOT_FOUND_MSG})
		} else {
			c.JSON(500, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(200, gin.H{"reservation": reservation})
}

func CancelReservation(c *gin.Context) {
	reservationId := c.Param("id")
	err := reservation_service.Reservation{Id: reservationId}.Cancel()
	if err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(e.NOT_FOUND, gin.H{"error": e.NOT_FOUND_MSG})
		}
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "reservation cancelled"})
}
