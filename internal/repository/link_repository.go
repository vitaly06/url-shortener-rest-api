package repository

import (
	"github.com/google/uuid"
	"github.com/vitaly06/url-shortener-rest-api/internal/domain"
	"gorm.io/gorm"
)

type LinkRepository struct {
	db *gorm.DB
}

func NewLinkRepository(db *gorm.DB) *LinkRepository {
	return &LinkRepository{
		db: db,
	}
}

func (r *LinkRepository) CreateLink(link *domain.Link) (*domain.Link, error) {
	if err := r.db.Create(link).Error; err != nil {
		return nil, err
	}

	return link, nil
}

func (r *LinkRepository) GetByCode(code string) (*domain.Link, error) {
	var link domain.Link

	err := r.db.Where("short_code = ?", code).First(&link).Error

	if err != nil {
		return nil, err
	}

	return &link, nil
}

func (r *LinkRepository) IncrementClicks(id uuid.UUID) error {
	return r.db.Model(&domain.Link{}).
		Where("id = ?", id).
		UpdateColumn("clicks_count", gorm.Expr("clicks_count + 1")).Error
}
