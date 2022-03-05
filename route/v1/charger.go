package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/marwuint/charge/service/charger_service"
	"github.com/marwuint/charge/shared/e"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetCharger(g *gin.Context) {
	id := g.Param("id")
	charger, err := charger_service.Charger{Id: id}.Get()
	if err != nil {
		if err == mongo.ErrNoDocuments {
			g.JSON(e.NOT_FOUND, gin.H{"message": e.NOT_FOUND_MSG})
			return
		}
		g.JSON(500, err)
		return
	}
	g.JSON(200, charger)
}

func GetChargers(g *gin.Context) {
	chargers, err := charger_service.Charger{}.GetAll()
	if err != nil {
		g.JSON(500, gin.H{"message": err.Error()})
		return
	}
	g.JSON(200, chargers)
}

func GetConnector(g *gin.Context) {
	id := g.Param("id")
	cId := g.Param("connector")
	connector, err := charger_service.Charger{Id: id}.GetConnector(cId)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			g.JSON(e.NOT_FOUND, gin.H{"message": e.NOT_FOUND_MSG})
			return
		}
		g.JSON(500, gin.H{"message": err.Error()})
		return
	}
	g.JSON(200, connector)
}

func AddCharger(g *gin.Context) {
	charger := charger_service.Charger{}
	err := g.ShouldBind(&charger)
	if err != nil {
		g.JSON(400, gin.H{"message": err.Error()})
		return
	}
	_, err = charger.Add()
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			g.JSON(e.ALREADY_EXISTS, gin.H{"message": e.ALREADY_EXISTS_MSG})
			return
		}
		g.JSON(500, gin.H{"message": err.Error()})
		return
	}
	g.JSON(200, charger)
}

func AddConnector(g *gin.Context) {
	id := g.Param("id")
	if len(id) > 20 {
		g.JSON(400, gin.H{"message": "id is too long"})
		return
	}
	charger, connectorId, err := charger_service.Charger{Id: id}.AddConnector()
	if err != nil {
		if err == mongo.ErrNoDocuments {
			g.JSON(e.NOT_FOUND, gin.H{"message": e.NOT_FOUND_MSG})
			return
		}
		g.JSON(500, gin.H{"message": err.Error()})
		return
	}
	g.JSON(200, gin.H{
		"charger":     charger,
		"connectorId": connectorId,
	})
}

func RemoveCharger(g *gin.Context) {
	id := g.Param("id")
	err := charger_service.Charger{Id: id}.Delete()
	if err != nil {
		g.JSON(500, gin.H{"message": err.Error()})
		return
	}
	g.JSON(200, gin.H{"message": "ok"})
}

func RemoveConnector(g *gin.Context) {
	id := g.Param("id")
	cId := g.Param("connector")
	err := charger_service.Charger{Id: id}.DeleteConnector(cId)
	if err != nil {
		g.JSON(500, gin.H{"message": err.Error()})
		return
	}
	g.JSON(200, gin.H{"message": "ok"})
}
