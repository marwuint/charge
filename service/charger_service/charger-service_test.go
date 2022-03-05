package charger_service

import (
	"github.com/marwuint/charge/db"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCharger_Add(t *testing.T) {
	db.InitTestDB()
	assert := assert.New(t)

	_ = Charger{Id: "1234"}.Delete()
	// create a new charger
	charger := Charger{Id: "1234"}
	newId, err := charger.Add()
	assert.Nil(err)
	assert.Equal("1234", newId)

	// try to add the same charger again (should fail)
	newId, err = charger.Add()
	assert.NotNil(err)
	assert.Equal("", newId)

	// test id length
	charger = Charger{Id: "A123456789012345678901"}
	newId, err = charger.Add()
	assert.NotNil(err)
}

func TestCharger_Get(t *testing.T) {
	db.InitTestDB()
	assert := assert.New(t)
	charger := Charger{Id: "12345"}
	_, _ = charger.Add()

	charger2, err := Charger{Id: "12345"}.Get()
	assert.Nil(err)
	assert.Equal("12345", charger2.ID)
}

func TestCharger_GetAll(t *testing.T) {
	db.InitTestDB()
	assert := assert.New(t)

	charger := Charger{Id: "all1234"}
	_, _ = charger.Add()
	charger2 := Charger{Id: "all12345"}
	_, _ = charger2.Add()

	chargers, err := Charger{}.GetAll()
	assert.Nil(err)
	assert.GreaterOrEqual(len(chargers), 2)
}

func TestCharger_GetConnector(t *testing.T) {
	db.InitTestDB()
	assert := assert.New(t)

	charger := Charger{Id: "getCon12345"}
	_, _ = charger.Add()
	_, _, _ = charger.AddConnector()

	connector, err := Charger{Id: "getCon12345"}.GetConnector("1")
	assert.Nil(err)
	assert.Equal(1, connector.ID)
	assert.Equal(false, connector.State)
}

func TestCharger_Delete(t *testing.T) {
	db.InitTestDB()
	assert := assert.New(t)

	charger := Charger{Id: "delete12345"}
	_, _ = charger.Add()

	err := Charger{Id: "delete12345"}.Delete()
	assert.Nil(err)
}

func TestCharger_DeleteConnector(t *testing.T) {
	db.InitTestDB()
	assert := assert.New(t)

	charger := Charger{Id: "deleteCon12345"}
	_, _ = charger.Add()
	_, _, _ = charger.AddConnector()

	err := Charger{Id: "deleteCon12345"}.DeleteConnector("1")
	assert.Nil(err)
}
