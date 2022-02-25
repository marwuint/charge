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
	}
}

func GetRouter() *gin.Engine {
	return router
}
