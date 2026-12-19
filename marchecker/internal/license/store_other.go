//go:build !windows

package license

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
)

func keyFilePath(dataPath string) string {
	return filepath.Join(filepath.Dir(dataPath), ".vault.key")
}

func loadOrCreateLocalKey(dataPath string) ([]byte, error) {
	kp := keyFilePath(dataPath)
	if b, err := os.ReadFile(kp); err == nil && len(b) == 32 {
		return b, nil
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	if err := os.WriteFile(kp, key, 0o600); err != nil {
		return nil, err
	}
	return key, nil
}

// protectAndWrite encrypts local license data with AES-256-GCM using a 0600 local key file.
func protectAndWrite(path string, plain []byte) error {
	key, err := loadOrCreateLocalKey(path)
	if err != nil {
		return err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return err
	}
	out := aead.Seal(nonce, nonce, plain, nil)
	return os.WriteFile(path, out, 0o600)
}

// readAndUnprotect decrypts AES-256-GCM protected license data.
func readAndUnprotect(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	key, err := os.ReadFile(keyFilePath(path))
	if err != nil || len(key) != 32 {
		return nil, errors.New("missing local vault key")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ns := aead.NonceSize()
	if len(raw) < ns {
		return nil, ErrTampered
	}
	return aead.Open(nil, raw[:ns], raw[ns:], nil)
}
