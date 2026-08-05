package token

import (
	"encoding/base64"
	"regexp"
	"strings"
	"testing"
)

func TestGenerateReturnsMatchingHash(t *testing.T) {
	raw, hash, err := Generate()
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	if raw == "" {
		t.Fatal("Generate() returned an empty token")
	}

	if hash != Hash(raw) {
		t.Errorf("returned hash does not match Hash(raw): %q vs %q", hash, Hash(raw))
	}
}

// TestHashIsNotTheToken is the property the storage layer depends on: a
// database dump must not contain anything replayable.
func TestHashIsNotTheToken(t *testing.T) {
	raw, hash, err := Generate()
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	if hash == raw {
		t.Fatal("Hash() returned the token itself")
	}

	if strings.Contains(hash, raw) {
		t.Fatal("the stored hash contains the raw token")
	}
}

func TestHashIsSHA256Hex(t *testing.T) {
	hash := Hash("any-input")

	if len(hash) != 64 {
		t.Errorf("hash length = %d, want 64 hex characters", len(hash))
	}

	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(hash) {
		t.Errorf("hash %q is not lowercase hex", hash)
	}
}

// TestHashIsDeterministic is what makes a lookup by hash possible: the same
// token has to produce the same stored value on every call, which is why this
// is SHA-256 rather than a salted password hash.
func TestHashIsDeterministic(t *testing.T) {
	const input = "a-refresh-token"

	if Hash(input) != Hash(input) {
		t.Fatal("Hash() is not deterministic; lookup by hash would be impossible")
	}

	if Hash(input) == Hash(input+"x") {
		t.Fatal("Hash() collided on two different inputs")
	}
}

func TestGenerateCarries32RandomBytes(t *testing.T) {
	raw, _, err := Generate()
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		t.Fatalf("token %q is not base64url: %v", raw, err)
	}

	if len(decoded) != 32 {
		t.Errorf("token carries %d bytes, want 32 (256 bits)", len(decoded))
	}
}

// TestGenerateIsURLSafe matters because the token travels in JSON bodies and
// gets stored by clients in places that dislike "+" and "/".
func TestGenerateIsURLSafe(t *testing.T) {
	raw, _, err := Generate()
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	if strings.ContainsAny(raw, "+/=") {
		t.Errorf("token %q contains characters that need URL escaping", raw)
	}
}

func TestGenerateDoesNotRepeat(t *testing.T) {
	const runs = 1000

	seen := make(map[string]bool, runs)

	for i := 0; i < runs; i++ {
		raw, hash, err := Generate()
		if err != nil {
			t.Fatalf("Generate() error on run %d: %v", i, err)
		}

		if seen[raw] {
			t.Fatalf("Generate() produced a duplicate token after %d runs", i)
		}

		if seen[hash] {
			t.Fatalf("Generate() produced a duplicate hash after %d runs", i)
		}

		seen[raw] = true
		seen[hash] = true
	}
}
