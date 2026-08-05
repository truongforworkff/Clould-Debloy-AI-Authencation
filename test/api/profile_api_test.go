package api_test

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// PATCH /auth/me
// ---------------------------------------------------------------------------

func TestUpdateProfile_SetsFields(t *testing.T) {

	router, userRepo, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "ada@example.com", "ada")

	rec := do(t, router, http.MethodPatch, "/auth/me", map[string]string{
		"full_name":  "Ada Lovelace",
		"avatar_url": "https://example.com/ada.png",
	}, signedIn.bearer())

	assertStatus(t, rec, http.StatusOK)

	body := decode(t, rec)

	if body["full_name"] != "Ada Lovelace" {
		t.Errorf("full_name = %v, want Ada Lovelace", body["full_name"])
	}

	if body["avatar_url"] != "https://example.com/ada.png" {
		t.Errorf("avatar_url = %v", body["avatar_url"])
	}

	// The change has to survive in storage, not just in the response.
	stored, err := userRepo.GetByEmail("ada@example.com")
	if err != nil {
		t.Fatalf("user lookup failed: %v", err)
	}

	if stored.FullName != "Ada Lovelace" {
		t.Errorf("stored full_name = %q, want Ada Lovelace", stored.FullName)
	}
}

// TestUpdateProfile_OmittedFieldsAreUntouched is why the DTO uses pointers:
// a PATCH that mentions one field must not blank the others.
func TestUpdateProfile_OmittedFieldsAreUntouched(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "brian@example.com", "brian")

	assertStatus(t, do(t, router, http.MethodPatch, "/auth/me", map[string]string{
		"full_name":  "Brian Kernighan",
		"avatar_url": "https://example.com/brian.png",
	}, signedIn.bearer()), http.StatusOK)

	rec := do(t, router, http.MethodPatch, "/auth/me", map[string]string{
		"full_name": "B. Kernighan",
	}, signedIn.bearer())

	assertStatus(t, rec, http.StatusOK)

	body := decode(t, rec)

	if body["full_name"] != "B. Kernighan" {
		t.Errorf("full_name = %v, want B. Kernighan", body["full_name"])
	}

	if body["avatar_url"] != "https://example.com/brian.png" {
		t.Errorf("avatar_url = %v — an omitted field was cleared", body["avatar_url"])
	}
}

// TestUpdateProfile_EmptyStringClears is the other half of the pointer
// decision: sending "" is an instruction, not an omission.
func TestUpdateProfile_EmptyStringClears(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "carla@example.com", "carla")

	assertStatus(t, do(t, router, http.MethodPatch, "/auth/me", map[string]string{
		"full_name": "Carla Meninsky",
	}, signedIn.bearer()), http.StatusOK)

	rec := do(t, router, http.MethodPatch, "/auth/me", map[string]string{
		"full_name": "",
	}, signedIn.bearer())

	assertStatus(t, rec, http.StatusOK)

	if got := decode(t, rec)["full_name"]; got != "" {
		t.Errorf("full_name = %v, want it cleared", got)
	}
}

func TestUpdateProfile_TrimsWhitespace(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "dennis@example.com", "dennis")

	rec := do(t, router, http.MethodPatch, "/auth/me", map[string]string{
		"full_name": "   Dennis Ritchie   ",
	}, signedIn.bearer())

	assertStatus(t, rec, http.StatusOK)

	if got := decode(t, rec)["full_name"]; got != "Dennis Ritchie" {
		t.Errorf("full_name = %q, want it trimmed", got)
	}
}

// TestUpdateProfile_CannotChangeIdentityFields checks the endpoint only
// touches the two fields it owns. Email and username are unique keys and
// changing them needs its own flow, so a PATCH that mentions them must be
// ignored rather than quietly succeed.
func TestUpdateProfile_CannotChangeIdentityFields(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "edsger@example.com", "edsger")

	rec := do(t, router, http.MethodPatch, "/auth/me", map[string]string{
		"email":    "someone-else@example.com",
		"username": "hijacked",
		"status":   "admin",
		"id":       "00000000-0000-0000-0000-000000000000",
	}, signedIn.bearer())

	assertStatus(t, rec, http.StatusOK)

	body := decode(t, rec)

	if body["email"] != "edsger@example.com" {
		t.Errorf("email = %v — PATCH /auth/me changed the account's email", body["email"])
	}

	if body["username"] != "edsger" {
		t.Errorf("username = %v — PATCH /auth/me changed the username", body["username"])
	}

	if body["status"] != "active" {
		t.Errorf("status = %v — PATCH /auth/me changed the account status", body["status"])
	}

	if body["id"] != signedIn.UserID {
		t.Errorf("id = %v, want %v", body["id"], signedIn.UserID)
	}
}

