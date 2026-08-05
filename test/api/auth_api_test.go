// Package api_test holds black-box HTTP tests for the auth API.
//
// The tests build the real router through routes.Setup and drive real
// handlers, service, DTO validation, JWT middleware and pkg/jwt. Only the
// database layer is replaced, by the in-memory repository in
// fake_repo_test.go, so no PostgreSQL, no .env and no running server are
// needed:
//
//	go test ./test/api/ -v
package api_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"auth-service/internal/config"
	"auth-service/internal/handler"
	"auth-service/internal/model"
	"auth-service/internal/routes"
	"auth-service/internal/service"
	"auth-service/pkg/jwt"

	"github.com/gin-gonic/gin"
	jwtv5 "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Long enough to satisfy config.validate's 32-character minimum.
const testJWTSecret = "test-secret-0123456789abcdef0123456789"

const validPassword = "Secret123!"

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func testConfig() *config.Config {
	return &config.Config{
		AppPort:          "8081",
		AppEnv:           config.EnvDevelopment,
		JWTSecret:        testJWTSecret,
		JWTAccessExpire:  15 * time.Minute,
		JWTRefreshExpire: 168 * time.Hour,
	}
}

// newTestServer builds the full route tree backed by in-memory repositories.
// The health handler is constructed with a nil *gorm.DB: /healthz touches no
// dependency, and /readyz is covered by scripts/test_api.sh against a real
// database instead.
func newTestServer(t *testing.T) (*gin.Engine, *fakeUserRepo, *fakeRefreshRepo, *config.Config) {
	t.Helper()

	cfg := testConfig()

	return newTestServerWithConfig(t, cfg)
}

func newTestServerWithConfig(
	t *testing.T,
	cfg *config.Config,
) (*gin.Engine, *fakeUserRepo, *fakeRefreshRepo, *config.Config) {
	t.Helper()

	userRepo := newFakeUserRepo()
	refreshRepo := newFakeRefreshRepo()

	authService := service.NewAuthService(userRepo, refreshRepo, cfg)

	authHandler := handler.NewAuthHandler(authService)
	healthHandler := handler.NewHealthHandler(nil)

	return routes.Setup(authHandler, healthHandler, cfg), userRepo, refreshRepo, cfg
}

// do performs a request against the router and returns the recorder. A string
// body is sent verbatim (for malformed-JSON cases); anything else is encoded
// as JSON.
func do(t *testing.T, router *gin.Engine, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	var reader *bytes.Reader

	switch payload := body.(type) {

	case nil:
		reader = bytes.NewReader(nil)

	case string:
		reader = bytes.NewReader([]byte(payload))

	default:
		encoded, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("cannot encode request body: %v", err)
		}
		reader = bytes.NewReader(encoded)
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	return rec
}

// decode unmarshals the recorded JSON body into a map.
func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var out map[string]any

	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("response is not valid JSON (%q): %v", rec.Body.String(), err)
	}

	return out
}

func assertStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()

	if rec.Code != want {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, want, rec.Body.String())
	}
}

func assertError(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()

	if got := decode(t, rec)["error"]; got != want {
		t.Errorf("error = %v, want %q", got, want)
	}
}

func registerPayload(email, username string) map[string]string {
	return map[string]string{
		"email":    email,
		"username": username,
		"password": validPassword,
	}
}

// session is what a client holds after signing in.
type session struct {
	UserID  string
	Access  string
	Refresh string
}

func (s session) bearer() map[string]string {
	return map[string]string{"Authorization": "Bearer " + s.Access}
}

// registerAndLogin creates a user and signs it in.
func registerAndLogin(t *testing.T, router *gin.Engine, email, username string) session {
	t.Helper()

	rec := do(t, router, http.MethodPost, "/auth/register", registerPayload(email, username), nil)
	assertStatus(t, rec, http.StatusCreated)

	userID, _ := decode(t, rec)["id"].(string)

	signedIn := loginAs(t, router, email, validPassword)
	signedIn.UserID = userID

	return signedIn
}

