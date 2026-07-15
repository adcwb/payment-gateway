package biz

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/google/uuid"
)

// newID mints a Stripe-style opaque identifier: "<prefix>_<uuid-no-dashes>".
func newID(prefix string) string {
	return prefix + "_" + strings.ReplaceAll(uuid.NewString(), "-", "")
}

// newSecret mints a random bearer secret with the given prefix, returning
// both the plaintext (shown to the caller exactly once) and its SHA-256 hash
// (the only thing ever persisted) plus a short unhashed prefix used for
// display in the console's key list.
func newSecret(prefix string) (plaintext, displayPrefix, hash string) {
	raw := make([]byte, 24)
	_, _ = rand.Read(raw)
	secret := hex.EncodeToString(raw)
	plaintext = prefix + "_" + secret
	displayPrefix = prefix + "_" + secret[:8]
	sum := sha256.Sum256([]byte(plaintext))
	hash = hex.EncodeToString(sum[:])
	return plaintext, displayPrefix, hash
}

func hashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}
