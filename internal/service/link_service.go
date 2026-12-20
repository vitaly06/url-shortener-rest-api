package service

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"github.com/google/uuid"
	"github.com/vitaly06/url-shortener-rest-api/internal/domain"
	"github.com/vitaly06/url-shortener-rest-api/internal/repository"
	"gorm.io/gorm"
)

type LinkService struct {
	linkRepo  *repository.LinkRepository
	clickRepo *repository.ClickRepository
}

func NewLinkService(linkR *repository.LinkRepository, clickR *repository.ClickRepository) *LinkService {
	return &LinkService{
		linkRepo:  linkR,
		clickRepo: clickR,
	}
}

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

var ErrLinkNotFound = errors.New("Ссылка не найдена")

func (s *LinkService) CreateLink(originalUrl string, userID uuid.UUID) (*domain.Link, error) {
	shortCode, err := GenerateCode(6)
	if err != nil {
		return nil, fmt.Errorf("Generate Code: %w", err)
	}

	for i := 0; i < 5; i++ {
		_, err := s.linkRepo.GetByCode(shortCode)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			break
		}
		if err != nil {
			return nil, err
		}
		shortCode, err = GenerateCode(6)
		if err != nil {
			return nil, fmt.Errorf("Generate Code: %w", err)
		}
	}

	createdLink := domain.Link{
		ID:          uuid.New(),
		OriginalURL: originalUrl,
		ShortCode:   shortCode,
		IsActive:    true,
		UserID:      userID,
	}

	link, err := s.linkRepo.CreateLink(&createdLink)
	if err != nil {
		return nil, err
	}

	return link, nil
}

func (s *LinkService) RedirectLink(code string) (string, error) {
	checkLink, err := s.linkRepo.GetByCode(code)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", ErrLinkNotFound
	}

	if err != nil {
		return "", err
	}

	link, err := s.linkRepo.IncrementClicks(checkLink.ID)
	if err != nil {
		return "", err
	}

	click := domain.Click{
		ID:     uuid.UUID(uuid.New()),
		LinkID: link.ID,
	}

	if err := s.clickRepo.CreateClick(&click); err != nil {
		return "", err
	}

	return checkLink.OriginalURL, nil

}

func (s *LinkService) LinkStatistic(userID uuid.UUID, code, period string) (*domain.Link, error) {
	checkLink, err := s.linkRepo.GetByCode(code)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrLinkNotFound
	}

	if err != nil {
		return nil, err
	}

	if checkLink.UserID != userID {
		return nil, ErrLinkNotFound
	}

	infoLink, err := s.linkRepo.StatisticByLinkId(checkLink.ID, period)

	if err != nil {
		return nil, err
	}

	return infoLink, nil

}

func (s *LinkService) GetUserLinks(userID uuid.UUID) ([]*domain.Link, error) {
	links, err := s.linkRepo.GetUserLinks(userID)

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if links == nil {
		return []*domain.Link{}, nil
	}

	return links, nil
}

func GenerateCode(length int) (string, error) {
	result := make([]byte, length)
	charsetLen := big.NewInt(int64(len(charset)))

	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", err
		}
		result[i] = charset[num.Int64()]
	}

	return string(result), nil
}