// loginAs signs in and returns the token pair.
func loginAs(t *testing.T, router *gin.Engine, email, password string) session {
	t.Helper()

	rec := do(t, router, http.MethodPost, "/auth/login", map[string]string{
		"email":    email,
		"password": password,
	}, nil)

	assertStatus(t, rec, http.StatusOK)

	body := decode(t, rec)

	access, _ := body["access_token"].(string)
	refresh, _ := body["refresh_token"].(string)

	if access == "" {
		t.Fatal("login returned an empty access_token")
	}

	if refresh == "" {
		t.Fatal("login returned an empty refresh_token")
	}

	return session{Access: access, Refresh: refresh}
}

// ---------------------------------------------------------------------------
// POST /auth/register
// ---------------------------------------------------------------------------

func TestRegister_Success(t *testing.T) {

	router, repo, _, _ := newTestServer(t)

	rec := do(t, router, http.MethodPost, "/auth/register", registerPayload("alice@example.com", "alice"), nil)

	assertStatus(t, rec, http.StatusCreated)

	body := decode(t, rec)

	if body["email"] != "alice@example.com" {
		t.Errorf("email = %v, want alice@example.com", body["email"])
	}

	if body["username"] != "alice" {
		t.Errorf("username = %v, want alice", body["username"])
	}

	id, _ := body["id"].(string)

	if _, err := uuid.Parse(id); err != nil {
		t.Errorf("id %q is not a valid UUID: %v", id, err)
	}

	if repo.count() != 1 {
		t.Errorf("stored users = %d, want 1", repo.count())
	}

	// dto.RegisterResponse must not carry password material back to the client.
	if strings.Contains(rec.Body.String(), validPassword) ||
		strings.Contains(rec.Body.String(), "password") {
		t.Errorf("register response leaks password material: %s", rec.Body.String())
	}
}

func TestRegister_PasswordIsHashed(t *testing.T) {

	router, repo, _, _ := newTestServer(t)

	do(t, router, http.MethodPost, "/auth/register", registerPayload("bob@example.com", "bob"), nil)

	stored, err := repo.GetByEmail("bob@example.com")
	if err != nil {
		t.Fatalf("user was not stored: %v", err)
	}

	if stored.PasswordHash == validPassword {
		t.Fatal("password was stored in plain text")
	}

	if !strings.HasPrefix(stored.PasswordHash, "$2a$") {
		t.Errorf("password hash %q does not look like bcrypt", stored.PasswordHash)
	}

	if stored.Status != "active" {
		t.Errorf("status = %q, want active", stored.Status)
	}
}

// TestRegister_NormalizesEmail covers service.normalizeEmail: the address is
// lower-cased before it is stored, so the same account cannot be registered
// twice by changing the capitalisation.
func TestRegister_NormalizesEmail(t *testing.T) {

	router, repo, _, _ := newTestServer(t)

	rec := do(t, router, http.MethodPost, "/auth/register", registerPayload("Carol@Example.COM", "carol"), nil)

	assertStatus(t, rec, http.StatusCreated)

	if got := decode(t, rec)["email"]; got != "carol@example.com" {
		t.Errorf("email = %v, want carol@example.com", got)
	}

	if _, err := repo.GetByEmail("carol@example.com"); err != nil {
		t.Errorf("user was not stored under the normalized email: %v", err)
	}

	// The same address in different case must be rejected as a duplicate.
	rec = do(t, router, http.MethodPost, "/auth/register", registerPayload("CAROL@example.com", "carol2"), nil)

	assertStatus(t, rec, http.StatusConflict)
	assertError(t, rec, "email already registered")
}

func TestRegister_DuplicateEmail(t *testing.T) {

	router, repo, _, _ := newTestServer(t)

	payload := registerPayload("dup@example.com", "dup")

	assertStatus(t, do(t, router, http.MethodPost, "/auth/register", payload, nil), http.StatusCreated)

	rec := do(t, router, http.MethodPost, "/auth/register", payload, nil)

	assertStatus(t, rec, http.StatusConflict)
	assertError(t, rec, "email already registered")

	if repo.count() != 1 {
		t.Errorf("stored users = %d, want 1", repo.count())
	}
}

func TestRegister_DuplicateUsername(t *testing.T) {

	router, repo, _, _ := newTestServer(t)

	assertStatus(t,
		do(t, router, http.MethodPost, "/auth/register", registerPayload("first@example.com", "sameuser"), nil),
		http.StatusCreated)

	rec := do(t, router, http.MethodPost, "/auth/register", registerPayload("second@example.com", "sameuser"), nil)

	assertStatus(t, rec, http.StatusConflict)
	assertError(t, rec, "username already taken")

	if repo.count() != 1 {
		t.Errorf("stored users = %d, want 1", repo.count())
	}
}

