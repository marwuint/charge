package db

import (
	"fmt"
	"github.com/joho/godotenv"
	"github.com/kamva/mgm/v3"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/mongo/options"
	"os"
	"path/filepath"
	"runtime"
)

func loadEnv() {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		fmt.Fprintf(os.Stderr, "Unable to identify current directory (needed to load .env.test)")
		os.Exit(1)
	}
	basepath := filepath.Dir(file)
	err := godotenv.Load(filepath.Join(basepath, "../../.env"))
	if err != nil {
		panic(err)
	}
}

func InitDB() {
	// connect to mongo
	loadEnv()
	err := mgm.SetDefaultConfig(
		nil,
		os.Getenv("DB_NAME"),
		options.Client().ApplyURI(os.Getenv("DB_URI")),
	)

	log.Info().Msgf("Connecting to mongo: %s", os.Getenv("DB_URI"))

	if err != nil {
		log.Fatal().Err(err).Msg("Error connecting to mongo")
		panic(err)
	}
}

func InitTestDB() {
	loadEnv()
	err := mgm.SetDefaultConfig(
		nil,
		os.Getenv("TEST_DB_NAME"),
		options.Client().ApplyURI(os.Getenv("TEST_DB_URI")),
	)
	//_ = mgm.CollectionByName("users").Drop(mgm.Ctx())
	//_ = mgm.CollectionByName("chargers").Drop(mgm.Ctx())
	//_ = mgm.CollectionByName("reservations").Drop(mgm.Ctx())
	if err != nil {
		panic(err)
	}
}
