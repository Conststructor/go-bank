package main

import (
	"go-bank/src/db"
	"go-bank/src/logger"
	"go-bank/src/router"
	"go-bank/src/security"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("no .env file found, using system env")
	}
	logger.Init()

	err = security.InitPGP()
	if err != nil {
		logger.Log.Fatal(err)
	}

	database, err := db.Connect()
	if err != nil {
		logger.Log.Fatal(err)
	}

	r := router.Setup(database)
	db.RunMigrations(os.Getenv("DATABASE_URL"))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logger.Log.Info("server started on :" + port)

	logger.Log.Fatal(http.ListenAndServe(":"+port, r))
}
