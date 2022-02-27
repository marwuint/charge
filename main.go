package main

import (
	"github.com/kamva/mgm/v3"
	"github.com/marwuint/charge/model"
	"github.com/marwuint/charge/route"
	"go.mongodb.org/mongo-driver/mongo/options"
	"net/http"
	"os"
	"time"
)

func init() {
	// connect to mongo
	err := mgm.SetDefaultConfig(
		nil,
		os.Getenv("DB_NAME"),
		options.Client().ApplyURI(os.Getenv("DB_URI")),
	)
	if err != nil {
		panic(err)
	}
	id, err := model.CreateCharger("testId1231")
	if err != nil {
		println(err.Error())
	}
	err = model.DeleteCharger(id)
	if err != nil {
		println(err.Error())
	}
	println(id)
}

func main() {

	port := ":" + os.Getenv("PORT")

	s := &http.Server{
		Addr:         port,
		Handler:      route.GetRouter(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	println("Server listening on port " + port)
	s.ListenAndServe()
}