func TestUpdateProfile_ValidationErrors(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "grace@example.com", "grace")

	cases := []struct {
		name string
		body any
	}{
		{"malformed json", `{"full_name":`},
		{"full name too long", map[string]string{"full_name": strings.Repeat("n", 256)}},
		{"avatar url too long", map[string]string{"avatar_url": strings.Repeat("u", 2049)}},
	}

	for _, tc := range cases {

		t.Run(tc.name, func(t *testing.T) {

			rec := do(t, router, http.MethodPatch, "/auth/me", tc.body, signedIn.bearer())

			assertStatus(t, rec, http.StatusBadRequest)
		})
	}
}

func TestUpdateProfile_RequiresAccessToken(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	rec := do(t, router, http.MethodPatch, "/auth/me", map[string]string{
		"full_name": "Nobody",
	}, nil)

	assertStatus(t, rec, http.StatusUnauthorized)
}

func TestUpdateProfile_SuspendedAccount(t *testing.T) {

	router, userRepo, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "hedy@example.com", "hedy")

	stored, err := userRepo.GetByEmail("hedy@example.com")
	if err != nil {
		t.Fatalf("user lookup failed: %v", err)
	}

	stored.Status = "suspended"
	userRepo.insert(stored)

	rec := do(t, router, http.MethodPatch, "/auth/me", map[string]string{
		"full_name": "Hedy Lamarr",
	}, signedIn.bearer())

	assertStatus(t, rec, http.StatusForbidden)
}

// ---------------------------------------------------------------------------
// POST /auth/change-password
// ---------------------------------------------------------------------------

const newPassword = "BrandNewSecret456!"

func TestChangePassword_Succeeds(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "ivan@example.com", "ivan")

	rec := do(t, router, http.MethodPost, "/auth/change-password", map[string]string{
		"current_password": validPassword,
		"new_password":     newPassword,
	}, signedIn.bearer())

	assertStatus(t, rec, http.StatusOK)

	// The new password works.
	loginAs(t, router, "ivan@example.com", newPassword)

	// The old one does not.
	rec = do(t, router, http.MethodPost, "/auth/login", map[string]string{
		"email":    "ivan@example.com",
		"password": validPassword,
	}, nil)

	assertStatus(t, rec, http.StatusUnauthorized)
}

// TestChangePassword_RevokesEverySession is the point of the operation:
// someone changing their password usually believes it leaked, so leaving an
// attacker's refresh token alive would defeat the change.
func TestChangePassword_RevokesEverySession(t *testing.T) {

	router, _, refreshRepo, _ := newTestServer(t)

	phone := registerAndLogin(t, router, "jane@example.com", "jane")
	laptop := loginAs(t, router, "jane@example.com", validPassword)

	rec := do(t, router, http.MethodPost, "/auth/change-password", map[string]string{
		"current_password": validPassword,
		"new_password":     newPassword,
	}, phone.bearer())

	assertStatus(t, rec, http.StatusOK)

	if refreshRepo.activeCount() != 0 {
		t.Errorf("active refresh tokens = %d, want 0", refreshRepo.activeCount())
	}

	for name, refresh := range map[string]string{
		"the session that changed it": phone.Refresh,
		"the other device":            laptop.Refresh,
	} {
		rec = do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
			"refresh_token": refresh,
		}, nil)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s survived the password change: status %d", name, rec.Code)
		}
	}
}

