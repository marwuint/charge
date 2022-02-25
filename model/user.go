package model

import (
	"github.com/kamva/mgm/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	mgm.DefaultModel `bson:",inline"`
	Name             string `json:"name" bson:"name, unique"`
}

func GetUserById(id string) (*User, error) {
	objectId, err := primitive.ObjectIDFromHex(id)
	user := &User{}
	err = mgm.Coll(user).FindByID(objectId, user)
	return user, err
}

func GetUserByName(name string) (*User, error) {
	user := &User{}
	err := mgm.Coll(user).First(bson.M{"name": name}, user)
	return user, err
}

func GetUsers() ([]*User, error) {
	var users []*User
	c, err := mgm.Coll(&User{}).Find(mgm.Ctx(), bson.M{})
	err = c.All(mgm.Ctx(), &users)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func UpdateUserName(id string, userName string) error {
	_, err := mgm.Coll(&User{}).UpdateByID(
		mgm.Ctx(),
		id,
		bson.M{
			"$set": bson.M{"name": userName},
		})
	return err
}

func CreateUser(userData map[string]interface{}) (string, error) {
	newUser := &User{
		Name: userData["name"].(string),
	}
	res, err := mgm.Coll(&User{}).InsertOne(mgm.Ctx(), newUser)
	if err != nil {
		return "", err
	}
	return res.InsertedID.(primitive.ObjectID).Hex(), err

}

func DeleteUser(id string) error {
	_, err := mgm.Coll(&User{}).DeleteOne(mgm.Ctx(), bson.M{"_id": id})
	return err
}
