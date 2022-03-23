package main

import (
	"github.com/marwuint/charge/internal/db"
	"github.com/marwuint/charge/internal/route"
	"github.com/marwuint/charge/pkg/logger"
	"github.com/rs/zerolog/log"
	"net/http"
	"os"
	"time"
)

func init() {
	logger.Setup()
	db.InitDB()
}

func main() {
	port := ":" + os.Getenv("PORT")

	s := &http.Server{
		Addr:         port,
		Handler:      route.GetRouter(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	log.Info().Msgf("Listening on %s", port)
	err := s.ListenAndServe()
	log.Fatal().Err(err).Msg("Failed to start server")
	panic(err)
}
