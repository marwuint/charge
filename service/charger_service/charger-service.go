package charger_service

import (
	"github.com/marwuint/charge/model"
	"strconv"
)

type Charger struct {
	Id         string
	Connectors []model.Connector
}

func (c Charger) Add() (string, error) {
	newCharger := map[string]interface{}{
		"id":         c.Id,
		"connectors": c.Connectors,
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

func (c Charger) GetConnector(connector string) (*model.Connector, error) {
	ch, err := model.GetCharger(c.Id)
	if err != nil {
		return nil, err
	}
	var connectorId int
	if connectorId, err = strconv.Atoi(connector); err != nil {
		return nil, err
	}
	for _, connector := range ch.Connectors {
		if connector.ID == connectorId {
			return &connector, nil
		}
	}
	return nil, nil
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
