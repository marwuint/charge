package models

import (
	"github.com/kamva/mgm/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Reservation struct {
	mgm.DefaultModel `bson:",inline"`
	UserID           primitive.ObjectID `json:"user_id" bson:"user_id"`
	ChargerID        string             `json:"charger_id" bson:"charger_id"`
	ConnectorID      int                `json:"connector_id" bson:"connector_id"`
	StartTime        primitive.DateTime `json:"start_time" bson:"start_time"`
	EndTime          primitive.DateTime `json:"end_time" bson:"end_time"`
}

func GetReservations() ([]*Reservation, error) {
	var reservations []*Reservation
	c, err := mgm.Coll(&Reservation{}).Find(mgm.Ctx(), bson.M{})
	err = c.All(mgm.Ctx(), &reservations)
	return reservations, err
}

func GetReservationsByUserID(userId string) ([]*Reservation, error) {
	var reservations []*Reservation
	c, err := mgm.Coll(&Reservation{}).Find(mgm.Ctx(), bson.M{"user_id": userId})
	err = c.All(mgm.Ctx(), &reservations)
	return reservations, err
}

func GetReservationsByChargerID(chargerId string) ([]*Reservation, error) {
	var reservations []*Reservation
	c, err := mgm.Coll(&Reservation{}).Find(mgm.Ctx(), bson.M{"charger_id": chargerId})
	err = c.All(mgm.Ctx(), &reservations)
	return reservations, err
}

func DeleteReservation(id string) (*Reservation, error) {
	var err error
	var deletedReservation = &Reservation{}

	objectId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	res := mgm.Coll(&Reservation{}).FindOneAndDelete(mgm.Ctx(), bson.M{"_id": objectId})
	err = res.Decode(deletedReservation)
	return deletedReservation, err
}

func CreateReservation(data map[string]interface{}) error {
	userID, err := primitive.ObjectIDFromHex(data["user_id"].(string))
	if err != nil {
		return err
	}
	newReservation := Reservation{
		UserID:      userID,
		ChargerID:   data["charger_id"].(string),
		ConnectorID: data["connector_id"].(int),
	}
	return mgm.Coll(&Reservation{}).Create(&newReservation)
}

func (r *Reservation) afterDelete() error {
	// cleanup after reservation is deleted
	// mby move inside the delete function
	_, _ = mgm.Coll(&Charger{}).UpdateOne(
		mgm.Ctx(),
		bson.M{
			"_id":                     r.ChargerID,
			"connectors.connector_id": r.ConnectorID,
		},
		bson.M{
			"$set": bson.M{"connectors.$.state": false},
		},
	)

	return nil
}
