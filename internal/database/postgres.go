package database

import (
	"fmt"

	"github.com/vitaly06/url-shortener-rest-api/internal/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func ConnectDb(host, user, password, name, port string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(
		fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s", host, user, password, name, port),
	),
		&gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		},
	)

	return db, err
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&domain.User{}, &domain.Link{}, &domain.Click{})
}
