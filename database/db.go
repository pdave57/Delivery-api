
package database

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect() *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Africa/Lagos",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := gorm.Open(postgres.Open(dsn),
	&gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // log all SQL queries
	}) 

	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}

	log.Println("Database is connected successful")
	
	return db
}