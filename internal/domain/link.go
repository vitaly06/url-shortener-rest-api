package domain

import (
	"time"

	"github.com/google/uuid"
)

type Link struct {
	ID          uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OriginalURL string     `json:"original_url" gorm:"type:text;not null"`
	ShortCode   string     `json:"short_code" gorm:"type:varchar(32);uniqueIndex;not null"`
	IsActive    bool       `json:"is_active" gorm:"not null;default:true"`
	ExpiresAt   *time.Time `json:"expires_at"`
	ClicksCount int64      `json:"clicks_count" gorm:"not null;default:0"`

	Clicks []Click

	UserID uuid.UUID `json:"user_id" gorm:"type:uuid;not null;index"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
