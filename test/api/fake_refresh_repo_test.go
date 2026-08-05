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

	// barrier holds callers inside GetByHash until readersWanted of them have
	// arrived. See syncReads.
	barrier       chan struct{}
	readersWanted int
	readersSeen   int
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

	if r.failWith != nil {
		err := r.failWith
		r.mu.Unlock()
		return nil, err
	}

	var found *model.RefreshToken

	for _, rt := range r.tokens {
		if rt.TokenHash == hash {
			copied := *rt
			found = &copied
			break
		}
	}

	gate := r.arriveAtBarrierLocked()

	r.mu.Unlock()

	waitForBarrier(gate)

	if found == nil {
		return nil, gorm.ErrRecordNotFound
	}

	return found, nil
}

// arriveAtBarrierLocked records that one reader has read the row and returns
// the channel it must wait on, or nil when no barrier is armed. The caller
// must hold r.mu and must release it before waiting.
func (r *fakeRefreshRepo) arriveAtBarrierLocked() chan struct{} {

	gate := r.barrier

	if gate == nil {
		return nil
	}

	r.readersSeen++

	if r.readersSeen >= r.readersWanted {
		close(gate)
		r.barrier = nil
	}

	return gate
}

func waitForBarrier(gate chan struct{}) {

	if gate == nil {
		return
	}

	// The timeout keeps a wrong expectation from hanging the whole test run.
	select {
	case <-gate:
	case <-time.After(5 * time.Second):
	}
}

// syncReads makes the next n GetByHash calls wait for one another before any
// of them returns.
//
// It turns a timing-dependent race into a deterministic test. The flaw being
// checked needs every caller to read the row before any caller writes to it;
// without this, whether that interleaving happens is up to the scheduler, and
// a test that only fails sometimes is worse than no test at all.
func (r *fakeRefreshRepo) syncReads(n int) {

	r.mu.Lock()
	defer r.mu.Unlock()

	r.barrier = make(chan struct{})
	r.readersWanted = n
	r.readersSeen = 0
}

func (r *fakeRefreshRepo) Revoke(id uuid.UUID) (bool, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.failWith != nil {
		return false, r.failWith
	}

	rt, ok := r.tokens[id]

	if !ok || rt.Revoked {
		return false, nil
	}

	rt.Revoked = true

	// Holding the mutex across the check and the write is what makes this the
	// equivalent of the single conditional UPDATE the real repository issues.
	return true, nil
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
