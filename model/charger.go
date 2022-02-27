package model

import (
	"errors"
	"github.com/kamva/mgm/v3"
	"go.mongodb.org/mongo-driver/bson"
)

type Charger struct {
	mgm.Model      `bson:",omitempty"`
	mgm.DateFields `bson:",inline"`
	ID             string      `json:"_id" bson:"_id"`
	Connectors     []Connector `json:"connectors" bson:"connectors"`
}

type Connector struct {
	ID    int  `json:"id"`
	State bool `json:"state"`
}

func (c *Charger) GetConnectors() []Connector {
	return c.Connectors
}

func GetCharger(id string) (*Charger, error) {
	charger := &Charger{}
	err := mgm.Coll(&Charger{}).First(bson.M{"_id": id}, charger)
	return charger, err
}

func GetChargers() ([]Charger, error) {
	var chargers []Charger
	c, err := mgm.Coll(&Charger{}).Find(mgm.Ctx(), bson.M{})
	err = c.All(mgm.Ctx(), &chargers)
	return chargers, err
}

func AddConnector(chargerId string) error {
	charger, err := GetCharger(chargerId)
	if err != nil {
		return err
	}
	charger.Connectors = append(charger.Connectors, Connector{
		ID:    (map[bool]int{true: 1, false: charger.Connectors[len(charger.Connectors)-1].ID + 1})[len(charger.Connectors) == 0],
		State: true,
	})
	return mgm.Coll(&Charger{}).Update(charger)
}

func DeleteConnector(chargerId string, connectorId int) error {
	res, err := mgm.Coll(&Charger{}).UpdateOne(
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
	_, err = mgm.Coll(&Reservation{}).DeleteMany(
		mgm.Ctx(),
		bson.M{"charger_id": chargerId, "connector_id": connectorId},
	)
	return err
}

func CreateCharger(id string) (string, error) {
	if len(id) > 20 {
		return "", errors.New("ID must be less than 20 characters")
	}

	ch := Charger{
		ID: id,
	}

	res, err := mgm.Coll(&Charger{}).InsertOne(mgm.Ctx(), ch)

	if err != nil {
		return "", err
	}

	return res.InsertedID.(string), nil
}

func DeleteCharger(id string) error {
	_, err := mgm.Coll(&Charger{}).DeleteOne(mgm.Ctx(), bson.M{"_id": id})
	// delete leftover reservations
	_, err = mgm.Coll(&Reservation{}).DeleteMany(mgm.Ctx(), bson.M{"charger_id": id})

	if err != nil {
		return err
	}

	return nil
}
