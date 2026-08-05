package api_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"auth-service/pkg/token"

	"github.com/gin-gonic/gin"
)

// ---------------------------------------------------------------------------
// POST /auth/refresh
// ---------------------------------------------------------------------------

func TestRefresh_ReturnsNewPair(t *testing.T) {

	router, _, refreshRepo, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "aria@example.com", "aria")

	rec := do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": signedIn.Refresh,
	}, nil)

	assertStatus(t, rec, http.StatusOK)

	body := decode(t, rec)

	newAccess, _ := body["access_token"].(string)
	newRefresh, _ := body["refresh_token"].(string)

	if newAccess == "" || newRefresh == "" {
		t.Fatalf("refresh did not return both tokens: %s", rec.Body.String())
	}

	if newRefresh == signedIn.Refresh {
		t.Error("the refresh token was reused; rotation is what makes theft detectable")
	}

	// The new access token has to work.
	rec = do(t, router, http.MethodGet, "/auth/me", nil, map[string]string{
		"Authorization": "Bearer " + newAccess,
	})

	assertStatus(t, rec, http.StatusOK)

	// Two rows: the spent one and its replacement, with only one usable.
	if refreshRepo.count() != 2 {
		t.Errorf("stored refresh tokens = %d, want 2", refreshRepo.count())
	}

	if refreshRepo.activeCount() != 1 {
		t.Errorf("active refresh tokens = %d, want 1", refreshRepo.activeCount())
	}
}

// TestRefresh_OldTokenStopsWorking is the rotation guarantee: once traded in,
// the previous refresh token is dead.
func TestRefresh_OldTokenStopsWorking(t *testing.T) {

	router, _, refreshRepo, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "brody@example.com", "brody")

	rec := do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": signedIn.Refresh,
	}, nil)
	assertStatus(t, rec, http.StatusOK)

	if !refreshRepo.isRevoked(token.Hash(signedIn.Refresh)) {
		t.Error("the spent refresh token was not revoked")
	}
}

// TestRefresh_ReuseRevokesEverySession covers the breach response: replaying a
// spent token means either the client or a thief has a copy, and since the
// server cannot tell which, every session is cut.
func TestRefresh_ReuseRevokesEverySession(t *testing.T) {

	router, _, refreshRepo, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "cleo@example.com", "cleo")

	// A second device signs in — a session that has nothing to do with the
	// stolen token.
	otherDevice := loginAs(t, router, "cleo@example.com", validPassword)

	rec := do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": signedIn.Refresh,
	}, nil)
	assertStatus(t, rec, http.StatusOK)

	rotated, _ := decode(t, rec)["refresh_token"].(string)

	// The attacker replays the token the legitimate client already spent.
	rec = do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": signedIn.Refresh,
	}, nil)

	assertStatus(t, rec, http.StatusUnauthorized)
	assertError(t, rec, "invalid or expired refresh token")

	if refreshRepo.activeCount() != 0 {
		t.Errorf("active refresh tokens = %d, want 0 — reuse must revoke every session", refreshRepo.activeCount())
	}

	// Both the rotated token and the untouched second device are now dead.
	for name, refresh := range map[string]string{
		"rotated token":        rotated,
		"other device's token": otherDevice.Refresh,
	} {
		rec = do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
			"refresh_token": refresh,
		}, nil)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s still works after reuse detection: status %d", name, rec.Code)
		}
	}
}

func TestRefresh_ExpiredToken(t *testing.T) {

	router, _, refreshRepo, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "dana@example.com", "dana")

	refreshRepo.expire(token.Hash(signedIn.Refresh))

	rec := do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": signedIn.Refresh,
	}, nil)

	assertStatus(t, rec, http.StatusUnauthorized)
	assertError(t, rec, "invalid or expired refresh token")
}

func TestRefresh_UnknownToken(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	registerAndLogin(t, router, "eli@example.com", "eli")

	rec := do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": "this-token-was-never-issued",
	}, nil)

	assertStatus(t, rec, http.StatusUnauthorized)

	// The same message as an expired or revoked token: which one it was must
	// not be observable.
	assertError(t, rec, "invalid or expired refresh token")
}

// TestRefresh_SuspendedAccount stops a disabled account from renewing itself.
func TestRefresh_SuspendedAccount(t *testing.T) {

	router, userRepo, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "faye@example.com", "faye")

	stored, err := userRepo.GetByEmail("faye@example.com")
	if err != nil {
		t.Fatalf("user lookup failed: %v", err)
	}

	stored.Status = "suspended"
	userRepo.insert(stored)

	rec := do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": signedIn.Refresh,
	}, nil)

	assertStatus(t, rec, http.StatusForbidden)
	assertError(t, rec, "account is not active")
}