func TestChangePassword_WrongCurrentPassword(t *testing.T) {

	router, _, refreshRepo, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "karl@example.com", "karl")

	rec := do(t, router, http.MethodPost, "/auth/change-password", map[string]string{
		"current_password": "not-the-current-one",
		"new_password":     newPassword,
	}, signedIn.bearer())

	assertStatus(t, rec, http.StatusUnauthorized)
	assertError(t, rec, "current password is incorrect")

	// A failed attempt must not sign anyone out.
	if refreshRepo.activeCount() != 1 {
		t.Errorf("active refresh tokens = %d, want 1", refreshRepo.activeCount())
	}

	// And the old password still works.
	loginAs(t, router, "karl@example.com", validPassword)
}

func TestChangePassword_ValidationErrors(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "lena@example.com", "lena")

	cases := []struct {
		name string
		body any
	}{
		{"empty object", map[string]string{}},
		{"malformed json", `{"current_password":`},
		{"missing current", map[string]string{"new_password": newPassword}},
		{"missing new", map[string]string{"current_password": validPassword}},
		{"new password too short", map[string]string{
			"current_password": validPassword, "new_password": "short",
		}},
		{"new password over bcrypt limit", map[string]string{
			"current_password": validPassword, "new_password": strings.Repeat("p", 73),
		}},
	}

	for _, tc := range cases {

		t.Run(tc.name, func(t *testing.T) {

			rec := do(t, router, http.MethodPost, "/auth/change-password", tc.body, signedIn.bearer())

			assertStatus(t, rec, http.StatusBadRequest)
		})
	}
}

func TestChangePassword_RequiresAccessToken(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	registerAndLogin(t, router, "mira@example.com", "mira")

	rec := do(t, router, http.MethodPost, "/auth/change-password", map[string]string{
		"current_password": validPassword,
		"new_password":     newPassword,
	}, nil)

	assertStatus(t, rec, http.StatusUnauthorized)
	assertError(t, rec, "missing authorization header")
}

func TestChangePassword_DatabaseFailure(t *testing.T) {

	router, userRepo, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "noor@example.com", "noor")

	userRepo.setFailure(errors.New("dial tcp 127.0.0.1:5432: connection refused"))

	rec := do(t, router, http.MethodPost, "/auth/change-password", map[string]string{
		"current_password": validPassword,
		"new_password":     newPassword,
	}, signedIn.bearer())

	assertStatus(t, rec, http.StatusInternalServerError)
	assertError(t, rec, "internal server error")
}

// ---------------------------------------------------------------------------
// LastLoginAt
// ---------------------------------------------------------------------------

// TestLoginRecordsLastLoginAt covers the column that was migrated but never
// written to before this change.
func TestLoginRecordsLastLoginAt(t *testing.T) {

	router, userRepo, _, _ := newTestServer(t)

	rec := do(t, router, http.MethodPost, "/auth/register",
		registerPayload("olive@example.com", "olive"), nil)
	assertStatus(t, rec, http.StatusCreated)

	fresh, err := userRepo.GetByEmail("olive@example.com")
	if err != nil {
		t.Fatalf("user lookup failed: %v", err)
	}

	if fresh.LastLoginAt != nil {
		t.Error("last_login_at is set before the first sign-in")
	}

	loginAs(t, router, "olive@example.com", validPassword)

	after, err := userRepo.GetByEmail("olive@example.com")
	if err != nil {
		t.Fatalf("user lookup failed: %v", err)
	}

	if after.LastLoginAt == nil {
		t.Fatal("last_login_at was not recorded on sign-in")
	}

	first := *after.LastLoginAt

	loginAs(t, router, "olive@example.com", validPassword)

	latest, err := userRepo.GetByEmail("olive@example.com")
	if err != nil {
		t.Fatalf("user lookup failed: %v", err)
	}

	if latest.LastLoginAt.Before(first) {
		t.Error("last_login_at went backwards on the second sign-in")
	}
}

// ---------------------------------------------------------------------------
// Độ dài mật khẩu tính theo byte
// ---------------------------------------------------------------------------

// multiByteWord is 3 characters and 6 bytes: Vietnamese, Chinese, emoji and
// most non-Latin scripts all behave this way.
const multiByteWord = "Mật"

