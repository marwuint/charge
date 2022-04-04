package repository

import (
	"errors"
	"github.com/guregu/dynamo"
	"github.com/marwuint/charge/internal/models"
	"strconv"
)

type DynamoChargerRepository interface {
	GetConnector(string, int) (*models.Connector, error)
	GetCharger(string) (*models.Charger, error)
	GetChargers() ([]*models.Charger, error)
	CreateCharger(charger *models.Charger) (string, error)
	AddConnector(string) (*models.Charger, int, error)
	UpdateConnector(string, int, bool) (*models.Charger, error)
	DeleteCharger(string) error
	DeleteConnector(string, int) error
}

type dynamoChargerRepository struct {
	table dynamo.Table
	db    *dynamo.DB
}

func NewDynamoChargerRepository(db *dynamo.DB) DynamoChargerRepository {
	_ = db.CreateTable("chargers", &models.Charger{}).Run()

	table := db.Table("chargers")

	return &dynamoChargerRepository{
		db:    db,
		table: table,
	}
}

func (c dynamoChargerRepository) GetConnector(chargerId string, connectorId int) (*models.Connector, error) {
	var charger models.Charger

	err := c.table.Get("Id", chargerId).One(&charger)
	if err != nil {
		return nil, err
	}

	for _, connector := range charger.Connectors {
		if connector.Id == connectorId {
			return &connector, nil
		}
	}
	return nil, errors.New("connector not found")
}

func (c dynamoChargerRepository) GetCharger(id string) (*models.Charger, error) {
	var res models.Charger
	err := c.table.Get("Id", id).One(&res)
	return &res, err
}

func (c dynamoChargerRepository) GetChargers() ([]*models.Charger, error) {
	var res []*models.Charger
	err := c.table.Scan().All(&res)
	return res, err
}

func (c dynamoChargerRepository) AddConnector(chargerId string) (*models.Charger, int, error) {
	var res models.Charger
	err := c.table.Get("Id", chargerId).One(&res)
	if err != nil {
		return nil, 0, err
	}

	var connectorId = 1
	if len(res.Connectors) > 0 {
		connectorId = res.Connectors[len(res.Connectors)-1].Id + 1
	}
	err = c.table.Update("Id", chargerId).
		SetExpr("'Connectors' = list_append(if_not_exists('Connectors', ?), ?)",
			[]models.Connector{},
			[]models.Connector{{Id: connectorId, State: false}},
		).Run()

	if err != nil {
		return nil, 0, err
	}
	return &res, connectorId, nil
}

func (c dynamoChargerRepository) UpdateConnector(chargerId string, connectorId int, state bool) (*models.Charger, error) {
	err := c.table.Update("Id", chargerId).Set("Connectors["+strconv.Itoa(connectorId-1)+"].'State'", state).Run()
	if err != nil {
		return nil, err
	}

	var res models.Charger
	err = c.table.Get("Id", chargerId).One(&res)
	return &res, err
}

func (c dynamoChargerRepository) DeleteConnector(chargerId string, connectorId int) error {
	return c.table.Update("Id", chargerId).RemoveExpr("Connectors[$]", connectorId-1).Run()
}

func (c dynamoChargerRepository) CreateCharger(charger *models.Charger) (string, error) {
	if len(charger.Id) > 20 {
		return "", errors.New("id must be less than 20 characters")
	}

	err := c.table.Put(charger).Run()
	return charger.Id, err
}

func (c dynamoChargerRepository) DeleteCharger(id string) error {
	println(id)
	err := c.table.Delete("Id", id).Run()
	if err != nil {
		return err
	}
	return err
}
