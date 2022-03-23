package repository

import (
	"github.com/kamva/mgm/v3"
	"github.com/marwuint/charge/internal/models"
	"github.com/pkg/errors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserRepository interface {
	GetUserById(id string) (*models.User, error)
	GetUserByName(name string) (*models.User, error)
	GetUsers() ([]*models.User, error)
	UpdateUserName(id string, userName string) error
	CreateUser(user *models.User) (string, error)
	DeleteUser(id string) error
}

type userRepository struct{}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (u userRepository) GetUserById(id string) (*models.User, error) {
	user := &models.User{}
	objectId, err := primitive.ObjectIDFromHex(id)

	err = mgm.Coll(user).FindByID(objectId, user)
	return user, err
}

func (u userRepository) GetUserByName(name string) (user *models.User, err error) {
	err = mgm.Coll(user).First(bson.M{"name": name}, user)
	return user, err
}

func (u userRepository) GetUsers() (users []*models.User, err error) {
	c, err := mgm.Coll(&models.User{}).Find(mgm.Ctx(), bson.M{})
	if err != nil {
		return nil, err
	}
	err = c.All(mgm.Ctx(), &users)

	return users, nil
}

func (u userRepository) UpdateUserName(id string, userName string) error {
	objectId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	res, err := mgm.Coll(&models.User{}).UpdateByID(
		mgm.Ctx(),
		objectId,
		bson.M{"$set": bson.M{"name": userName}},
	)
	if err != nil {
		return err
	}

	if res.MatchedCount == 0 {
		return errors.New("User not found")
	}

	return nil
}

func (u userRepository) CreateUser(newUser *models.User) (string, error) {
	res, err := mgm.Coll(&models.User{}).InsertOne(mgm.Ctx(), newUser)
	if err != nil {
		return "", err
	}

	return res.InsertedID.(primitive.ObjectID).Hex(), err
}

func (u userRepository) DeleteUser(id string) error {
	objectId, err := primitive.ObjectIDFromHex(id)
	_, err = mgm.Coll(&models.User{}).DeleteOne(mgm.Ctx(), bson.M{"_id": objectId})
	return err
}
