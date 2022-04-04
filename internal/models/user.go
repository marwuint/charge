package models

import (
	"github.com/kamva/mgm/v3"
	"github.com/pkg/errors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	mgm.Model `bson:",omitempty"`
	Id        string `json:"id" bson:"_id" dynamo:"Id,hash" index:"USER_ID,hash"`
	Name      string `json:"name" bson:"name, unique" dynamo:"Name,string"`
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
	objectId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	res, err := mgm.Coll(&User{}).UpdateByID(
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

func CreateUser(userData map[string]interface{}) (string, error) {
	newUser := User{
		Name: userData["name"].(string),
	}
	res, err := mgm.Coll(&User{}).InsertOne(mgm.Ctx(), newUser)
	if err != nil {
		return "", err
	}
	return res.InsertedID.(primitive.ObjectID).Hex(), err

}

func DeleteUser(id string) error {
	objectId, err := primitive.ObjectIDFromHex(id)
	_, err = mgm.Coll(&User{}).DeleteOne(mgm.Ctx(), bson.M{"_id": objectId})
	return err
}
