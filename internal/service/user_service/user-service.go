package user_service

import (
	"github.com/marwuint/charge/internal/models"
	"github.com/marwuint/charge/internal/repository"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type UserService interface {
	Add(*models.User) (string, error)
	Get(string) (*models.User, error)
	GetAll() (users []*models.User, err error)
	Edit(string, string) error
	Delete(string) error
}

type userService struct {
	userRepo repository.UserRepository
	log      zerolog.Logger
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
		log:      log.With().Str("service", "[charger]").Logger(),
	}
}

func (u userService) Add(user *models.User) (id string, err error) {
	u.log.Info().Msgf("creating user with name: %v", user.Name)
	return u.userRepo.CreateUser(user)
}

func (u userService) Get(userId string) (*models.User, error) {
	u.log.Info().Msgf("getting user id: %v", userId)
	return u.userRepo.GetUserById(userId)
}

func (u userService) GetAll() (users []*models.User, err error) {
	u.log.Info().Msg("getting all users")
	return u.userRepo.GetUsers()
}

func (u userService) Edit(userId string, newName string) error {
	u.log.Info().Msgf("editing user: %v", userId)
	return u.userRepo.UpdateUserName(userId, newName)
}

func (u userService) Delete(userId string) error {
	u.log.Info().Msgf("deleting user: %v", userId)
	return u.userRepo.DeleteUser(userId)
}
