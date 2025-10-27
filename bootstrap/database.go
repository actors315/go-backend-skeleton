package bootstrap

import (
	"log"

	"github.com/actors315/go-backend-skeleton/domain"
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
	
	// Auto migrate tables
	err = db.AutoMigrate(&domain.User{}, &domain.Task{})
	if err != nil {
		return nil, err
	}
	
	log.Println("Database connected successfully")
	return &Database{DB: db}, nil
}