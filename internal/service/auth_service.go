package service

import (
	"errors"
	"log"
	"strings"
	"time"

	"auth-service/internal/config"
	"auth-service/internal/model"
	"auth-service/internal/repository"
	"auth-service/internal/service/dto"
	"auth-service/pkg/jwt"
	"auth-service/pkg/token"

	"github.com/google/uuid"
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

	// ErrInvalidSession covers every way a refresh token can fail — unknown,
	// expired, revoked, or belonging to a deleted user. They are one error on
	// purpose: telling a caller which one it was reveals whether a guessed
	// token ever existed.
	ErrInvalidSession = errors.New("invalid or expired refresh token")

	ErrWrongPassword = errors.New("current password is incorrect")
	ErrUserNotFound  = errors.New("user no longer exists")

	// ErrPasswordTooLong exists because the DTO cannot express this rule.
	// binding:"max=72" counts characters, while bcrypt refuses anything over
	// 72 *bytes* — so a 72-character accented password is 120 bytes, passes
	// validation, and then fails inside the hash function.
	ErrPasswordTooLong = errors.New("password must be at most 72 bytes; accented and non-Latin characters take more than one byte each")
)

// maxPasswordBytes is bcrypt's hard ceiling, not a policy choice.
const maxPasswordBytes = 72

const statusActive = "active"

type AuthService interface {
	Register(req dto.RegisterRequest) (*model.User, error)
	Login(req dto.LoginRequest) (*dto.LoginResponse, error)

	Refresh(req dto.RefreshRequest) (*dto.LoginResponse, error)
	Logout(userID string, req dto.LogoutRequest) error
	LogoutAll(userID string) error

	Profile(userID string) (*dto.ProfileResponse, error)
	UpdateProfile(userID string, req dto.UpdateProfileRequest) (*dto.ProfileResponse, error)
	ChangePassword(userID string, req dto.ChangePasswordRequest) error
}

type authService struct {
	userRepo    repository.UserRepository
	refreshRepo repository.RefreshTokenRepository
	cfg         *config.Config
}

func NewAuthService(
	userRepo repository.UserRepository,
	refreshRepo repository.RefreshTokenRepository,
	cfg *config.Config,
) AuthService {
	return &authService{
		userRepo:    userRepo,
		refreshRepo: refreshRepo,
		cfg:         cfg,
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

	if len(req.Password) > maxPasswordBytes {
		return nil, ErrPasswordTooLong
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

	now := time.Now()
	user.LastLoginAt = &now

	// A failed bookkeeping write must not cost the user their login, so this
	// is logged rather than returned.
	if err := s.userRepo.Update(user); err != nil {
		log.Printf("could not record last_login_at for %s: %v", user.ID, err)
	}

	return s.issueSession(user)
}

// Refresh trades a refresh token for a new pair and retires the old one.
//
// Rotation is what makes a stolen refresh token detectable: the legitimate
// client and the thief cannot both use the same token, so the second use
// arrives at an already-revoked row and gives the theft away.
func (s *authService) Refresh(req dto.RefreshRequest) (*dto.LoginResponse, error) {
	stored, err := s.refreshRepo.GetByHash(token.Hash(req.RefreshToken))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidSession
		}
		return nil, err
	}

	if stored.Revoked {
		// Someone is replaying a token that was already spent. Which side is
		// the attacker is unknowable, so every session of this user is cut and
		// they are made to sign in again.
		revoked, err := s.refreshRepo.RevokeAllForUser(stored.UserID)
		if err != nil {
			return nil, err
		}

		log.Printf(
			"refresh token reuse detected for user %s, revoked %d session(s)",
			stored.UserID,
			revoked,
		)

		return nil, ErrInvalidSession
	}

	if time.Now().After(stored.ExpiresAt) {
		return nil, ErrInvalidSession
	}

	user, err := s.userRepo.GetByID(stored.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidSession
		}
		return nil, err
	}

	if user.Status != statusActive {
		return nil, ErrAccountNotActive
	}

	// Spending the token is a conditional update, so of several requests
	// arriving together exactly one can win. Doing the check in Go and the
	// write afterwards would let them all pass, and the same token would buy
	// several sessions — the very thing rotation is supposed to prevent.
	won, err := s.refreshRepo.Revoke(stored.ID)
	if err != nil {
		return nil, err
	}

	if !won {
		// Another request spent this token between our read and our write.
		// Unlike the branch above, this is not treated as a breach: the two
		// uses overlapped rather than being separated in time, which is what a
		// client retrying over a flaky connection looks like. The loser is
		// simply refused, and the winner's session stands. Revoking everything
		// here would sign users out for double-submitting a request.
		return nil, ErrInvalidSession
	}

	return s.issueSession(user)
}

