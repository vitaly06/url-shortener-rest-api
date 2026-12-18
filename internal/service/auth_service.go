package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vitaly06/url-shortener-rest-api/internal/domain"
	"github.com/vitaly06/url-shortener-rest-api/internal/pkg/token"
	"github.com/vitaly06/url-shortener-rest-api/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	userRepo   *repository.UserRepository
	tokenRepo  *repository.TokenRepository
	jwtSecret  string
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewAuthService(userR *repository.UserRepository, tokenRepo *repository.TokenRepository, jwtSecret string, accessTTL, refreshTTL time.Duration) *AuthService {
	return &AuthService{
		userRepo:   userR,
		tokenRepo:  tokenRepo,
		jwtSecret:  jwtSecret,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

var ErrEmailAlreadyExists = errors.New("Пользователь с данной почтой уже существует")
var ErrPasswordsNotCompare = errors.New("Пароли не совпадают")
var ErrLoginOrPassword = errors.New("Неверный логин или пароль")

func (s *AuthService) SignUp(email, password, repassword string) (*domain.User, error) {
	existingUser, _ := s.userRepo.GetByEmail(email)

	if existingUser != nil {
		return nil, ErrEmailAlreadyExists
	}

	if password != repassword {
		return nil, ErrPasswordsNotCompare
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return nil, err
	}

	saveUser := &domain.User{
		ID:        uuid.New(),
		Email:     email,
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.userRepo.Create(saveUser); err != nil {
		return nil, fmt.Errorf("Не удалось сохранить пользователя в бд. %w", err)
	}

	return saveUser, nil
}

func (s *AuthService) SignIn(ctx context.Context, email, password string) (*TokenPair, error) {
	existingUser, err := s.userRepo.GetByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLoginOrPassword
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(existingUser.Password), []byte(password)); err != nil {
		return nil, ErrLoginOrPassword
	}

	return s.issueTokens(ctx, existingUser.ID)
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
	userID, err := s.tokenRepo.GetUserID(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	// Удаляем старый токен
	if err := s.tokenRepo.Delete(ctx, refreshToken); err != nil {
		return nil, err
	}

	return s.issueTokens(ctx, userID)
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	return s.tokenRepo.Delete(ctx, refreshToken)
}

func (s *AuthService) issueTokens(ctx context.Context, userID uuid.UUID) (*TokenPair, error) {
	accessToken, err := token.GenerateAccessToken(userID, s.jwtSecret, s.accessTTL)
	if err != nil {
		return nil, err
	}

	refreshToken, err := token.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	if err := s.tokenRepo.Save(ctx, refreshToken, userID, s.refreshTTL); err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
