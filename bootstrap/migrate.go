package bootstrap

import (
	"log"

	"github.com/actors315/go-backend-skeleton/domain"
)

func (d *Database) Migrate() error {
	err := d.DB.AutoMigrate(&domain.User{}, &domain.Task{})
	if err != nil {
		return err
	}

	log.Println("Database migration completed successfully")
	return nil
}
