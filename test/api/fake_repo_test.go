package api_test

import (
	"strings"
	"sync"
	"time"

	"auth-service/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// fakeUserRepo is an in-memory stand-in for repository.UserRepository so the
// API tests can exercise the real handler + service + middleware stack without
// a PostgreSQL instance.
//
// It mirrors the two guarantees the real table gives us: UUIDs are assigned on
// insert (model.User.BeforeCreate), and the unique indexes on email/username
// reject duplicates with gorm.ErrDuplicatedKey.
type fakeUserRepo struct {
	mu sync.Mutex

	users map[uuid.UUID]*model.User

	// failWith, when set, is returned by every method. It lets a test simulate
	// the database being unreachable.
	failWith error

	// raceWith, when set, is inserted at the start of the next Create call. It
	// reproduces the register race the service guards against: two requests
	// both pass the "is this email free?" check, and the unique index rejects
	// the loser with gorm.ErrDuplicatedKey.
	raceWith *model.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{
		users: make(map[uuid.UUID]*model.User),
	}
}

func (r *fakeUserRepo) Create(user *model.User) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.failWith != nil {
		return r.failWith
	}

	if competitor := r.raceWith; competitor != nil {
		r.raceWith = nil
		r.storeLocked(competitor)
	}

	// gorm assigns the UUID in model.User.BeforeCreate; without gorm we do it here.
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}

	for _, existing := range r.users {

		if strings.EqualFold(existing.Email, user.Email) {
			return gorm.ErrDuplicatedKey
		}

		if user.Username != "" && strings.EqualFold(existing.Username, user.Username) {
			return gorm.ErrDuplicatedKey
		}
	}

	r.storeLocked(user)

	return nil
}

// storeLocked writes a user into the map. The caller must hold r.mu.
func (r *fakeUserRepo) storeLocked(user *model.User) {

	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}

	now := time.Now()

	if user.CreatedAt.IsZero() {
		user.CreatedAt = now
	}

	user.UpdatedAt = now

	stored := *user
	r.users[user.ID] = &stored
}

func (r *fakeUserRepo) GetByID(id uuid.UUID) (*model.User, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.failWith != nil {
		return nil, r.failWith
	}

	user, ok := r.users[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}

	found := *user

	return &found, nil
}

func (r *fakeUserRepo) GetByEmail(email string) (*model.User, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.failWith != nil {
		return nil, r.failWith
	}

	for _, user := range r.users {
		if user.Email == email {
			found := *user
			return &found, nil
		}
	}

	return nil, gorm.ErrRecordNotFound
}

func (r *fakeUserRepo) GetByUsername(username string) (*model.User, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.failWith != nil {
		return nil, r.failWith
	}

	for _, user := range r.users {
		if user.Username == username {
			found := *user
			return &found, nil
		}
	}

	return nil, gorm.ErrRecordNotFound
}

func (r *fakeUserRepo) Update(user *model.User) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.failWith != nil {
		return r.failWith
	}

	r.storeLocked(user)

	return nil
}

// insert stores a user directly, bypassing the service layer.
func (r *fakeUserRepo) insert(user *model.User) {

	r.mu.Lock()
	defer r.mu.Unlock()

	r.storeLocked(user)
}

// deleteAll empties the table, to test a token whose account is gone.
func (r *fakeUserRepo) deleteAll() {

	r.mu.Lock()
	defer r.mu.Unlock()

	r.users = make(map[uuid.UUID]*model.User)
}

// count reports how many users are currently stored.
func (r *fakeUserRepo) count() int {

	r.mu.Lock()
	defer r.mu.Unlock()

	return len(r.users)
}

// setFailure makes every subsequent repository call return err.
func (r *fakeUserRepo) setFailure(err error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	r.failWith = err
}

// raceOnNextCreate makes the next Create call find competitor already stored,
// so it loses to the unique index.
func (r *fakeUserRepo) raceOnNextCreate(competitor *model.User) {

	r.mu.Lock()
	defer r.mu.Unlock()

	r.raceWith = competitor
}
