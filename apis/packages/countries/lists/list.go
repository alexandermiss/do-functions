package main

import (
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"github.com/sirupsen/logrus"
	"alexandermiss.com/shared"
)

type Country struct {
	ID    int64   `json:"id" gorm:"primaryKey"`
	Name  string `json:"name"`
	Flag 	string `json:"flag"`
}

func Main(args map[string]interface{}) map[string]interface{} {
	var logger *logrus.Logger
	logger = logrus.New()
	logger.SetFormatter(&logrus.TextFormatter{})
	logger.SetOutput(os.Stdout)
	logger.SetLevel(logrus.DebugLevel)

	msg := make(map[string]interface{})

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		logger.Error("DATABASE_URL not found!")
		msg["body"] = "DATABASE_URL not found!"
		return msg
	}

	logger.Info("DATABASE_URL: ", dsn)
	logger.Println("DATABASE_URL: ", dsn)

	// Open database connection
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Println("Database connection error:", err)
		msg["body"] = "Error connection to postgres!" + err.Error()
		return msg
	}

	// Fetch all countries
	var countries []Country
	result := db.Find(&countries)
	if result.Error != nil {
		logger.Println("Query error:", result.Error)
		msg["body"] = []Country{}
		return msg
	}

	msg["body"] = countries
	return msg
}
