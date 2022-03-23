package reservation_service

import (
	"github.com/marwuint/charge/internal/models"
	"github.com/marwuint/charge/internal/repository"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type ReservationService interface {
	Add(*models.Reservation) error
	GetByUserId(string) ([]*models.Reservation, error)
	GetAll() ([]*models.Reservation, error)
	Cancel(string) error
}

type reservationService struct {
	chargerRepo     repository.ChargerRepository
	reservationRepo repository.ReservationRepository
	log             zerolog.Logger
}

func NewReservationService(chargerRepo repository.ChargerRepository, reservationRepo repository.ReservationRepository) ReservationService {
	return &reservationService{
		chargerRepo:     chargerRepo,
		reservationRepo: reservationRepo,
		log:             log.With().Str("service", "[reservation]").Logger(),
	}
}

type Reservation struct {
	Id          string `json:"id"`
	UserId      string `json:"user_id" binding:"required"`
	ChargerId   string `json:"charger_id" binding:"required,max=20"`
	ConnectorId int    `json:"connector_id" binding:"required"`
}

func (r reservationService) Add(reservation *models.Reservation) error {
	r.log.Log().Msg("adding reservation")

	connector, err := r.chargerRepo.GetConnector(reservation.ChargerID, reservation.ConnectorID)
	if err != nil {
		return err
	}

	if connector.State == true {
		return errors.New("already reserved")
	}

	if err = r.reservationRepo.CreateReservation(reservation); err != nil {
		return err
	}
	_, err = r.chargerRepo.UpdateConnector(reservation.ChargerID, reservation.ConnectorID, true)
	return err
}

func (r reservationService) GetByUserId(userId string) (reservation []*models.Reservation, err error) {
	r.log.Info().Msgf("getting reservations for user %s", userId)
	return r.reservationRepo.GetReservationsByUserID(userId)
}

func (r reservationService) GetAll() (reservations []*models.Reservation, err error) {
	r.log.Info().Msg("getting all reservations")
	return r.reservationRepo.GetReservations()
}

func (r reservationService) Cancel(reservationId string) error {
	r.log.Info().Msgf("cancelling reservation %s", reservationId)
	reservation, err := r.reservationRepo.DeleteReservation(reservationId)
	if err != nil {
		return err
	}

	r.log.Info().Msgf("reservation %s cancelled", reservationId)
	_, err = r.chargerRepo.UpdateConnector(reservation.ChargerID, reservation.ConnectorID, false)
	return err
}
