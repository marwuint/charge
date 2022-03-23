package repository

import (
	"github.com/kamva/mgm/v3"
	"github.com/marwuint/charge/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ReservationRepository interface {
	GetReservations() ([]*models.Reservation, error)
	GetReservationsByUserID(string) ([]*models.Reservation, error)
	GetReservationsByChargerID(string) ([]*models.Reservation, error)
	CreateReservation(*models.Reservation) error
	DeleteReservation(string) (*models.Reservation, error)
}

type reservationRepository struct{}

func NewReservationRepository() ReservationRepository {
	return &reservationRepository{}
}

func (r reservationRepository) GetReservations() (reservations []*models.Reservation, err error) {
	c, err := mgm.Coll(&models.Reservation{}).Find(mgm.Ctx(), bson.M{})
	err = c.All(mgm.Ctx(), &reservations)
	return reservations, err
}

func (r reservationRepository) GetReservationsByUserID(userId string) (reservations []*models.Reservation, err error) {
	c, err := mgm.Coll(&models.Reservation{}).Find(mgm.Ctx(), bson.M{"user_id": userId})
	err = c.All(mgm.Ctx(), &reservations)
	return reservations, err
}

func (r reservationRepository) GetReservationsByChargerID(chargerId string) (reservations []*models.Reservation, err error) {
	c, err := mgm.Coll(&models.Reservation{}).Find(mgm.Ctx(), bson.M{"charger_id": chargerId})
	err = c.All(mgm.Ctx(), &reservations)
	return reservations, err
}

func (r reservationRepository) DeleteReservation(id string) (deletedReservation *models.Reservation, err error) {
	objectId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	res := mgm.Coll(&models.Reservation{}).FindOneAndDelete(mgm.Ctx(), bson.M{"_id": objectId})
	err = res.Decode(deletedReservation)
	return deletedReservation, err
}

func (r reservationRepository) CreateReservation(reservation *models.Reservation) error {
	return mgm.Coll(&models.Reservation{}).Create(reservation)
}
