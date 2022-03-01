package route

import (
	"github.com/gin-gonic/gin"
	"github.com/marwuint/charge/route/v1"
)

// gin router
var router *gin.Engine

func init() {
	router = gin.Default()

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "FOOB",
		})
	})

	apiv1 := router.Group("/api/v1")
	{
		user := apiv1.Group("/user")
		{
			user.POST("/", v1.AddUser)
			user.GET("/", v1.GetUsers)
			user.GET("/:id", v1.GetUser)
			user.PUT("/:id", v1.UpdateUser)
			user.DELETE("/:id", v1.DeleteUser)
		}
		charger := apiv1.Group("/charger")
		{
			charger.POST("/", v1.AddCharger)
			charger.POST("/:id", v1.AddConnector)
			charger.GET("/", v1.GetChargers)
			charger.GET("/:id", v1.GetCharger)
			charger.GET("/:id/:connector", v1.GetConnector)
			charger.DELETE("/:id", v1.RemoveCharger)
			charger.DELETE("/:id/:connector", v1.RemoveConnector)
		}
		reservation := apiv1.Group("/reservation")
		{
			reservation.POST("/", v1.AddReservation)
			reservation.GET("/", v1.GetReservations)
			reservation.GET("/:userId", v1.GetUsersReservations)
			reservation.DELETE("/:id", v1.CancelReservation)
		}
	}
}

func GetRouter() *gin.Engine {
	return router
}
