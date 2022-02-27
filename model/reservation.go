package model

import (
	"github.com/kamva/mgm/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Reservation struct {
	mgm.DefaultModel `bson:",inline"`
	UserID           primitive.ObjectID `json:"user_id" bson:"user_id"`
	ChargerID        primitive.ObjectID `json:"charger_id" bson:"charger_id"`
	ConnectorID      int                `json:"connector_id" bson:"connector_id"`
	StartTime        primitive.DateTime `json:"start_time" bson:"start_time"`
	EndTime          primitive.DateTime `json:"end_time" bson:"end_time"`
}

func (r *Reservation) AfterDelete() error {
	// cleanup after reservation is deleted
	// mby move inside the delete function
	_, err := mgm.Coll(&Charger{}).UpdateOne(
		mgm.Ctx(),
		bson.M{
			"_id":                     r.ChargerID,
			"connectors.connector_id": r.ConnectorID,
		},
		bson.M{
			"$set": bson.M{"connectors.$.state": false},
		},
	)

	return err
}
