package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"marchecker-license-server/internal/models"
)

const keyAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // unambiguous charset

var keyFormatRe = regexp.MustCompile(`^MC-[A-HJ-NP-Z2-9]{4}-[A-HJ-NP-Z2-9]{4}-[A-HJ-NP-Z2-9]{4}-[A-HJ-NP-Z2-9]{4}$`)

// Signer signs license payloads using an Ed25519 private key.
type Signer struct {
	priv  ed25519.PrivateKey
	pub   ed25519.PublicKey
	keyID string
}

// NewSignerFromBase64 loads an Ed25519 private key (seed 32 bytes or full 64 bytes, base64-encoded).
func NewSignerFromBase64(b64 string) (*Signer, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil {
		return nil, fmt.Errorf("decode Ed25519 private key: %w", err)
	}
	var priv ed25519.PrivateKey
	switch len(raw) {
	case ed25519.SeedSize:
		priv = ed25519.NewKeyFromSeed(raw)
	case ed25519.PrivateKeySize:
		priv = ed25519.PrivateKey(raw)
	default:
		return nil, fmt.Errorf("invalid Ed25519 private key length %d (expected 32 or 64 bytes)", len(raw))
	}
	pub := priv.Public().(ed25519.PublicKey)
	return &Signer{
		priv:  priv,
		pub:   pub,
		keyID: ComputeKeyID(pub),
	}, nil
}

// GenerateKeypair creates a fresh Ed25519 keypair.
func GenerateKeypair() (privB64, pubB64, keyID string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", "", err
	}
	return base64.StdEncoding.EncodeToString(priv.Seed()),
		base64.StdEncoding.EncodeToString(pub),
		ComputeKeyID(pub),
		nil
}

// ComputeKeyID returns a short stable fingerprint for a public key.
func ComputeKeyID(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:8])
}

// PublicKeyBase64 returns the base64-encoded Ed25519 public key for desktop builds.
func (s *Signer) PublicKeyBase64() string {
	return base64.StdEncoding.EncodeToString(s.pub)
}

// KeyID returns the short key identifier attached to signed documents.
func (s *Signer) KeyID() string { return s.keyID }

// SignDocument signs a canonical JSON encoding of payload with Ed25519.
func (s *Signer) SignDocument(payload models.SignedPayload) (*models.SignedLicenseDocument, error) {
	canonical, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	sig := ed25519.Sign(s.priv, canonical)
	return &models.SignedLicenseDocument{
		Payload:   payload,
		Signature: base64.StdEncoding.EncodeToString(sig),
		KeyID:     s.keyID,
	}, nil
}

// VerifyDocument verifies a signed license document against an Ed25519 public key.
func VerifyDocument(doc *models.SignedLicenseDocument, pub ed25519.PublicKey) error {
	if doc == nil {
		return errors.New("license document is nil")
	}
	if len(pub) != ed25519.PublicKeySize {
		return errors.New("invalid Ed25519 public key")
	}
	sig, err := base64.StdEncoding.DecodeString(doc.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return errors.New("invalid signature encoding")
	}
	canonical, err := json.Marshal(doc.Payload)
	if err != nil {
		return err
	}
	if !ed25519.Verify(pub, canonical, sig) {
		return errors.New("Ed25519 signature verification failed")
	}
	return nil
}

// GenerateLicenseKey generates a CSPRNG key in MC-XXXX-XXXX-XXXX-XXXX format.
func GenerateLicenseKey() (string, error) {
	groups := make([]string, 4)
	maxIdx := big.NewInt(int64(len(keyAlphabet)))
	for g := 0; g < 4; g++ {
		buf := make([]byte, 4)
		for i := 0; i < 4; i++ {
			n, err := rand.Int(rand.Reader, maxIdx)
			if err != nil {
				return "", err
			}
			buf[i] = keyAlphabet[n.Int64()]
		}
		groups[g] = string(buf)
	}
	return "MC-" + strings.Join(groups, "-"), nil
}

// NormalizeKey trims whitespace and uppercases a license key.
func NormalizeKey(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}

// ValidateKeyFormat checks the required MC-XXXX-XXXX-XXXX-XXXX format.
func ValidateKeyFormat(key string) bool {
	return keyFormatRe.MatchString(NormalizeKey(key))
}

// HashKey returns a deterministic SHA-256 hex digest for storage/lookup.
func HashKey(key string) string {
	norm := NormalizeKey(key)
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:])
}

// MaskKey returns a safe display prefix such as MC-AB12-••••-••••-9XYZ.
func MaskKey(key string) string {
	norm := NormalizeKey(key)
	parts := strings.Split(norm, "-")
	if len(parts) != 5 {
		return "MC-••••-••••-••••-••••"
	}
	return fmt.Sprintf("%s-%s-••••-••••-%s", parts[0], parts[1], parts[4])
}

// HashPassword hashes an admin password with bcrypt.
func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// VerifyPassword compares a plaintext password with a bcrypt hash.
func VerifyPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// RandomToken returns a URL-safe CSPRNG token and its SHA-256 hex hash.
func RandomToken(numBytes int) (plain, hash string, err error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	plain = base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(plain))
	return plain, hex.EncodeToString(sum[:]), nil
}

// HashToken computes the SHA-256 hex hash of an opaque session token.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