// Logout ends one session. It succeeds even when the token is unknown or
// already spent: logging out is not an oracle for whether a token was real,
// and a client retrying a logout should not see a failure.
func (s *authService) Logout(userID string, req dto.LogoutRequest) error {
	id, err := uuid.Parse(userID)
	if err != nil {
		return ErrUserNotFound
	}

	stored, err := s.refreshRepo.GetByHash(token.Hash(req.RefreshToken))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}

	// Presenting someone else's refresh token must not end their session.
	if stored.UserID != id || stored.Revoked {
		return nil
	}

	// The boolean is ignored: losing the race means someone else already ended
	// this session, which is the outcome the caller asked for.
	_, err = s.refreshRepo.Revoke(stored.ID)

	return err
}

// LogoutAll ends every session of the caller, for "sign out everywhere".
func (s *authService) LogoutAll(userID string) error {
	id, err := uuid.Parse(userID)
	if err != nil {
		return ErrUserNotFound
	}

	_, err = s.refreshRepo.RevokeAllForUser(id)

	return err
}

// Profile reads the account from the database on every call. Rebuilding it
// from the access token's claims would be cheaper but would let a suspended,
// renamed or deleted account keep answering with stale data until the token
// expired.
func (s *authService) Profile(userID string) (*dto.ProfileResponse, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return nil, err
	}

	return toProfile(user), nil
}

func (s *authService) UpdateProfile(
	userID string,
	req dto.UpdateProfileRequest,
) (*dto.ProfileResponse, error) {

	user, err := s.loadActiveUser(userID)
	if err != nil {
		return nil, err
	}

	// Nil means "field not sent, leave it alone"; a pointer to "" means
	// "clear it".
	if req.FullName != nil {
		user.FullName = strings.TrimSpace(*req.FullName)
	}

	if req.AvatarURL != nil {
		user.AvatarURL = strings.TrimSpace(*req.AvatarURL)
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return toProfile(user), nil
}

// ChangePassword rotates the password and cuts every existing session.
//
// Signing the other sessions out is the point of the operation: someone who
// changes their password usually believes it is compromised, and leaving the
// attacker's refresh token working would defeat the change.
func (s *authService) ChangePassword(userID string, req dto.ChangePasswordRequest) error {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(req.CurrentPassword),
	); err != nil {
		return ErrWrongPassword
	}

	if len(req.NewPassword) > maxPasswordBytes {
		return ErrPasswordTooLong
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(req.NewPassword),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hash)

	if err := s.userRepo.Update(user); err != nil {
		return err
	}

	_, err = s.refreshRepo.RevokeAllForUser(user.ID)

	return err
}

// issueSession mints an access token and a fresh refresh token for a user.
func (s *authService) issueSession(user *model.User) (*dto.LoginResponse, error) {
	access, err := jwt.GenerateAccessToken(
		user.ID.String(),
		user.Email,
		s.cfg.JWTSecret,
		s.cfg.JWTAccessExpire,
	)
	if err != nil {
		return nil, err
	}

	raw, hash, err := token.Generate()
	if err != nil {
		return nil, err
	}

	refresh := &model.RefreshToken{
		UserID:    user.ID,
		TokenHash: hash,
		ExpiresAt: time.Now().Add(s.cfg.JWTRefreshExpire),
	}

	if err := s.refreshRepo.Create(refresh); err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		AccessToken:      access,
		RefreshToken:     raw,
		TokenType:        "Bearer",
		ExpiresIn:        int64(s.cfg.JWTAccessExpire.Seconds()),
		RefreshExpiresIn: int64(s.cfg.JWTRefreshExpire.Seconds()),
	}, nil
}

// loadActiveUser resolves the id carried by a valid access token and refuses
// accounts that are gone or no longer active.
func (s *authService) loadActiveUser(userID string) (*model.User, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	user, err := s.userRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	if user.Status != statusActive {
		return nil, ErrAccountNotActive
	}

	return user, nil
}

func toProfile(user *model.User) *dto.ProfileResponse {
	return &dto.ProfileResponse{
		ID:          user.ID.String(),
		Email:       user.Email,
		Username:    user.Username,
		FullName:    user.FullName,
		AvatarURL:   user.AvatarURL,
		Status:      user.Status,
		LastLoginAt: user.LastLoginAt,
		CreatedAt:   user.CreatedAt,
	}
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