// TestRegister_LosesUniqueIndexRace covers the comment in authService.Register:
// the "is it free?" lookups are advisory, and a row inserted between the check
// and the insert must still be rejected — with 409, not 500.
func TestRegister_LosesUniqueIndexRace(t *testing.T) {

	router, repo, _, _ := newTestServer(t)

	repo.raceOnNextCreate(&model.User{
		Email:        "race@example.com",
		Username:     "racer",
		PasswordHash: "irrelevant",
		Status:       "active",
	})

	rec := do(t, router, http.MethodPost, "/auth/register", registerPayload("race@example.com", "racer"), nil)

	assertStatus(t, rec, http.StatusConflict)
	assertError(t, rec, "email already registered")
}

func TestRegister_ValidationErrors(t *testing.T) {

	router, repo, _, _ := newTestServer(t)

	cases := []struct {
		name string
		body any
	}{
		{"empty object", map[string]string{}},
		{"malformed json", `{"email":`},
		{"missing email", map[string]string{"username": "someone", "password": validPassword}},
		{"missing username", map[string]string{"email": "a@example.com", "password": validPassword}},
		{"missing password", map[string]string{"email": "a@example.com", "username": "someone"}},
		{"email not an address", registerPayload("not-an-email", "someone")},
		{"username too short", registerPayload("a@example.com", "ab")},
		{"username not alphanumeric", registerPayload("a@example.com", "user name!")},
		{"username too long", registerPayload("a@example.com", strings.Repeat("u", 101))},
		{"password too short", map[string]string{"email": "a@example.com", "username": "someone", "password": "short"}},
		{"password over bcrypt limit", map[string]string{
			"email": "a@example.com", "username": "someone", "password": strings.Repeat("p", 73),
		}},
	}

	for _, tc := range cases {

		t.Run(tc.name, func(t *testing.T) {

			rec := do(t, router, http.MethodPost, "/auth/register", tc.body, nil)

			assertStatus(t, rec, http.StatusBadRequest)
		})
	}

	if repo.count() != 0 {
		t.Errorf("stored users = %d, want 0 — an invalid payload created a user", repo.count())
	}
}

