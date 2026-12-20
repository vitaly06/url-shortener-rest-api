package repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/vitaly06/url-shortener-rest-api/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

func (r *LinkRepository) IncrementClicks(id uuid.UUID) (*domain.Link, error) {
	var link domain.Link

	err := r.db.Model(&link).
		Clauses(clause.Returning{}).
		Where("id = ?", id).
		UpdateColumn("clicks_count", gorm.Expr("clicks_count + 1")).Error

	if err != nil {
		return nil, err
	}

	return &link, nil
}

func (r *LinkRepository) StatisticByLinkId(linkID uuid.UUID, period string) (*domain.Link, error) {
	var link domain.Link

	query := r.db.Model(&domain.Link{}).Where("id = ?", linkID)

	now := time.Now().UTC()

	switch period {
	case "day":
		from := now.Add(-24 * time.Hour)
		query = query.Preload("Clicks", "created_at >= ?", from)
	case "week":
		from := now.AddDate(0, 0, -7)
		query = query.Preload("Clicks", "created_at >= ?", from)
	default:
		query = query.Preload("Clicks")
	}

	err := query.First(&link, "id = ?", linkID).Error
	if err != nil {
		return nil, err
	}

	return &link, nil
}

func (r *LinkRepository) GetUserLinks(userID uuid.UUID) ([]*domain.Link, error) {
	var links []*domain.Link

	if err := r.db.Where("user_id = ?", userID).Find(&links).Error; err != nil {
		return nil, err
	}

	return links, nil
}
