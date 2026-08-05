// Package token mints and hashes the opaque refresh tokens.
//
// Refresh tokens are deliberately not JWTs. A JWT is self-validating, which
// means it stays valid until it expires and cannot be revoked; a refresh token
// has to be revocable on logout, on password change and on reuse detection.
// So the token is random bytes with no structure, and the server decides on
// every use whether it is still good by looking it up.
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// size is the number of random bytes behind each token. 32 bytes is 256 bits
// of entropy, well past what a brute-force search could cover.
const size = 32

// Generate returns the token handed to the client and the hash to store.
//
// Only the hash goes to the database: a dump of auth.refresh_tokens then
// contains nothing an attacker can replay, the same reason password hashes are
// stored instead of passwords.
func Generate() (raw string, hash string, err error) {
	buf := make([]byte, size)

	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("generating refresh token: %w", err)
	}

	raw = base64.RawURLEncoding.EncodeToString(buf)

	return raw, Hash(raw), nil
}

// Hash derives the stored form of a token.
//
// SHA-256 without a salt is correct here and bcrypt would be wrong: the input
// is 256 bits of uniform randomness, not a guessable password, so there is no
// dictionary to slow down — and a lookup by hash has to be a single indexed
// query, which a per-row salt makes impossible.
func Hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))

	return hex.EncodeToString(sum[:])
}
