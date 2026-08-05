package api_test

import (
	"sync"
	"time"

	"auth-service/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// fakeRefreshRepo is an in-memory stand-in for
// repository.RefreshTokenRepository.
type fakeRefreshRepo struct {
	mu sync.Mutex

	tokens map[uuid.UUID]*model.RefreshToken

	failWith error
}

func newFakeRefreshRepo() *fakeRefreshRepo {
	return &fakeRefreshRepo{
		tokens: make(map[uuid.UUID]*model.RefreshToken),
	}
}

func (r *fakeRefreshRepo) Create(rt *model.RefreshToken) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.failWith != nil {
		return r.failWith
	}

	if rt.ID == uuid.Nil {
		rt.ID = uuid.New()
	}

	rt.CreatedAt = time.Now()

	stored := *rt
	r.tokens[rt.ID] = &stored

	return nil
}

func (r *fakeRefreshRepo) GetByHash(hash string) (*model.RefreshToken, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.failWith != nil {
		return nil, r.failWith
	}

	for _, rt := range r.tokens {
		if rt.TokenHash == hash {
			found := *rt
			return &found, nil
		}
	}

	return nil, gorm.ErrRecordNotFound
}

func (r *fakeRefreshRepo) Revoke(id uuid.UUID) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.failWith != nil {
		return r.failWith
	}

	if rt, ok := r.tokens[id]; ok {
		rt.Revoked = true
	}

	return nil
}

func (r *fakeRefreshRepo) RevokeAllForUser(userID uuid.UUID) (int64, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.failWith != nil {
		return 0, r.failWith
	}

	var count int64

	for _, rt := range r.tokens {
		if rt.UserID == userID && !rt.Revoked {
			rt.Revoked = true
			count++
		}
	}

	return count, nil
}

func (r *fakeRefreshRepo) DeleteExpired(before time.Time) (int64, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.failWith != nil {
		return 0, r.failWith
	}

	var count int64

	for id, rt := range r.tokens {
		if rt.ExpiresAt.Before(before) {
			delete(r.tokens, id)
			count++
		}
	}

	return count, nil
}

// ---------------------------------------------------------------------------
// test helpers
// ---------------------------------------------------------------------------

// count reports how many tokens are stored.
func (r *fakeRefreshRepo) count() int {

	r.mu.Lock()
	defer r.mu.Unlock()

	return len(r.tokens)
}

// activeCount reports how many tokens are still usable.
func (r *fakeRefreshRepo) activeCount() int {

	r.mu.Lock()
	defer r.mu.Unlock()

	active := 0

	for _, rt := range r.tokens {
		if !rt.Revoked {
			active++
		}
	}

	return active
}

// isRevoked reports whether the token with this hash has been revoked.
func (r *fakeRefreshRepo) isRevoked(hash string) bool {

	r.mu.Lock()
	defer r.mu.Unlock()

	for _, rt := range r.tokens {
		if rt.TokenHash == hash {
			return rt.Revoked
		}
	}

	return false
}

// expire back-dates the token with this hash so it reads as expired.
func (r *fakeRefreshRepo) expire(hash string) {

	r.mu.Lock()
	defer r.mu.Unlock()

	for _, rt := range r.tokens {
		if rt.TokenHash == hash {
			rt.ExpiresAt = time.Now().Add(-time.Minute)
		}
	}
}

// has reports whether a token with this hash is stored.
func (r *fakeRefreshRepo) has(hash string) bool {

	r.mu.Lock()
	defer r.mu.Unlock()

	for _, rt := range r.tokens {
		if rt.TokenHash == hash {
			return true
		}
	}

	return false
}

// storedHashes returns every hash currently held, to assert that the raw
// token never reaches the database.
func (r *fakeRefreshRepo) storedHashes() []string {

	r.mu.Lock()
	defer r.mu.Unlock()

	hashes := make([]string, 0, len(r.tokens))

	for _, rt := range r.tokens {
		hashes = append(hashes, rt.TokenHash)
	}

	return hashes
}

func (r *fakeRefreshRepo) setFailure(err error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	r.failWith = err
}