// TestRefresh_NeedsNoAccessToken is the reason /auth/refresh sits outside the
// protected group: callers reach it precisely because their access token has
// expired.
func TestRefresh_NeedsNoAccessToken(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "gus@example.com", "gus")

	rec := do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": signedIn.Refresh,
	}, nil)

	if rec.Code == http.StatusUnauthorized {
		t.Fatal("/auth/refresh requires an access token, which defeats its purpose")
	}

	assertStatus(t, rec, http.StatusOK)
}

func TestRefresh_ValidationErrors(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	cases := []struct {
		name string
		body any
	}{
		{"empty object", map[string]string{}},
		{"malformed json", `{"refresh_token":`},
		{"empty token", map[string]string{"refresh_token": ""}},
	}

	for _, tc := range cases {

		t.Run(tc.name, func(t *testing.T) {

			rec := do(t, router, http.MethodPost, "/auth/refresh", tc.body, nil)

			assertStatus(t, rec, http.StatusBadRequest)
		})
	}
}

func TestRefresh_DatabaseFailure(t *testing.T) {

	router, _, refreshRepo, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "hana@example.com", "hana")

	refreshRepo.setFailure(errors.New("dial tcp 127.0.0.1:5432: connection refused"))

	rec := do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": signedIn.Refresh,
	}, nil)

	assertStatus(t, rec, http.StatusInternalServerError)
	assertError(t, rec, "internal server error")
}

// ---------------------------------------------------------------------------
// Storage of refresh tokens
// ---------------------------------------------------------------------------

// TestRefreshTokenIsStoredHashed checks the token never lands in the database
// in a form an attacker with a dump could replay.
func TestRefreshTokenIsStoredHashed(t *testing.T) {

	router, _, refreshRepo, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "iris@example.com", "iris")

	for _, stored := range refreshRepo.storedHashes() {

		if stored == signedIn.Refresh {
			t.Fatal("the raw refresh token was stored; a database dump would be replayable")
		}

		if len(stored) != 64 {
			t.Errorf("stored value %q is not a SHA-256 hex digest", stored)
		}
	}

	if !refreshRepo.has(token.Hash(signedIn.Refresh)) {
		t.Error("the issued token's hash is not in the store")
	}
}

// TestRefreshTokensAreUnique guards against a generator that repeats itself.
func TestRefreshTokensAreUnique(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	registerAndLogin(t, router, "jonas@example.com", "jonas")

	seen := map[string]bool{}

	for i := 0; i < 10; i++ {

		issued := loginAs(t, router, "jonas@example.com", validPassword).Refresh

		if seen[issued] {
			t.Fatalf("refresh token %q was issued twice", issued)
		}

		seen[issued] = true

		if len(issued) < 40 {
			t.Errorf("refresh token %q is shorter than expected for 32 random bytes", issued)
		}
	}
}

// ---------------------------------------------------------------------------
// POST /auth/logout and /auth/logout-all
// ---------------------------------------------------------------------------

func TestLogout_EndsThatSession(t *testing.T) {

	router, _, refreshRepo, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "kira@example.com", "kira")

	rec := do(t, router, http.MethodPost, "/auth/logout", map[string]string{
		"refresh_token": signedIn.Refresh,
	}, signedIn.bearer())

	assertStatus(t, rec, http.StatusOK)

	if !refreshRepo.isRevoked(token.Hash(signedIn.Refresh)) {
		t.Error("logout did not revoke the refresh token")
	}

	rec = do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": signedIn.Refresh,
	}, nil)

	assertStatus(t, rec, http.StatusUnauthorized)
}

// TestLogout_LeavesOtherSessionsAlone is why logout takes a refresh token in
// the body: signing out on a phone must not sign the same account out on a
// laptop.
func TestLogout_LeavesOtherSessionsAlone(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	phone := registerAndLogin(t, router, "liam@example.com", "liam")
	laptop := loginAs(t, router, "liam@example.com", validPassword)

	rec := do(t, router, http.MethodPost, "/auth/logout", map[string]string{
		"refresh_token": phone.Refresh,
	}, phone.bearer())
	assertStatus(t, rec, http.StatusOK)

	rec = do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": laptop.Refresh,
	}, nil)

	assertStatus(t, rec, http.StatusOK)
}

// TestLogout_CannotEndSomeoneElsesSession checks a caller cannot revoke a
// token that is not theirs, even while holding a valid access token.
func TestLogout_CannotEndSomeoneElsesSession(t *testing.T) {

	router, _, refreshRepo, _ := newTestServer(t)

	victim := registerAndLogin(t, router, "mona@example.com", "mona")
	attacker := registerAndLogin(t, router, "nate@example.com", "nate")

	rec := do(t, router, http.MethodPost, "/auth/logout", map[string]string{
		"refresh_token": victim.Refresh,
	}, attacker.bearer())

	// The response is deliberately indistinguishable from a real logout.
	assertStatus(t, rec, http.StatusOK)

	if refreshRepo.isRevoked(token.Hash(victim.Refresh)) {
		t.Fatal("one user revoked another user's session")
	}

	rec = do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": victim.Refresh,
	}, nil)

	assertStatus(t, rec, http.StatusOK)
}

