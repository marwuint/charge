package db

import (
	"fmt"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/guregu/dynamo"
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

var DB *dynamo.DB

func InitDB() {
	loadEnv()
	switch os.Getenv("DB_TYPE") {
	case "dynamo":
		DB = connectToDynamo()
	case "mongodb":
		connectToMongo()
	}
}

func connectToDynamo() *dynamo.DB {
	sess := session.Must(session.NewSession())
	db := dynamo.New(sess, &aws.Config{
		Region:      aws.String(os.Getenv("AWS_REGION")),
		Endpoint:    aws.String(os.Getenv("AWS_ENDPOINT")),
		Credentials: credentials.NewStaticCredentials(os.Getenv("AWS_ACCESS_KEY_ID"), os.Getenv("AWS_SECRET_ACCESS_KEY"), ""),
	})

	log.Info().Msgf("Connected to DynamoDB: %s", os.Getenv("AWS_ENDPOINT"))
	return db
}

func connectToMongo() {
	err := mgm.SetDefaultConfig(
		nil,
		os.Getenv("DB_NAME"),
		options.Client().ApplyURI(os.Getenv("DB_URI")),
	)

	log.Info().Msgf("Connecting to mongo: %s", os.Getenv("DB_URI"))

	if err != nil {
		log.Fatal().Err(err).Msg("Error connecting to mongo")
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
