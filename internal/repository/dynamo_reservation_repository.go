package repository

import (
	"github.com/google/uuid"
	"github.com/guregu/dynamo"
	"github.com/marwuint/charge/internal/models"
)

type DynamoReservationRepository interface {
	GetReservations() ([]*models.Reservation, error)
	GetReservationsByUserID(string) ([]*models.Reservation, error)
	GetReservationsByChargerID(string) ([]*models.Reservation, error)
	CreateReservation(*models.Reservation) error
	DeleteReservation(string) (*models.Reservation, error)
}

type dynamoReservationRepository struct {
	table dynamo.Table
	db    *dynamo.DB
}

func NewDynamoReservationRepository(db *dynamo.DB) DynamoReservationRepository {
	_ = db.CreateTable("reservations", &models.Charger{}).Run()

	table := db.Table("reservations")

	return &dynamoReservationRepository{
		db:    db,
		table: table,
	}
}

func (r *dynamoReservationRepository) GetReservations() ([]*models.Reservation, error) {
	var reservations []*models.Reservation

	err := r.table.Scan().All(&reservations)

	return reservations, err
}

func (r *dynamoReservationRepository) GetReservationsByUserID(userId string) ([]*models.Reservation, error) {
	var reservations []*models.Reservation

	err := r.table.Get("UserID", userId).All(&reservations)

	return reservations, err
}

func (r *dynamoReservationRepository) GetReservationsByChargerID(chargerId string) ([]*models.Reservation, error) {
	var reservations []*models.Reservation

	err := r.table.Get("ChargerID", chargerId).All(&reservations)

	return reservations, err
}

func (r *dynamoReservationRepository) DeleteReservation(reservationId string) (*models.Reservation, error) {
	var reservation models.Reservation

	err := r.table.Get("Id", reservationId).One(&reservation)

	if err != nil {
		return nil, err
	}

	err = r.table.Delete("Id", reservationId).Run()

	return &reservation, err
}

func (r *dynamoReservationRepository) CreateReservation(reservation *models.Reservation) error {
	reservation.Id = uuid.New().String()
	return r.table.Put(reservation).Run()
}