// TestLogout_IsIdempotent covers a client retrying after a dropped response.
func TestLogout_IsIdempotent(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "omar@example.com", "omar")

	body := map[string]string{"refresh_token": signedIn.Refresh}

	assertStatus(t, do(t, router, http.MethodPost, "/auth/logout", body, signedIn.bearer()), http.StatusOK)
	assertStatus(t, do(t, router, http.MethodPost, "/auth/logout", body, signedIn.bearer()), http.StatusOK)
}

// TestLogout_UnknownTokenStillSucceeds keeps the endpoint from answering
// "did this token ever exist?".
func TestLogout_UnknownTokenStillSucceeds(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "pia@example.com", "pia")

	rec := do(t, router, http.MethodPost, "/auth/logout", map[string]string{
		"refresh_token": "never-issued-by-this-server",
	}, signedIn.bearer())

	assertStatus(t, rec, http.StatusOK)
}

func TestLogout_RequiresAccessToken(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "quill@example.com", "quill")

	rec := do(t, router, http.MethodPost, "/auth/logout", map[string]string{
		"refresh_token": signedIn.Refresh,
	}, nil)

	assertStatus(t, rec, http.StatusUnauthorized)
	assertError(t, rec, "missing authorization header")
}

func TestLogoutAll_EndsEverySession(t *testing.T) {

	router, _, refreshRepo, _ := newTestServer(t)

	phone := registerAndLogin(t, router, "rhea@example.com", "rhea")
	laptop := loginAs(t, router, "rhea@example.com", validPassword)
	tablet := loginAs(t, router, "rhea@example.com", validPassword)

	rec := do(t, router, http.MethodPost, "/auth/logout-all", nil, phone.bearer())

	assertStatus(t, rec, http.StatusOK)

	if refreshRepo.activeCount() != 0 {
		t.Errorf("active refresh tokens = %d, want 0", refreshRepo.activeCount())
	}

	for name, refresh := range map[string]string{
		"phone":  phone.Refresh,
		"laptop": laptop.Refresh,
		"tablet": tablet.Refresh,
	} {
		rec = do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
			"refresh_token": refresh,
		}, nil)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s session survived logout-all: status %d", name, rec.Code)
		}
	}
}

// TestLogoutAll_OnlyTouchesTheCaller checks the blast radius stops at the
// account that asked.
func TestLogoutAll_OnlyTouchesTheCaller(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	caller := registerAndLogin(t, router, "sami@example.com", "sami")
	bystander := registerAndLogin(t, router, "tess@example.com", "tess")

	assertStatus(t, do(t, router, http.MethodPost, "/auth/logout-all", nil, caller.bearer()), http.StatusOK)

	rec := do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": bystander.Refresh,
	}, nil)

	assertStatus(t, rec, http.StatusOK)
}

func TestLogoutAll_RequiresAccessToken(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	rec := do(t, router, http.MethodPost, "/auth/logout-all", nil, nil)

	assertStatus(t, rec, http.StatusUnauthorized)
}

// ---------------------------------------------------------------------------
// Sessions and the access token
// ---------------------------------------------------------------------------

// TestLogoutDoesNotKillTheAccessToken records a real limitation rather than a
// wish: access tokens are stateless, so revoking the refresh token cannot
// retract an access token that was already handed out. It stays usable until
// it expires, which is what JWT_ACCESS_EXPIRE is for. Only a deny-list or a
// per-request lookup would change that.
func TestLogoutDoesNotKillTheAccessToken(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "umar@example.com", "umar")

	assertStatus(t, do(t, router, http.MethodPost, "/auth/logout", map[string]string{
		"refresh_token": signedIn.Refresh,
	}, signedIn.bearer()), http.StatusOK)

	rec := do(t, router, http.MethodGet, "/auth/me", nil, signedIn.bearer())

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; the access token is expected to outlive logout "+
			"until JWT_ACCESS_EXPIRE. If this endpoint now checks a deny-list, "+
			"update this test", rec.Code)
	}
}

// TestEachLoginGetsItsOwnSession checks sessions are per sign-in, not shared.
func TestEachLoginGetsItsOwnSession(t *testing.T) {

	router, _, refreshRepo, _ := newTestServer(t)

	first := registerAndLogin(t, router, "vera@example.com", "vera")
	second := loginAs(t, router, "vera@example.com", validPassword)

	if first.Refresh == second.Refresh {
		t.Fatal("two sign-ins shared one refresh token")
	}

	if refreshRepo.activeCount() != 2 {
		t.Errorf("active refresh tokens = %d, want 2", refreshRepo.activeCount())
	}
}

