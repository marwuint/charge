package repository

import (
	"github.com/google/uuid"
	"github.com/guregu/dynamo"
	"github.com/marwuint/charge/internal/models"
)

type DynamoUserRepository interface {
	GetUserById(id string) (*models.User, error)
	GetUserByName(name string) (*models.User, error)
	GetUsers() ([]*models.User, error)
	UpdateUserName(id string, userName string) error
	CreateUser(user *models.User) (string, error)
	DeleteUser(id string) error
}

type dynamoUserRepository struct {
	db    *dynamo.DB
	table *dynamo.Table
}

func NewDynamoUserRepository(db *dynamo.DB) DynamoUserRepository {
	_ = db.CreateTable("users", &models.User{}).Run()

	table := db.Table("users")

	return &dynamoUserRepository{
		db:    db,
		table: &table,
	}
}

func (d *dynamoUserRepository) GetUserById(id string) (*models.User, error) {
	var user models.User
	err := d.table.Get("Id", id).One(&user)

	return &user, err
}

func (d *dynamoUserRepository) GetUserByName(name string) (*models.User, error) {
	var users []models.User
	err := d.table.Scan().Filter("'Name' = ?", name).All(&users)

	if len(users) == 0 {
		return nil, err
	}
	return &users[0], err
}

func (d *dynamoUserRepository) GetUsers() ([]*models.User, error) {
	var users []*models.User
	err := d.table.Scan().All(&users)

	return users, err
}

func (d *dynamoUserRepository) UpdateUserName(id string, userName string) error {
	return d.table.Update("Id", id).Set("Name", userName).Run()
}

func (d *dynamoUserRepository) CreateUser(newUser *models.User) (string, error) {
	id := uuid.New().String()
	newUser.Id = id

	err := d.table.Put(newUser).Run()
	if err != nil {
		return "", err
	}

	return id, err
}

func (d *dynamoUserRepository) DeleteUser(id string) error {
	err := d.table.Delete("Id", id).Run()
	return err
}
