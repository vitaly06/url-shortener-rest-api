package repository

import (
	"github.com/vitaly06/url-shortener-rest-api/internal/domain"
	"gorm.io/gorm"
)

type ClickRepository struct {
	db *gorm.DB
}

func NewClickRepository(db *gorm.DB) *ClickRepository {
	return &ClickRepository{
		db: db,
	}
}

func (r *ClickRepository) CreateClick(click *domain.Click) error {
	return r.db.Create(click).Error
}
