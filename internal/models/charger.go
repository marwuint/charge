package models

import (
	"errors"
	"github.com/kamva/mgm/v3"
	"go.mongodb.org/mongo-driver/bson"
)

type Charger struct {
	mgm.Model  `bson:",omitempty"`
	Id         string      `json:"id" binding:"required,max=20" bson:"_id" dynamo:"Id,hash" index:"CHARGER_ID,hash"`
	Connectors []Connector `json:"connectors" bson:"connectors" dynamo:",set"`
}

type Connector struct {
	Id    int  `json:"id"`
	State bool `json:"state"` // F available, T reserved
}

func GetConnector(chargerID string, connectorID int) (*Connector, error) {
	ch, err := GetCharger(chargerID)
	if err != nil {
		return nil, err
	}
	for _, connector := range ch.Connectors {
		if connector.Id == connectorID {
			return &connector, nil
		}
	}
	return nil, errors.New("connector not found")
}

func GetCharger(id string) (*Charger, error) {
	charger := &Charger{}
	err := mgm.Coll(&Charger{}).First(bson.M{"_id": id}, charger)
	return charger, err
}

func GetChargers() ([]*Charger, error) {
	var chargers []*Charger
	c, err := mgm.Coll(&Charger{}).Find(mgm.Ctx(), bson.M{})
	err = c.All(mgm.Ctx(), &chargers)
	return chargers, err
}

func AddConnector(chargerId string) (*Charger, int, error) {
	charger, err := GetCharger(chargerId)
	if err != nil {
		return nil, 0, err
	}
	var connectorID = 1
	if len(charger.Connectors) > 0 {
		connectorID = charger.Connectors[len(charger.Connectors)-1].Id + 1
	}
	connector := Connector{
		Id:    connectorID,
		State: false,
	}
	_, err = mgm.Coll(&Charger{}).UpdateOne(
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
	return charger, connectorID, nil
}

func UpdateConnector(chargerId string, connectorId int, state bool) (*Charger, error) {
	charger, err := GetCharger(chargerId)

	if err != nil {
		return nil, err
	}
	_, err = mgm.Coll(&Charger{}).UpdateOne(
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

func CreateCharger(data map[string]interface{}) (string, error) {
	var id = data["id"].(string)
	if len(id) > 20 {
		return "", errors.New("IdID must be less than 20 characters")
	}

	ch := Charger{Id: id, Connectors: []Connector{}}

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
