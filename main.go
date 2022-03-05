package main

import (
	"github.com/marwuint/charge/db"
	"github.com/marwuint/charge/route"
	"net/http"
	"os"
	"time"
)

func init() {
	db.InitDB()
}

func main() {
	db.InitTestDB()
	port := ":" + os.Getenv("PORT")

	s := &http.Server{
		Addr:         port,
		Handler:      route.GetRouter(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	println("Server listening on port " + port)
	err := s.ListenAndServe()
	panic(err)
}
