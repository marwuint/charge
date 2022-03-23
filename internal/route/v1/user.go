package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/marwuint/charge/internal/models"
	"github.com/marwuint/charge/internal/models/responses"
	"github.com/marwuint/charge/internal/service/user_service"
)

type UserController interface {
	GetUser(*gin.Context)
	GetUsers(*gin.Context)
	AddUser(*gin.Context)
	UpdateUser(*gin.Context)
	DeleteUser(*gin.Context)
}

type userController struct {
	userService user_service.UserService
}

func NewUserController(userService user_service.UserService) UserController {
	return &userController{
		userService: userService,
	}
}

func (u userController) GetUser(g *gin.Context) {
	userId := g.Param("id")

	user, err := u.userService.Get(userId)
	if err != nil {
		g.JSON(responses.SERVER_ERROR, gin.H{"message": err.Error()})
		return
	}
	if user == nil {
		g.JSON(responses.NOT_FOUND, gin.H{"message": responses.NOT_FOUND_MSG})
		return
	}
	g.JSON(200, user)
}

func (u userController) GetUsers(g *gin.Context) {
	users, err := u.userService.GetAll()

	if err != nil {
		g.JSON(responses.SERVER_ERROR, gin.H{"error": err.Error()})
		return
	}

	g.JSON(200, gin.H{"users": users})
	return
}

func (u userController) AddUser(g *gin.Context) {
	var body models.User
	if err := g.ShouldBind(&body); err != nil {
		g.JSON(400, gin.H{"error": err.Error()})
		return
	}
	userId, err := u.userService.Add(&body)

	if err != nil {
		g.JSON(responses.SERVER_ERROR, gin.H{"error": err.Error()})
		return
	}

	g.JSON(201, gin.H{"id": userId})
}

type UpdateUserBody struct {
	Name string `json:"name" binding:"required"`
}

func (u userController) UpdateUser(g *gin.Context) {
	var body UpdateUserBody
	var id = g.Param("id")
	if err := g.BindJSON(&body); err != nil {
		g.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := u.userService.Edit(id, body.Name)

	if err != nil {
		g.JSON(responses.SERVER_ERROR, gin.H{"error": err.Error()})
		return
	}
	g.JSON(200, gin.H{"id": id})
}

func (u userController) DeleteUser(g *gin.Context) {
	id := g.Param("id")

	err := u.userService.Delete(id)

	if err != nil {
		g.JSON(responses.SERVER_ERROR, gin.H{"error": err.Error()})
		return
	}
	g.JSON(204, gin.H{})
}
