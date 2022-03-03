package charger_service

import (
	"github.com/marwuint/charge/model"
	"strconv"
)

type Charger struct {
	Id         string `json:"id" binding:"required,max=20"`
	Connectors []model.Connector
}

func (c Charger) Add() (string, error) {
	newCharger := map[string]interface{}{
		"id":         c.Id,
		"connectors": []model.Connector{},
	}
	return model.CreateCharger(newCharger)
}

func (c Charger) AddConnector() (*model.Charger, int, error) {
	return model.AddConnector(c.Id)
}

func (c Charger) Get() (*model.Charger, error) {
	charger, err := model.GetCharger(c.Id)
	if err != nil {
		return nil, err
	}
	return charger, nil
}

func (c Charger) GetAll() ([]*model.Charger, error) {
	chargers, err := model.GetChargers()
	if err != nil {
		return nil, err
	}
	return chargers, nil
}

func (c Charger) GetConnector(connectorId string) (*model.Connector, error) {
	var connectorIdNum int
	var err error
	if connectorIdNum, err = strconv.Atoi(connectorId); err != nil {
		return nil, err
	}
	connector, err := model.GetConnector(c.Id, connectorIdNum)
	if err != nil {
		return nil, err
	}
	return connector, nil
}

func (c Charger) Delete() error {
	return model.DeleteCharger(c.Id)
}

func (c Charger) DeleteConnector(connector string) error {
	if connectorId, err := strconv.Atoi(connector); err != nil {
		return err
	} else {
		return model.DeleteConnector(c.Id, connectorId)
	}
}
