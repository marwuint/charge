package reservation_service

import (
	"github.com/marwuint/charge/model"
	"github.com/pkg/errors"
)

type Reservation struct {
	Id          string `json:"id"`
	UserId      string `json:"user_id" binding:"required"`
	ChargerId   string `json:"charger_id" binding:"required,max=20"`
	ConnectorId int    `json:"connector_id" binding:"required"`
}

func (r Reservation) Add() error {
	connector, err := model.GetConnector(r.ChargerId, r.ConnectorId)
	if err != nil {
		return err
	}
	if connector.State == true {
		return errors.New("connector is already reserved")
	}
	newReservation := map[string]interface{}{
		"user_id":      r.UserId,
		"charger_id":   r.ChargerId,
		"connector_id": r.ConnectorId,
	}

	if err = model.CreateReservation(newReservation); err != nil {
		return err
	}
	_, err = model.UpdateConnector(r.ChargerId, r.ConnectorId, true)
	return err
}

func (r Reservation) GetByUserId() ([]*model.Reservation, error) {
	return model.GetReservationsByUserID(r.UserId)
}

func (r Reservation) GetAll() ([]*model.Reservation, error) {
	reservations, err := model.GetReservations()
	if err != nil {
		return nil, err
	}
	return reservations, nil
}

func (r Reservation) Cancel() error {
	reservation, err := model.DeleteReservation(r.Id)
	if err != nil {
		return err
	}
	println(reservation.ChargerID)
	_, err = model.UpdateConnector(reservation.ChargerID, reservation.ConnectorID, false)
	return err
}
