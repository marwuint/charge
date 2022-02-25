package user_service

import "github.com/marwuint/charge/model"

type User struct {
	Id   string
	Name string
}

func (u User) Add() (string, error) {
	newUser := map[string]interface{}{
		"name": u.Name,
	}
	id, err := model.CreateUser(newUser)
	return id, err
}

func (u User) Get() (*model.User, error) {
	user, err := model.GetUserById(u.Id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (u User) GetAll() ([]*model.User, error) {
	users, err := model.GetUsers()
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (u User) Edit() error {
	user, err := model.GetUserById(u.Id)
	if err != nil {
		return err
	}
	user.Name = u.Name
	err = model.UpdateUserName(u.Id, u.Name)
	return err
}

func (u User) Delete() error {
	err := model.DeleteUser(u.Id)
	return err
}
