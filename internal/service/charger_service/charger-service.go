package charger_service

import (
	"github.com/marwuint/charge/internal/models"
	"github.com/marwuint/charge/internal/repository"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"strconv"
)

type ChargerService interface {
	Add(*models.Charger) (string, error)
	AddConnector(string) (*models.Charger, int, error)
	Get(string) (*models.Charger, error)
	GetAll() ([]*models.Charger, error)
	GetConnector(string, string) (*models.Connector, error)
	Delete(chargerId string) error
	DeleteConnector(string, string) error
}

type chargerService struct {
	chargerRepo repository.ChargerRepository
	log         zerolog.Logger
}

func NewChargerService(chargerRepo repository.ChargerRepository) ChargerService {
	return &chargerService{
		chargerRepo: chargerRepo,
		log:         log.With().Str("service", "[charger]").Logger(),
	}
}

func (c chargerService) Add(charger *models.Charger) (string, error) {
	c.log.Info().Msg("Adding charger")
	return c.chargerRepo.CreateCharger(charger)
}

func (c chargerService) AddConnector(chargerId string) (*models.Charger, int, error) {
	c.log.Info().Str("chargerId", chargerId).Msg("Adding connector to charger")
	return c.chargerRepo.AddConnector(chargerId)
}

func (c chargerService) Get(chargerId string) (*models.Charger, error) {
	c.log.Info().Str("chargerId", chargerId).Msg("Getting charger")
	return c.chargerRepo.GetCharger(chargerId)
}

func (c chargerService) GetAll() ([]*models.Charger, error) {
	return c.chargerRepo.GetChargers()
}

func (c chargerService) GetConnector(chargerId string, connectorId string) (*models.Connector, error) {
	var connectorIdNum int
	var err error

	c.log.Info().Str("chargerId", chargerId).Str("connectorId", connectorId).Msg("Getting connector")
	if connectorIdNum, err = strconv.Atoi(connectorId); err != nil {
		return nil, err
	}

	return c.chargerRepo.GetConnector(chargerId, connectorIdNum)
}

func (c chargerService) Delete(chargerId string) error {
	c.log.Info().Str("chargerId", chargerId).Msg("Deleting charger")
	return c.chargerRepo.DeleteCharger(chargerId)
}

func (c chargerService) DeleteConnector(chargerId string, connectorId string) error {
	c.log.Info().Str("chargerId", chargerId).Str("connectorId", connectorId).Msg("Deleting connector")

	if connectorIdNum, err := strconv.Atoi(connectorId); err != nil {
		return err
	} else {
		return c.chargerRepo.DeleteConnector(chargerId, connectorIdNum)
	}
}
