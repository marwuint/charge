package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/marwuint/charge/internal/models"
	"github.com/marwuint/charge/internal/models/responses"
	"github.com/marwuint/charge/internal/service/charger_service"
	"go.mongodb.org/mongo-driver/mongo"
)

type ChargerController interface {
	GetCharger(*gin.Context)
	GetChargers(*gin.Context)
	GetConnector(*gin.Context)
	AddCharger(*gin.Context)
	AddConnector(*gin.Context)
	RemoveCharger(*gin.Context)
	RemoveConnector(*gin.Context)
}

type chargerController struct {
	chargerService charger_service.ChargerService
}

func NewChargerController(s charger_service.ChargerService) ChargerController {
	return chargerController{
		chargerService: s,
	}
}

func (c chargerController) GetCharger(g *gin.Context) {
	id := g.Param("id")
	charger, err := c.chargerService.Get(id)

	switch err {
	case nil:
		g.JSON(200, charger)
	case mongo.ErrNoDocuments:
		g.JSON(responses.NOT_FOUND, gin.H{"message": responses.NOT_FOUND_MSG})
	default:
		g.JSON(responses.SERVER_ERROR, gin.H{"message": err.Error()})
	}
}

func (c chargerController) GetChargers(g *gin.Context) {
	chargers, err := c.chargerService.GetAll()
	if err != nil {
		g.JSON(responses.SERVER_ERROR, gin.H{"message": err.Error()})
		return
	}
	g.JSON(200, chargers)
}

func (c chargerController) GetConnector(g *gin.Context) {
	chargerId := g.Param("id")
	connectorId := g.Param("connector")
	connector, err := c.chargerService.GetConnector(chargerId, connectorId)

	switch err {
	case nil:
		g.JSON(200, connector)
	case mongo.ErrNoDocuments:
		g.JSON(responses.NOT_FOUND, gin.H{"message": responses.NOT_FOUND_MSG})
	default:
		g.JSON(responses.SERVER_ERROR, err)
	}
}

func (c chargerController) AddCharger(g *gin.Context) {
	charger := models.Charger{}
	err := g.ShouldBind(&charger)
	if err != nil {
		g.JSON(400, gin.H{"message": err.Error()})
		return
	}
	_, err = c.chargerService.Add(&charger)
	switch {
	case err == nil:
		g.JSON(201, charger)
	case mongo.IsDuplicateKeyError(err):
		g.JSON(responses.ALREADY_EXISTS, gin.H{"message": responses.ALREADY_EXISTS_MSG})
	default:
		g.JSON(responses.SERVER_ERROR, gin.H{"message": err.Error()})
	}
}

func (c chargerController) AddConnector(g *gin.Context) {
	id := g.Param("id")
	if len(id) > 20 {
		g.JSON(400, gin.H{"message": "id is too long"})
		return
	}
	charger, connectorId, err := c.chargerService.AddConnector(id)
	switch err {
	case nil:
		g.JSON(200, gin.H{
			"charger":     charger,
			"connectorId": connectorId,
		})
	case mongo.ErrNoDocuments:
		g.JSON(responses.NOT_FOUND, gin.H{"message": responses.NOT_FOUND_MSG})
	default:
		g.JSON(responses.SERVER_ERROR, gin.H{"message": err.Error()})
	}
}

func (c chargerController) RemoveCharger(g *gin.Context) {
	id := g.Param("id")
	err := c.chargerService.Delete(id)
	if err != nil {
		g.JSON(400, gin.H{"message": err.Error()})
		return
	}
	g.JSON(200, gin.H{"message": "ok"})
}

func (c chargerController) RemoveConnector(g *gin.Context) {
	chargerId := g.Param("id")
	connectorId := g.Param("connector")
	err := c.chargerService.DeleteConnector(chargerId, connectorId)
	if err != nil {
		g.JSON(400, gin.H{"message": err.Error()})
		return
	}
	g.JSON(200, gin.H{"message": "ok"})
}
