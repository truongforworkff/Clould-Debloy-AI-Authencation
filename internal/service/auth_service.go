package service

import (
	"errors"

	"auth-service/internal/config"
	"auth-service/internal/model"
	"auth-service/internal/repository"
	"auth-service/internal/service/dto"
	"auth-service/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"


)

type AuthService interface {
	Register(req dto.RegisterRequest) (*model.User, error)

	Login(req dto.LoginRequest) (*dto.LoginResponse, error)
}

type authService struct {
	userRepo repository.UserRepository
	cfg      *config.Config
}

// Login implements [AuthService].


func NewAuthService(
	userRepo repository.UserRepository,
	cfg *config.Config,
) AuthService {
	return &authService{
		userRepo: userRepo,
		cfg:      cfg,
	}
}

func (s *authService) Register(
	req dto.RegisterRequest,
) (*model.User, error) {

	_, err := s.userRepo.GetByEmail(req.Email)

	if err == nil {
		return nil, errors.New("email already exists")
	}

	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, err
	}

	user := &model.User{
		Email:        req.Email,
		Username:     req.Username,
		PasswordHash: string(hash),
		Status:       "active",
	}

	err = s.userRepo.Create(user)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) Login(
	req dto.LoginRequest,
) (*dto.LoginResponse, error) {

	user, err := s.userRepo.GetByEmail(req.Email)

	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(req.Password),
	)

	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	token, err := jwt.GenerateAccessToken(
		user.ID.String(),
		user.Email,
		s.cfg.JWTSecret,
	)

	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
	}, nil
}
