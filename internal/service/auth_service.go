package service

import (
	"errors"
	"strings"

	"auth-service/internal/config"
	"auth-service/internal/model"
	"auth-service/internal/repository"
	"auth-service/internal/service/dto"
	"auth-service/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Sentinel errors let the handler pick an HTTP status without string
// matching, and keep "wrong email" and "wrong password" indistinguishable to
// the caller so the endpoint cannot be used to enumerate accounts.
var (
	ErrEmailTaken       = errors.New("email already registered")
	ErrUsernameTaken    = errors.New("username already taken")
	ErrInvalidLogin     = errors.New("invalid email or password")
	ErrAccountNotActive = errors.New("account is not active")
)

const statusActive = "active"

type AuthService interface {
	Register(req dto.RegisterRequest) (*model.User, error)
	Login(req dto.LoginRequest) (*dto.LoginResponse, error)
}

type authService struct {
	userRepo repository.UserRepository
	cfg      *config.Config
}

func NewAuthService(
	userRepo repository.UserRepository,
	cfg *config.Config,
) AuthService {
	return &authService{
		userRepo: userRepo,
		cfg:      cfg,
	}
}

func (s *authService) Register(req dto.RegisterRequest) (*model.User, error) {
	email := normalizeEmail(req.Email)
	username := strings.TrimSpace(req.Username)

	if err := s.assertEmailFree(email); err != nil {
		return nil, err
	}

	if err := s.assertUsernameFree(username); err != nil {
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
		Email:        email,
		Username:     username,
		PasswordHash: string(hash),
		Status:       statusActive,
	}

	if err := s.userRepo.Create(user); err != nil {
		// The checks above are advisory only — two concurrent registrations
		// can both pass them, so the unique index is the real guard.
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	return user, nil
}

func (s *authService) Login(req dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := s.userRepo.GetByEmail(normalizeEmail(req.Email))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidLogin
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(req.Password),
	); err != nil {
		return nil, ErrInvalidLogin
	}

	// A disabled account must not be able to mint a token.
	if user.Status != statusActive {
		return nil, ErrAccountNotActive
	}

	token, err := jwt.GenerateAccessToken(
		user.ID.String(),
		user.Email,
		s.cfg.JWTSecret,
		s.cfg.JWTAccessExpire,
	)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s.cfg.JWTAccessExpire.Seconds()),
	}, nil
}

func (s *authService) assertEmailFree(email string) error {
	_, err := s.userRepo.GetByEmail(email)

	switch {
	case err == nil:
		return ErrEmailTaken
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil
	default:
		return err
	}
}

func (s *authService) assertUsernameFree(username string) error {
	_, err := s.userRepo.GetByUsername(username)

	switch {
	case err == nil:
		return ErrUsernameTaken
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil
	default:
		return err
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