// TestRegister_DatabaseFailure checks that an infrastructure error surfaces as
// 500 with a generic message, instead of leaking the driver error.
func TestRegister_DatabaseFailure(t *testing.T) {

	router, repo, _, _ := newTestServer(t)

	repo.setFailure(errors.New("dial tcp 127.0.0.1:5432: connection refused"))

	rec := do(t, router, http.MethodPost, "/auth/register", registerPayload("dave@example.com", "dave"), nil)

	assertStatus(t, rec, http.StatusInternalServerError)
	assertError(t, rec, "internal server error")

	if strings.Contains(rec.Body.String(), "5432") {
		t.Errorf("response leaks the database error: %s", rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// POST /auth/login
// ---------------------------------------------------------------------------

func TestLogin_Success(t *testing.T) {

	router, repo, _, cfg := newTestServer(t)

	do(t, router, http.MethodPost, "/auth/register", registerPayload("erin@example.com", "erin"), nil)

	rec := do(t, router, http.MethodPost, "/auth/login", map[string]string{
		"email":    "erin@example.com",
		"password": validPassword,
	}, nil)

	assertStatus(t, rec, http.StatusOK)

	body := decode(t, rec)

	if body["token_type"] != "Bearer" {
		t.Errorf("token_type = %v, want Bearer", body["token_type"])
	}

	if want := cfg.JWTAccessExpire.Seconds(); body["expires_in"] != want {
		t.Errorf("expires_in = %v, want %v", body["expires_in"], want)
	}

	if want := cfg.JWTRefreshExpire.Seconds(); body["refresh_expires_in"] != want {
		t.Errorf("refresh_expires_in = %v, want %v", body["refresh_expires_in"], want)
	}

	if refresh, _ := body["refresh_token"].(string); refresh == "" {
		t.Error("login did not return a refresh_token")
	}

	token, _ := body["access_token"].(string)

	claims, err := jwt.ValidateAccessToken(token, testJWTSecret)
	if err != nil {
		t.Fatalf("issued token does not validate: %v", err)
	}

	stored, err := repo.GetByEmail("erin@example.com")
	if err != nil {
		t.Fatalf("user lookup failed: %v", err)
	}

	if claims.UserID != stored.ID.String() {
		t.Errorf("claim user_id = %q, want %q", claims.UserID, stored.ID.String())
	}

	if claims.Email != "erin@example.com" {
		t.Errorf("claim email = %q, want erin@example.com", claims.Email)
	}

	if claims.ExpiresAt == nil {
		t.Fatal("token has no exp claim")
	}

	if ttl := time.Until(claims.ExpiresAt.Time); ttl < 14*time.Minute || ttl > cfg.JWTAccessExpire+time.Second {
		t.Errorf("token ttl = %v, want ~%v (JWTAccessExpire)", ttl, cfg.JWTAccessExpire)
	}
}

// TestLogin_RespectsConfiguredTTL guards the fix that moved the access-token
// lifetime out of pkg/jwt and into JWT_ACCESS_EXPIRE.
func TestLogin_RespectsConfiguredTTL(t *testing.T) {

	cfg := testConfig()
	cfg.JWTAccessExpire = 90 * time.Minute

	router, _, _, _ := newTestServerWithConfig(t, cfg)

	do(t, router, http.MethodPost, "/auth/register", registerPayload("frank@example.com", "frank"), nil)

	rec := do(t, router, http.MethodPost, "/auth/login", map[string]string{
		"email":    "frank@example.com",
		"password": validPassword,
	}, nil)

	assertStatus(t, rec, http.StatusOK)

	body := decode(t, rec)

	if body["expires_in"] != float64(5400) {
		t.Errorf("expires_in = %v, want 5400", body["expires_in"])
	}

	token, _ := body["access_token"].(string)

	claims, err := jwt.ValidateAccessToken(token, testJWTSecret)
	if err != nil {
		t.Fatalf("issued token does not validate: %v", err)
	}

	if ttl := time.Until(claims.ExpiresAt.Time); ttl < 89*time.Minute {
		t.Errorf("token ttl = %v, want ~90m", ttl)
	}
}

func TestLogin_WrongPassword(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	do(t, router, http.MethodPost, "/auth/register", registerPayload("grace@example.com", "grace"), nil)

	rec := do(t, router, http.MethodPost, "/auth/login", map[string]string{
		"email":    "grace@example.com",
		"password": "WrongPassword1",
	}, nil)

	assertStatus(t, rec, http.StatusUnauthorized)
	assertError(t, rec, "invalid email or password")
}

// TestLogin_UnknownEmailIsIndistinguishable is the account-enumeration guard:
// an unknown address and a wrong password must produce the same answer.
func TestLogin_UnknownEmailIsIndistinguishable(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	do(t, router, http.MethodPost, "/auth/register", registerPayload("heidi@example.com", "heidi"), nil)

	unknown := do(t, router, http.MethodPost, "/auth/login", map[string]string{
		"email":    "nobody@example.com",
		"password": validPassword,
	}, nil)

	wrongPassword := do(t, router, http.MethodPost, "/auth/login", map[string]string{
		"email":    "heidi@example.com",
		"password": "WrongPassword1",
	}, nil)

	assertStatus(t, unknown, http.StatusUnauthorized)
	assertStatus(t, wrongPassword, http.StatusUnauthorized)

	if unknown.Body.String() != wrongPassword.Body.String() {
		t.Errorf("responses differ and leak whether an account exists:\n unknown email: %s\nwrong password: %s",
			unknown.Body.String(), wrongPassword.Body.String())
	}
}

func TestLogin_EmailIsCaseInsensitive(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	do(t, router, http.MethodPost, "/auth/register", registerPayload("ivan@example.com", "ivan"), nil)

	rec := do(t, router, http.MethodPost, "/auth/login", map[string]string{
		"email":    "IVAN@Example.com",
		"password": validPassword,
	}, nil)

	assertStatus(t, rec, http.StatusOK)
}

// TestEmailWithSurroundingWhitespaceIsRejected documents where normalization
// actually happens. service.normalizeEmail trims whitespace, but the "email"
// binding tag runs first and rejects a padded address outright, so the trim is
// unreachable over HTTP and a user who pastes " me@example.com " gets a 400
// rather than being signed in. If that should be accepted, the DTO needs the
// address trimmed before validation.
func TestEmailWithSurroundingWhitespaceIsRejected(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	do(t, router, http.MethodPost, "/auth/register", registerPayload("karl@example.com", "karl"), nil)

	rec := do(t, router, http.MethodPost, "/auth/register", registerPayload("  leo@example.com  ", "leo"), nil)
	assertStatus(t, rec, http.StatusBadRequest)

	rec = do(t, router, http.MethodPost, "/auth/login", map[string]string{
		"email":    " karl@example.com ",
		"password": validPassword,
	}, nil)
	assertStatus(t, rec, http.StatusBadRequest)
}

// TestLogin_InactiveAccount covers the status check that stops a disabled
// account from minting a token.
func TestLogin_InactiveAccount(t *testing.T) {

	router, repo, _, _ := newTestServer(t)

	do(t, router, http.MethodPost, "/auth/register", registerPayload("judy@example.com", "judy"), nil)

	stored, err := repo.GetByEmail("judy@example.com")
	if err != nil {
		t.Fatalf("user lookup failed: %v", err)
	}

	stored.Status = "suspended"
	repo.insert(stored)

	rec := do(t, router, http.MethodPost, "/auth/login", map[string]string{
		"email":    "judy@example.com",
		"password": validPassword,
	}, nil)

	assertStatus(t, rec, http.StatusForbidden)
	assertError(t, rec, "account is not active")

	if strings.Contains(rec.Body.String(), "access_token") {
		t.Error("a suspended account was issued a token")
	}
}

func TestLogin_ValidationErrors(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	cases := []struct {
		name string
		body any
	}{
		{"empty object", map[string]string{}},
		{"malformed json", `{"email":`},
		{"missing email", map[string]string{"password": validPassword}},
		{"missing password", map[string]string{"email": "k@example.com"}},
		{"email not an address", map[string]string{"email": "not-an-email", "password": validPassword}},
	}

	for _, tc := range cases {

		t.Run(tc.name, func(t *testing.T) {

			rec := do(t, router, http.MethodPost, "/auth/login", tc.body, nil)

			assertStatus(t, rec, http.StatusBadRequest)
		})
	}
}

func TestLogin_DatabaseFailure(t *testing.T) {

	router, repo, _, _ := newTestServer(t)

	repo.setFailure(errors.New("dial tcp 127.0.0.1:5432: connection refused"))

	rec := do(t, router, http.MethodPost, "/auth/login", map[string]string{
		"email":    "mallory@example.com",
		"password": validPassword,
	}, nil)

	assertStatus(t, rec, http.StatusInternalServerError)
	assertError(t, rec, "internal server error")
}

// ---------------------------------------------------------------------------
// GET /auth/me
// ---------------------------------------------------------------------------

func TestMe_Success(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "niaj@example.com", "niaj")

	rec := do(t, router, http.MethodGet, "/auth/me", nil, signedIn.bearer())

	assertStatus(t, rec, http.StatusOK)

	body := decode(t, rec)

	if body["id"] != signedIn.UserID {
		t.Errorf("id = %v, want %v", body["id"], signedIn.UserID)
	}

	if body["email"] != "niaj@example.com" {
		t.Errorf("email = %v, want niaj@example.com", body["email"])
	}

	if body["username"] != "niaj" {
		t.Errorf("username = %v, want niaj", body["username"])
	}

	if body["status"] != "active" {
		t.Errorf("status = %v, want active", body["status"])
	}

	// The profile is read from the database, so login must have recorded the
	// timestamp for it to be there.
	if body["last_login_at"] == nil {
		t.Error("last_login_at is null after signing in")
	}

	if strings.Contains(rec.Body.String(), "password") {
		t.Errorf("profile leaks password material: %s", rec.Body.String())
	}
}

// TestMe_ReadsFromDatabase is the guard for the gap the earlier suite recorded
// as a known issue: /auth/me used to echo the token's claims, so an account
// suspended after its token was issued kept working until the token expired.
func TestMe_ReadsFromDatabase(t *testing.T) {

	router, repo, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "peggy@example.com", "peggy")

	stored, err := repo.GetByEmail("peggy@example.com")
	if err != nil {
		t.Fatalf("user lookup failed: %v", err)
	}

	stored.Status = "suspended"
	repo.insert(stored)

	// The access token is still perfectly valid and unexpired.
	rec := do(t, router, http.MethodGet, "/auth/me", nil, signedIn.bearer())

	assertStatus(t, rec, http.StatusForbidden)
	assertError(t, rec, "account is not active")
}

// TestMe_DeletedUser covers a token whose account no longer exists.
func TestMe_DeletedUser(t *testing.T) {

	router, repo, _, _ := newTestServer(t)

	signedIn := registerAndLogin(t, router, "quinn@example.com", "quinn")

	repo.deleteAll()

	rec := do(t, router, http.MethodGet, "/auth/me", nil, signedIn.bearer())

	assertStatus(t, rec, http.StatusUnauthorized)
	assertError(t, rec, "user no longer exists")
}

func TestMe_Unauthorized(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	validToken := registerAndLogin(t, router, "olivia@example.com", "olivia").Access

	foreignSecret, err := jwt.GenerateAccessToken(
		uuid.NewString(),
		"attacker@example.com",
		"another-secret-0123456789abcdef0123456789",
		time.Hour,
	)
	if err != nil {
		t.Fatalf("cannot mint token: %v", err)
	}

	cases := []struct {
		name    string
		header  string
		wantMsg string
	}{
		{"no header", "", "missing authorization header"},
		{"missing Bearer prefix", validToken, "invalid authorization format"},
		{"wrong scheme", "Basic " + validToken, "invalid authorization format"},
		{"lowercase bearer", "bearer " + validToken, "invalid authorization format"},
		{"garbage token", "Bearer not.a.jwt", "invalid token"},
		{"empty token", "Bearer ", "invalid token"},
		{"signed with another secret", "Bearer " + foreignSecret, "invalid token"},
		{"tampered payload", "Bearer " + tamper(validToken), "invalid token"},
	}

	for _, tc := range cases {

		t.Run(tc.name, func(t *testing.T) {

			headers := map[string]string{}

			if tc.header != "" {
				headers["Authorization"] = tc.header
			}

			rec := do(t, router, http.MethodGet, "/auth/me", nil, headers)

			assertStatus(t, rec, http.StatusUnauthorized)
			assertError(t, rec, tc.wantMsg)
		})
	}
}

func TestMe_ExpiredToken(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	expired, err := jwt.GenerateAccessToken(uuid.NewString(), "peggy@example.com", testJWTSecret, -time.Minute)
	if err != nil {
		t.Fatalf("cannot mint token: %v", err)
	}

	rec := do(t, router, http.MethodGet, "/auth/me", nil, map[string]string{
		"Authorization": "Bearer " + expired,
	})

	assertStatus(t, rec, http.StatusUnauthorized)
	assertError(t, rec, "invalid token")
}

// TestMe_RejectsForeignIssuer and TestMe_RejectsAlgNone check at the HTTP
// boundary that the hardening in pkg/jwt.ValidateAccessToken is actually
// wired into the middleware.
func TestMe_RejectsForeignIssuer(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	claims := jwt.Claims{
		UserID: uuid.NewString(),
		Email:  "trent@example.com",
		RegisteredClaims: jwtv5.RegisteredClaims{
			Issuer:    "some-other-service",
			ExpiresAt: jwtv5.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	forged, err := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, claims).SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatalf("cannot sign token: %v", err)
	}

	rec := do(t, router, http.MethodGet, "/auth/me", nil, map[string]string{
		"Authorization": "Bearer " + forged,
	})

	assertStatus(t, rec, http.StatusUnauthorized)
	assertError(t, rec, "invalid token")
}

func TestMe_RejectsAlgNone(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	claims := jwt.Claims{
		UserID: uuid.NewString(),
		Email:  "attacker@example.com",
		RegisteredClaims: jwtv5.RegisteredClaims{
			Issuer:    "auth-service",
			ExpiresAt: jwtv5.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	forged, err := jwtv5.NewWithClaims(jwtv5.SigningMethodNone, claims).
		SignedString(jwtv5.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("cannot build unsigned token: %v", err)
	}

	rec := do(t, router, http.MethodGet, "/auth/me", nil, map[string]string{
		"Authorization": "Bearer " + forged,
	})

	assertStatus(t, rec, http.StatusUnauthorized)
	assertError(t, rec, "invalid token")
}

// ---------------------------------------------------------------------------
// Health probes and routing
// ---------------------------------------------------------------------------

// TestHealthz checks the liveness probe answers without touching the database
// — the handler is deliberately constructed with a nil *gorm.DB here.
func TestHealthz(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	rec := do(t, router, http.MethodGet, "/healthz", nil, nil)

	assertStatus(t, rec, http.StatusOK)

	if got := decode(t, rec)["status"]; got != "ok" {
		t.Errorf("status = %v, want ok", got)
	}
}

// TestHealthzNeedsNoToken guards the routing decision that keeps the probes
// outside the /auth group.
func TestHealthzNeedsNoToken(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	rec := do(t, router, http.MethodGet, "/healthz", nil, nil)

	if rec.Code == http.StatusUnauthorized {
		t.Fatal("/healthz sits behind authentication; an orchestrator probe cannot pass it")
	}
}

func TestUnknownRoutes(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	cases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/auth/register"},
		{http.MethodGet, "/auth/login"},
		{http.MethodDelete, "/auth/me"},
		{http.MethodGet, "/auth/refresh"},
		{http.MethodGet, "/auth/logout"},
		{http.MethodGet, "/auth/change-password"},
		{http.MethodGet, "/auth/sessions"},
		{http.MethodGet, "/"},
	}

	for _, tc := range cases {

		t.Run(tc.method+" "+tc.path, func(t *testing.T) {

			rec := do(t, router, tc.method, tc.path, nil, nil)

			if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("status = %d, want 404 or 405", rec.Code)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// End-to-end
// ---------------------------------------------------------------------------

// TestFullAuthFlow walks the whole lifecycle the way a client does:
// register, sign in, read the profile, edit it, refresh the session, then
// sign out and confirm the session is really gone.
func TestFullAuthFlow(t *testing.T) {

	router, _, _, _ := newTestServer(t)

	const (
		email    = "victor@example.com"
		username = "victor"
	)

	rec := do(t, router, http.MethodPost, "/auth/register", registerPayload(email, username), nil)
	assertStatus(t, rec, http.StatusCreated)

	userID, _ := decode(t, rec)["id"].(string)

	signedIn := loginAs(t, router, email, validPassword)

	rec = do(t, router, http.MethodGet, "/auth/me", nil, signedIn.bearer())
	assertStatus(t, rec, http.StatusOK)

	if got := decode(t, rec)["id"]; got != userID {
		t.Errorf("/auth/me id = %v, want the id returned by register (%v)", got, userID)
	}

	rec = do(t, router, http.MethodPatch, "/auth/me", map[string]string{
		"full_name": "Victor Nguyen",
	}, signedIn.bearer())
	assertStatus(t, rec, http.StatusOK)

	if got := decode(t, rec)["full_name"]; got != "Victor Nguyen" {
		t.Errorf("full_name = %v, want Victor Nguyen", got)
	}

	rec = do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": signedIn.Refresh,
	}, nil)
	assertStatus(t, rec, http.StatusOK)

	rotated := decode(t, rec)
	newRefresh, _ := rotated["refresh_token"].(string)
	newAccess, _ := rotated["access_token"].(string)

	if newRefresh == signedIn.Refresh {
		t.Error("refresh returned the same refresh token; it must rotate")
	}

	rec = do(t, router, http.MethodGet, "/auth/me", nil, map[string]string{
		"Authorization": "Bearer " + newAccess,
	})
	assertStatus(t, rec, http.StatusOK)

	rec = do(t, router, http.MethodPost, "/auth/logout", map[string]string{
		"refresh_token": newRefresh,
	}, map[string]string{"Authorization": "Bearer " + newAccess})
	assertStatus(t, rec, http.StatusOK)

	rec = do(t, router, http.MethodPost, "/auth/refresh", map[string]string{
		"refresh_token": newRefresh,
	}, nil)
	assertStatus(t, rec, http.StatusUnauthorized)
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// tamper flips a character in the token payload so the signature no longer matches.
func tamper(token string) string {

	parts := strings.Split(token, ".")

	if len(parts) != 3 || parts[1] == "" {
		return token + "x"
	}

	payload := []byte(parts[1])

	if payload[0] == 'a' {
		payload[0] = 'b'
	} else {
		payload[0] = 'a'
	}

	parts[1] = string(payload)

	return strings.Join(parts, ".")
}
