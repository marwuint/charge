package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/marwuint/charge/service/user_service"
)

func GetUser(g *gin.Context) {
	id := g.Param("id")
	if id == "" {
		g.JSON(400, gin.H{"message": "id is required"})
		return
	}

	user, err := user_service.User{Id: id}.Get()
	if err != nil {
		g.JSON(500, gin.H{"message": err.Error()})
		return
	}
	if user == nil {
		g.JSON(404, gin.H{"message": "user not found"})
		return
	}
	g.JSON(200, user)
}

func GetUsers(g *gin.Context) {

	users, err := user_service.User{}.GetAll()

	if err != nil {
		println(err.Error())
		g.JSON(500, gin.H{"error": err.Error()})
		return
	}

	g.JSON(200, gin.H{"users": users})
	return
}

type createUserBody struct {
	Name string `json:"name" binding:"required"`
}

// Create
// receives a user in a body, calls a service to create it
func AddUser(g *gin.Context) {
	var body createUserBody
	if err := g.Bind(&body); err != nil {
		g.JSON(400, gin.H{"error": err.Error()})
		return
	}

	userId, err := user_service.User{
		Name: body.Name,
	}.Add()
	if err != nil {
		g.JSON(500, gin.H{"error": err.Error()})
		return
	}

	g.JSON(201, gin.H{"id": userId})
}

type UpdateUserBody struct {
	Name string `json:"name" binding:"required"`
}

func UpdateUser(g *gin.Context) {
	var body UpdateUserBody
	var id = g.Param("id")
	if id == "" {
		g.JSON(400, gin.H{"error": "id is required"})
		return
	} else if err := g.BindJSON(&body); err != nil {
		g.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := user_service.User{
		Id:   id,
		Name: body.Name,
	}.Edit()

	if err != nil {
		g.JSON(500, gin.H{"error": err.Error()})
		return
	}

	g.JSON(200, gin.H{"id": id})
}

func DeleteUser(g *gin.Context) {
	id := g.Param("id")
	if id == "" {
		g.JSON(400, gin.H{"error": "id is required"})
		return
	}

	err := user_service.User{Id: id}.Delete()

	if err != nil {
		g.JSON(500, gin.H{"error": err.Error()})
		return
	}
	g.JSON(204, gin.H{})
}
