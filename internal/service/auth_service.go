package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vitaly06/url-shortener-rest-api/internal/domain"
	"github.com/vitaly06/url-shortener-rest-api/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userR *repository.UserRepository) *AuthService {
	return &AuthService{
		userRepo: userR,
	}
}

var EmailAlreadyExists = errors.New("Пользователь с данной почтой уже существует")
var PasswordsNotCompare = errors.New("Пароли не совпадают")

func (s *AuthService) SignUp(email, password, repassword string) (*domain.User, error) {
	existingUser, _ := s.userRepo.GetByEmail(email)

	if existingUser != nil {
		return nil, EmailAlreadyExists
	}

	if password != repassword {
		return nil, PasswordsNotCompare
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
