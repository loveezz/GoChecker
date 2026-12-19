package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"unicode/utf8"

	"marchecker/pkg/models"
)

var sensitiveNameFragments = []string{
	"session", "sessid", "sid", "token", "auth", "jwt", "bearer",
	"secret", "pass", "csrf", "xsrf", "oauth", "refresh", "key",
	"login", "credential", "remember", "id_token", "access_token",
}

// IsSensitiveCookieName returns true when the cookie name strongly suggests
// an authentication token, session identifier, or secret.
func IsSensitiveCookieName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	for _, frag := range sensitiveNameFragments {
		if strings.Contains(lower, frag) {
			return true
		}
	}
	return false
}

// MaskValue returns a safe redacted representation of a cookie value.
// Raw values are never returned.
func MaskValue(value string, cookieName string, level models.MaskingLevel) string {
	length := utf8.RuneCountInString(value)
	if length == 0 {
		return "(empty)"
	}
	switch level {
	case models.MaskingStrict:
		return "••••••••"
	case models.MaskingLengthOnly:
		return fmt.Sprintf("[redacted, %d chars]", length)
	default: // standard
		if IsSensitiveCookieName(cookieName) || length < 10 {
			return "••••••••"
		}
		runes := []rune(value)
		return string(runes[:2]) + "••••••" + string(runes[len(runes)-2:])
	}
}

// EphemeralHasher creates keyed HMAC-SHA256 digests solely for in-memory
// duplicate detection within a single analysis run. The key is never saved.
type EphemeralHasher struct {
	key []byte
}

// NewEphemeralHasher initializes a CSPRNG-keyed hasher.
func NewEphemeralHasher() *EphemeralHasher {
	key := make([]byte, 32)
	_, _ = rand.Read(key)
	return &EphemeralHasher{key: key}
}

// Fingerprint computes an ephemeral, non-reversible identifier for duplicate detection.
func (h *EphemeralHasher) Fingerprint(domain, path, name, value string) string {
	mac := hmac.New(sha256.New, h.key)
	mac.Write([]byte(strings.ToLower(strings.TrimSpace(domain))))
	mac.Write([]byte{0})
	mac.Write([]byte(strings.TrimSpace(path)))
	mac.Write([]byte{0})
	mac.Write([]byte(strings.TrimSpace(name)))
	mac.Write([]byte{0})
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}

// Destroy zeroes the in-memory key when the run completes.
func (h *EphemeralHasher) Destroy() {
	for i := range h.key {
		h.key[i] = 0
	}
}
