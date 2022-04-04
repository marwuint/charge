package models

import (
	"github.com/kamva/mgm/v3"
)

type Reservation struct {
	mgm.Model
	Id          string `json:"id" bson:"_id" dynamo:"Id,hash" index:"RESERVATION_ID,hash"`
	UserID      string `json:"user_id" bson:"user_id" dynamo:""`
	ChargerID   string `json:"charger_id" bson:"charger_id" dynamo:""`
	ConnectorID int    `json:"connector_id" bson:"connector_id" dynamo:""`
	//StartTime   primitive.DateTime `json:"start_time" bson:"start_time" dynamo:""`
	//EndTime     primitive.DateTime `json:"end_time" bson:"end_time" dynamo:""`
}