// TestRefreshTokenIsNotAJWT documents the design choice: a JWT would be
// self-validating and therefore impossible to revoke, which is the one thing
// a refresh token has to support.
func TestRefreshTokenIsNotAJWT(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "wren@example.com", "wren")

	if strings.Count(signedIn.Refresh, ".") == 2 {
		t.Errorf("refresh token %q looks like a JWT; it must be opaque so it can be revoked", signedIn.Refresh)
	}
}

// ---------------------------------------------------------------------------
// Concurrency
// ---------------------------------------------------------------------------

// doConcurrent fires n identical requests at once and returns the recorders in
// completion order. It takes no *testing.T into the goroutines on purpose:
// t.Fatal may only be called from the goroutine running the test.
func doConcurrent(router *gin.Engine, n int, method, path string, body any) []*httptest.ResponseRecorder {

	encoded, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}

	recorders := make([]*httptest.ResponseRecorder, n)

	var start sync.WaitGroup
	var done sync.WaitGroup

	start.Add(1)

	for i := range recorders {

		done.Add(1)

		go func(slot int) {
			defer done.Done()

			req := httptest.NewRequest(method, path, bytes.NewReader(encoded))
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()

			// Line everyone up before releasing them, so the requests really
			// do overlap instead of trickling in one after another.
			start.Wait()

			router.ServeHTTP(rec, req)

			recorders[slot] = rec
		}(i)
	}

	start.Done()
	done.Wait()

	return recorders
}

// TestRefresh_ConcurrentUseOfSameToken is the regression test for the race
// found by manual test case TC-HARD-01.
//
// A refresh token is a one-shot credential: exactly one of N simultaneous
// attempts to spend it may succeed. Reading the row and then revoking it in a
// separate statement does not give that guarantee — every caller sees
// revoked = false before any of them writes, so they all proceed and the same
// token is spent many times. Measured on the real service, 9 runs out of 10
// handed out two usable tokens for one refresh token.
//
// That defeats the entire point of rotation: a stolen token used alongside the
// real one is supposed to collide and give the theft away.
func TestRefresh_ConcurrentUseOfSameToken(t *testing.T) {

	const attempts = 8

	router, _, refreshRepo, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "concurrent@example.com", "concurrent")

	// Force every request to read the row before any of them writes.
	refreshRepo.syncReads(attempts)

	recorders := doConcurrent(router, attempts, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": signedIn.Refresh,
	})

	granted := 0
	issued := map[string]bool{}

	for _, rec := range recorders {

		if rec.Code != http.StatusOK {
			continue
		}

		granted++

		var body map[string]any

		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("200 response is not JSON: %v", err)
		}

		if refresh, _ := body["refresh_token"].(string); refresh != "" {
			issued[refresh] = true
		}
	}

	if granted != 1 {
		t.Errorf("%d of %d concurrent refreshes succeeded, want exactly 1 — "+
			"the same refresh token was spent %d times", granted, attempts, granted)
	}

	if len(issued) > 1 {
		t.Errorf("%d different refresh tokens were handed out for one spent token", len(issued))
	}

	// Whatever the outcome, the token that was presented must be dead and at
	// most one session may remain.
	if !refreshRepo.isRevoked(token.Hash(signedIn.Refresh)) {
		t.Error("the presented refresh token is still usable after being spent")
	}

	if active := refreshRepo.activeCount(); active > 1 {
		t.Errorf("active sessions = %d, want at most 1", active)
	}
}

// TestRefresh_ConcurrentDoesNotDoubleIssue checks the narrower property on its
// own, because it is the one an attacker exploits: two callers must never both
// walk away with a working session from a single token.
func TestRefresh_ConcurrentDoesNotDoubleIssue(t *testing.T) {

	router, _, refreshRepo, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "doubleissue@example.com", "doubleissue")

	refreshRepo.syncReads(2)

	recorders := doConcurrent(router, 2, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": signedIn.Refresh,
	})

	working := 0

	for _, rec := range recorders {

		if rec.Code != http.StatusOK {
			continue
		}

		var body map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &body)

		refresh, _ := body["refresh_token"].(string)
		if refresh == "" {
			continue
		}

		// A token is only real if it can actually be spent.
		check := do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
			"refresh_token": refresh,
		}, nil)

		if check.Code == http.StatusOK {
			working++
		}
	}

	if working > 1 {
		t.Errorf("%d usable sessions came out of one refresh token, want at most 1", working)
	}
}
