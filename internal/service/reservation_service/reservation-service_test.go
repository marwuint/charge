package reservation_service

import (
	_ "github.com/marwuint/charge/internal/db"
	"github.com/marwuint/charge/internal/models"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestReservation_Add(t *testing.T) {
	assert := assert.New(t)
	id, _ := models.CreateUser(map[string]interface{}{
		"name": "reservation_add",
	})
	models.CreateCharger(map[string]interface{}{
		"id":         "res_add_ch",
		"connectors": []models.Connector{},
	})
	_, connectorId, _ := models.AddConnector("res_add_ch")
	newReservation := Reservation{
		UserId:      id,
		ChargerId:   "res_add_ch",
		ConnectorId: connectorId,
	}
	err := newReservation.Add()
	assert.NoError(err)

	err = newReservation.Add() // check if connector already reserved
	assert.Error(err)
}

func TestReservation_GetAll(t *testing.T) {
	assert := assert.New(t)
	id, _ := models.CreateUser(map[string]interface{}{
		"name": "reservation_get_all",
	})
	models.CreateCharger(map[string]interface{}{
		"id":         "res_get_all_ch",
		"connectors": []models.Connector{},
	})
	_, connectorId, _ := models.AddConnector("res_get_all_ch")
	Reservation{
		UserId:      id,
		ChargerId:   "res_get_all_ch",
		ConnectorId: connectorId,
	}.Add()
	reservations, err := Reservation{}.GetAll()
	assert.NoError(err)
	assert.GreaterOrEqual(len(reservations), 1)
}
