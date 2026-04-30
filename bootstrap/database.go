package bootstrap

import (
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Database struct {
	DB *gorm.DB
}

func ConnectDB(config *Config) (*Database, error) {
	dsn := config.GetDSN()
	
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	
	log.Println("Database connected successfully")
	return &Database{DB: db}, nil
}