package charger_service

import (
	"github.com/marwuint/charge/internal/db"
	"github.com/marwuint/charge/internal/models"
	"github.com/marwuint/charge/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"testing"
)

type ChargerServiceTestSuite struct {
	suite.Suite
	chargerService ChargerService
}

func (suite *ChargerServiceTestSuite) SetupTest() {
	db.InitTestDB()
	suite.chargerService = NewChargerService(repository.NewChargerRepository())
}

func (suite *ChargerServiceTestSuite) TestAdd() {
	assert := assert.New(suite.T())

	// create a new charger
	charger := models.Charger{Id: "1234"}
	newId, err := suite.chargerService.Add(charger)
	assert.NoError(err)
	assert.Equal("1234", newId)

	// try to add the same charger again (should fail)
	newId, err = suite.chargerService.Add(charger)
	assert.Error(err)
	assert.Equal("", newId)

	// test id length
	_, err = suite.chargerService.Add(models.Charger{Id: "0123456789ABCDEF12345"})
	assert.Error(err)
}

func TestChargerService(t *testing.T) {
	suite.Run(t, new(ChargerServiceTestSuite))
}

//func TestCharger_Get(t *testing.T) {
//	db.InitTestDB()
//	assert := assert.New(t)
//	charger := Charger{Id: "12345"}
//	_, _ = charger.Add()
//
//	charger2, err := Charger{Id: "12345"}.Get()
//	assert.Nil(err)
//	assert.Equal("12345", charger2.ID)
//}

//
//func TestCharger_GetAll(t *testing.T) {
//	db.InitTestDB()
//	assert := assert.New(t)
//
//	charger := Charger{Id: "all1234"}
//	_, _ = charger.Add()
//	charger2 := Charger{Id: "all12345"}
//	_, _ = charger2.Add()
//
//	chargers, err := Charger{}.GetAll()
//	assert.Nil(err)
//	assert.GreaterOrEqual(len(chargers), 2)
//}
//
//func TestCharger_GetConnector(t *testing.T) {
//	db.InitTestDB()
//	assert := assert.New(t)
//
//	charger := Charger{Id: "getCon12345"}
//	_, _ = charger.Add()
//	_, _, _ = charger.AddConnector()
//
//	connector, err := Charger{Id: "getCon12345"}.GetConnector("1")
//	assert.Nil(err)
//	assert.Equal(1, connector.ID)
//	assert.Equal(false, connector.State)
//}
//
//func TestCharger_Delete(t *testing.T) {
//	db.InitTestDB()
//	assert := assert.New(t)
//
//	charger := Charger{Id: "delete12345"}
//	_, _ = charger.Add()
//
//	err := Charger{Id: "delete12345"}.Delete()
//	assert.Nil(err)
//}
//
//func TestCharger_DeleteConnector(t *testing.T) {
//	db.InitTestDB()
//	assert := assert.New(t)
//
//	charger := Charger{Id: "deleteCon12345"}
//	_, _ = charger.Add()
//	_, _, _ = charger.AddConnector()
//
//	err := Charger{Id: "deleteCon12345"}.DeleteConnector("1")
//	assert.Nil(err)
//}
