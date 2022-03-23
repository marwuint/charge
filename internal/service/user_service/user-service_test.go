package user_service

import (
	_ "github.com/marwuint/charge/internal/db"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestUser_Add(t *testing.T) {
	assert := assert.New(t)

	user := User{Name: "marwuint"}
	id, err := user.Add()
	assert.Nil(err)
	assert.NotEmpty(id)
}

func TestUser_Get(t *testing.T) {
	assert := assert.New(t)

	newUser := User{Name: "newname"}
	id, err := newUser.Add()

	user, err := User{Id: id}.Get()
	assert.Nil(err)
	assert.NotEmpty(user.Name)
	assert.Equal("newname", user.Name)
}

func TestUser_GetAll(t *testing.T) {
	assert := assert.New(t)

	newUser := User{Name: "getall"}
	_, _ = newUser.Add()

	users, err := User{}.GetAll()
	assert.Nil(err)
	assert.GreaterOrEqual(len(users), 1)
}

func TestUser_Edit(t *testing.T) {
	assert := assert.New(t)

	newUser := User{Name: "edit"}
	id, err := newUser.Add()

	err = User{Id: id, Name: "newname"}.Edit()
	assert.Nil(err)

	user, err := User{Id: id}.Get()
	assert.NotEqual("edit", user.Name)
}

func TestUser_Delete(t *testing.T) {
	assert := assert.New(t)

	newUser := User{Name: "delete"}
	id, err := newUser.Add()

	err = User{Id: id}.Delete()
	assert.Nil(err)

	user, err := User{Id: id}.Get()
	assert.NotNil(err)
	assert.Nil(user)
}
