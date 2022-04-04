package repository

import (
	"errors"
	_ "github.com/aws/aws-sdk-go/aws/session"
	"github.com/kamva/mgm/v3"
	"github.com/marwuint/charge/internal/models"
	"go.mongodb.org/mongo-driver/bson"
)

type ChargerRepository interface {
	GetConnector(string, int) (*models.Connector, error)
	GetCharger(string) (*models.Charger, error)
	GetChargers() ([]*models.Charger, error)
	CreateCharger(charger *models.Charger) (string, error)
	AddConnector(string) (*models.Charger, int, error)
	UpdateConnector(string, int, bool) (*models.Charger, error)
	DeleteCharger(string) error
	DeleteConnector(string, int) error
}

type chargerRepository struct{}

func NewChargerRepository() ChargerRepository {
	return &chargerRepository{}
}

func (c chargerRepository) GetConnector(chargerId string, connectorId int) (*models.Connector, error) {
	ch, err := c.GetCharger(chargerId)
	if err != nil {
		return nil, err
	}
	for _, connector := range ch.Connectors {
		if connector.Id == connectorId {
			return &connector, nil
		}
	}
	return nil, errors.New("connector not found")
}

func (c chargerRepository) GetCharger(id string) (*models.Charger, error) {
	charger := &models.Charger{}
	err := mgm.Coll(&models.Charger{}).First(bson.M{"_id": id}, charger)
	return charger, err
}

func (c chargerRepository) GetChargers() (chargers []*models.Charger, err error) {
	cursor, err := mgm.Coll(&models.Charger{}).Find(mgm.Ctx(), bson.M{})
	err = cursor.All(mgm.Ctx(), &chargers)
	return chargers, err
}

func (c chargerRepository) AddConnector(chargerId string) (*models.Charger, int, error) {
	charger, err := c.GetCharger(chargerId)
	if err != nil {
		return nil, 0, err
	}

	var connectorId = 1
	if len(charger.Connectors) > 0 {
		connectorId = charger.Connectors[len(charger.Connectors)-1].Id + 1
	}
	connector := &models.Connector{
		Id:    connectorId,
		State: false,
	}
	_, err = mgm.Coll(&models.Charger{}).UpdateOne(
		mgm.Ctx(),
		bson.M{"_id": charger.Id},
		bson.D{
			{"$push", bson.D{
				{"connectors", connector},
			}},
		},
	)
	if err != nil {
		return nil, 0, err
	}
	return charger, connectorId, nil
}

func (c chargerRepository) UpdateConnector(chargerId string, connectorId int, state bool) (*models.Charger, error) {
	charger, err := c.GetCharger(chargerId)
	if err != nil {
		return nil, err
	}

	_, err = mgm.Coll(&models.Charger{}).UpdateOne(
		mgm.Ctx(),
		bson.M{"_id": charger.Id, "connectors.id": connectorId},
		bson.D{
			{"$set", bson.D{{"connectors.$.state", state}}},
		},
	)
	if err != nil {
		return nil, err
	}

	return charger, nil
}

func (c chargerRepository) DeleteConnector(chargerId string, connectorId int) error {
	res, err := mgm.Coll(&models.Charger{}).UpdateOne(
		mgm.Ctx(),
		bson.M{"_id": chargerId, "connectors.id": connectorId},
		bson.M{"$pull": bson.M{"connectors": bson.M{"id": connectorId}}},
	)
	if err != nil {
		return err
	}

	if res.ModifiedCount == 0 {
		return errors.New("connector not found")
	}

	_, err = mgm.Coll(&models.Reservation{}).DeleteMany(
		mgm.Ctx(),
		bson.M{"charger_id": chargerId, "connector_id": connectorId},
	)
	return err
}

func (c chargerRepository) CreateCharger(charger *models.Charger) (string, error) {
	if len(charger.Id) > 20 {
		return "", errors.New("id must be less than 20 characters")
	}

	if charger.Connectors == nil {
		charger.Connectors = []models.Connector{}
	}

	res, err := mgm.Coll(&models.Charger{}).InsertOne(mgm.Ctx(), charger)

	if err != nil {
		return "", err
	}

	return res.InsertedID.(string), nil
}

func (c chargerRepository) DeleteCharger(id string) error {
	_, err := mgm.Coll(&models.Charger{}).DeleteOne(mgm.Ctx(), bson.M{"_id": id})
	// delete leftover reservations
	_, err = mgm.Coll(&models.Reservation{}).DeleteMany(mgm.Ctx(), bson.M{"charger_id": id})

	return err
}
