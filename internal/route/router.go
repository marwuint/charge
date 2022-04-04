package route

import (
	"github.com/gin-gonic/gin"
	"github.com/marwuint/charge/internal/db"
	"github.com/marwuint/charge/internal/repository"
	v12 "github.com/marwuint/charge/internal/route/v1"
	"github.com/marwuint/charge/internal/service/charger_service"
	"github.com/marwuint/charge/internal/service/reservation_service"
	"github.com/marwuint/charge/internal/service/user_service"
	"github.com/marwuint/charge/pkg/logger"
)

// gin router
var router *gin.Engine

func init() {
	db.InitDB()

	router = gin.New()
	router.Use(logger.Middleware(), gin.Recovery())
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "FOOB",
		})
	})

	userRepository := repository.NewDynamoUserRepository(db.DB)
	chargerRepository := repository.NewDynamoChargerRepository(db.DB)
	reservationRepository := repository.NewDynamoReservationRepository(db.DB)

	userService := user_service.NewUserService(userRepository)
	chargerService := charger_service.NewChargerService(chargerRepository)
	reservationService := reservation_service.NewReservationService(chargerRepository, reservationRepository)

	userController := v12.NewUserController(userService)
	chargerController := v12.NewChargerController(chargerService)
	reservationController := v12.NewReservationController(reservationService)

	apiv1 := router.Group("/api/v1")
	{
		user := apiv1.Group("/user")
		{
			user.POST("/", userController.AddUser)
			user.GET("/", userController.GetUsers)
			user.GET("/:id", userController.GetUser)
			user.PUT("/:id", userController.UpdateUser)
			user.DELETE("/:id", userController.DeleteUser)
		}
		charger := apiv1.Group("/charger")
		{
			charger.POST("/", chargerController.AddCharger)
			charger.POST("/:id", chargerController.AddConnector)
			charger.GET("/", chargerController.GetChargers)
			charger.GET("/:id", chargerController.GetCharger)
			charger.GET("/:id/:connector", chargerController.GetConnector)
			charger.DELETE("/:id", chargerController.RemoveCharger)
			charger.DELETE("/:id/:connector", chargerController.RemoveConnector)
		}
		reservation := apiv1.Group("/reservation")
		{
			reservation.POST("/", reservationController.AddReservation)
			reservation.GET("/", reservationController.GetReservations)
			reservation.GET("/:userId", reservationController.GetUsersReservations)
			reservation.DELETE("/:id", reservationController.CancelReservation)
		}
	}
}

func GetRouter() *gin.Engine {
	return router
}
