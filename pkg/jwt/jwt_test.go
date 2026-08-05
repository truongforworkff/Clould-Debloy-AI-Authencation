package jwt

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	jwtv5 "github.com/golang-jwt/jwt/v5"
)

const (
	testSecret = "0123456789abcdef0123456789abcdef0123"
	testUserID = "8f14e45f-ceea-467a-9a3b-2c1e7f4e7a11"
	testEmail  = "dev@example.com"
)

func TestGenerateAndValidateRoundTrip(t *testing.T) {
	token, err := GenerateAccessToken(testUserID, testEmail, testSecret, time.Minute)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error: %v", err)
	}

	claims, err := ValidateAccessToken(token, testSecret)
	if err != nil {
		t.Fatalf("ValidateAccessToken() error: %v", err)
	}

	if claims.UserID != testUserID {
		t.Errorf("UserID = %q, want %q", claims.UserID, testUserID)
	}
	if claims.Email != testEmail {
		t.Errorf("Email = %q, want %q", claims.Email, testEmail)
	}
	if claims.ID == "" {
		t.Error("jti is empty, want a unique token id")
	}
}

// A token signed with "none" must be rejected. Without WithValidMethods the
// parser would accept it and hand back attacker-controlled claims.
func TestValidateRejectsAlgNone(t *testing.T) {
	enc := func(v any) string {
		b, _ := json.Marshal(v)
		return base64.RawURLEncoding.EncodeToString(b)
	}

	header := enc(map[string]string{"alg": "none", "typ": "JWT"})
	payload := enc(map[string]any{
		"user_id": testUserID,
		"email":   testEmail,
		"iss":     issuer,
		"exp":     time.Now().Add(time.Hour).Unix(),
	})

	forged := header + "." + payload + "."

	if _, err := ValidateAccessToken(forged, testSecret); err == nil {
		t.Fatal("ValidateAccessToken() accepted an alg=none token")
	}
}

func TestValidateRejectsWrongSecret(t *testing.T) {
	token, err := GenerateAccessToken(testUserID, testEmail, "attacker-secret-attacker-secret-1234", time.Minute)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error: %v", err)
	}

	if _, err := ValidateAccessToken(token, testSecret); err == nil {
		t.Fatal("ValidateAccessToken() accepted a token signed with another secret")
	}
}

func TestValidateRejectsExpiredToken(t *testing.T) {
	token, err := GenerateAccessToken(testUserID, testEmail, testSecret, -time.Minute)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error: %v", err)
	}

	if _, err := ValidateAccessToken(token, testSecret); err == nil {
		t.Fatal("ValidateAccessToken() accepted an expired token")
	}
}

func TestValidateRejectsForeignIssuer(t *testing.T) {
	claims := Claims{
		UserID: testUserID,
		Email:  testEmail,
		RegisteredClaims: jwtv5.RegisteredClaims{
			Issuer:    "someone-else",
			ExpiresAt: jwtv5.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	token, err := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, claims).
		SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("signing test token: %v", err)
	}

	if _, err := ValidateAccessToken(token, testSecret); err == nil {
		t.Fatal("ValidateAccessToken() accepted a token from another issuer")
	}
}

func TestValidateRejectsMalformedToken(t *testing.T) {
	for _, token := range []string{"", "garbage", "a.b", strings.Repeat("x", 64)} {
		if _, err := ValidateAccessToken(token, testSecret); err == nil {
			t.Errorf("ValidateAccessToken(%q) succeeded, want an error", token)
		}
	}
}
