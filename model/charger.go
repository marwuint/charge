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

func GetConnector(chargerID string, connectorID int) (*Connector, error) {
	ch, err := GetCharger(chargerID)
	if err != nil {
		return nil, err
	}
	for _, connector := range ch.Connectors {
		if connector.ID == connectorID {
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

func AddConnector(chargerID string) (*Charger, int, error) {
	charger, err := GetCharger(chargerID)
	if err != nil {
		return nil, 0, err
	}
	connectorId := (map[bool]int{true: 1, false: charger.Connectors[len(charger.Connectors)-1].ID + 1})[len(charger.Connectors) == 0]
	connector := Connector{
		ID:    connectorId,
		State: true,
	}
	_, err = mgm.Coll(&Charger{}).UpdateOne(
		mgm.Ctx(),
		bson.M{"_id": charger.ID},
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

func UpdateConnector(chargerID string, connectorID int, state bool) (*Charger, error) {
	charger, err := GetCharger(chargerID)
	println(charger.ID)
	if err != nil {
		return nil, err
	}
	res, err := mgm.Coll(&Charger{}).UpdateOne(
		mgm.Ctx(),
		bson.M{"_id": charger.ID, "connectors.id": connectorID},
		bson.D{
			{"$set", bson.D{{"connectors.$.state", state}}},
		},
	)
	println(res.ModifiedCount)
	if err != nil {
		return nil, err
	}
	return charger, nil
}

func DeleteConnector(chargerID string, connectorID int) error {
	res, err := mgm.Coll(&Charger{}).UpdateOne(
		mgm.Ctx(),
		bson.M{"_id": chargerID, "connectors.id": connectorID},
		bson.M{"$pull": bson.M{"connectors": bson.M{"id": connectorID}}},
	)
	if err != nil {
		return err
	}
	println(res.ModifiedCount)
	if res.ModifiedCount == 0 {
		return errors.New("connector not found")
	}
	_, err = mgm.Coll(&Reservation{}).DeleteMany(
		mgm.Ctx(),
		bson.M{"charger_id": chargerID, "connector_id": connectorID},
	)
	return err
}

func CreateCharger(data map[string]interface{}) (string, error) {
	var id = data["id"].(string)
	if len(id) > 20 {
		return "", errors.New("ID must be less than 20 characters")
	}

	ch := Charger{
		ID:         id,
		Connectors: data["connectors"].([]Connector),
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