// TestRegister_MultiBytePasswordIsRejectedCleanly is the regression test for
// the bug found by manual test case TC-HARD-02.
//
// The binding tag max=72 counts runes; bcrypt's ceiling is 72 *bytes*. A
// 72-character Vietnamese password is 120 bytes, so it sails through
// validation and then fails inside the hash function, which the handler can
// only report as 500. A user who picks an accented password gets told the
// server is broken instead of being told their password is too long — and
// every attempt writes a scary line into the error log.
func TestRegister_MultiBytePasswordIsRejectedCleanly(t *testing.T) {

	router, repo, _, _ := newTestServer(t)

	password := strings.Repeat(multiByteWord, 24) // 72 ký tự, 120 byte

	if len([]rune(password)) != 72 {
		t.Fatalf("test data is wrong: %d runes, want 72", len([]rune(password)))
	}

	if len(password) <= 72 {
		t.Fatalf("test data is wrong: %d bytes, want more than 72", len(password))
	}

	rec := do(t, router, http.MethodPost, "/auth/register", map[string]string{
		"email":    "multibyte@example.com",
		"username": "multibyte",
		"password": password,
	}, nil)

	if rec.Code == http.StatusInternalServerError {
		t.Fatalf("status = 500 — a password that is too long for bcrypt must be "+
			"rejected as a client error, not reported as a server fault (body: %s)",
			rec.Body.String())
	}

	assertStatus(t, rec, http.StatusBadRequest)

	if repo.count() != 0 {
		t.Errorf("stored users = %d, want 0", repo.count())
	}
}

// TestRegister_MultiBytePasswordWithinLimit checks the fix does not go too far
// the other way: accented passwords must still be allowed while they fit.
func TestRegister_MultiBytePasswordWithinLimit(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	password := strings.Repeat(multiByteWord, 10) // 30 ký tự, 60 byte

	if len(password) > 72 {
		t.Fatalf("test data is wrong: %d bytes, want 72 or fewer", len(password))
	}

	rec := do(t, router, http.MethodPost, "/auth/register", map[string]string{
		"email":    "accented@example.com",
		"username": "accented",
		"password": password,
	}, nil)

	assertStatus(t, rec, http.StatusCreated)

	// And it has to work for signing in afterwards.
	rec = do(t, router, http.MethodPost, "/auth/login", map[string]string{
		"email":    "accented@example.com",
		"password": password,
	}, nil)

	assertStatus(t, rec, http.StatusOK)
}

// TestRegister_PasswordAtExactByteLimit pins the boundary itself.
func TestRegister_PasswordAtExactByteLimit(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	cases := []struct {
		name     string
		password string
		want     int
	}{
		{"72 bytes", strings.Repeat("a", 72), http.StatusCreated},
		{"73 bytes", strings.Repeat("a", 73), http.StatusBadRequest},
		// 14 × "Mật" is 70 bytes, plus 2 ASCII = exactly 72. Slicing bytes
		// instead would cut a character in half, and encoding/json replaces
		// broken UTF-8 with U+FFFD, quietly making the payload longer.
		{"72 bytes, mixed script", strings.Repeat(multiByteWord, 14) + "ab", http.StatusCreated},
	}

	for i, tc := range cases {

		t.Run(tc.name, func(t *testing.T) {

			rec := do(t, router, http.MethodPost, "/auth/register", map[string]string{
				"email":    fmt.Sprintf("limit%d@example.com", i),
				"username": fmt.Sprintf("limit%d", i),
				"password": tc.password,
			}, nil)

			if rec.Code == http.StatusInternalServerError {
				t.Fatalf("status = 500 for a %d-byte password (body: %s)",
					len(tc.password), rec.Body.String())
			}

			assertStatus(t, rec, tc.want)
		})
	}
}

// TestChangePassword_MultiBytePassword covers the same trap on the other
// endpoint that hashes a password.
func TestChangePassword_MultiBytePassword(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "changemb@example.com", "changemb")

	rec := do(t, router, http.MethodPost, "/auth/change-password", map[string]string{
		"current_password": validPassword,
		"new_password":     strings.Repeat(multiByteWord, 24),
	}, signedIn.bearer())

	if rec.Code == http.StatusInternalServerError {
		t.Fatalf("status = 500 — an over-long new password must be a client error "+
			"(body: %s)", rec.Body.String())
	}

	assertStatus(t, rec, http.StatusBadRequest)

	// The old password must still work: a rejected change must change nothing.
	loginAs(t, router, "changemb@example.com", validPassword)
}
