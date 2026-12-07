// Package tincrypto encrypts TINs the way the TaxBandits Utility API expects for TIN tokenization:
// a fresh 256-bit AES key per request, wrapped with the caller's RSA public key (RSA-OAEP with
// SHA-256), and each TIN sealed with AES-GCM under its own random 12-byte nonce. Every binary
// value is standard base64.
package tincrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
)

// ErrNoPublicKey is returned when no RSA public key has been configured.
var ErrNoPublicKey = errors.New("TIN public key is not configured")

// ParsePublicKey reads a PEM RSA public key in PKIX ("PUBLIC KEY") or PKCS#1 ("RSA PUBLIC KEY") form.
func ParsePublicKey(pemData string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, errors.New("TIN public key is not valid PEM")
	}

	if key, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		rsaKey, ok := key.(*rsa.PublicKey)
		if !ok {
			return nil, errors.New("TIN public key is not an RSA key")
		}
		return rsaKey, nil
	}

	key, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("TIN public key could not be parsed: %w", err)
	}
	return key, nil
}

// Session holds one AES key and its RSA-wrapped form. All TINs sent in one request must be
// sealed by the same Session, because the request carries a single EncryptedKey.
type Session struct {
	gcm          cipher.AEAD
	EncryptedKey string
}

// NewSession generates a random AES-256 key and wraps it with publicKey.
func NewSession(publicKey *rsa.PublicKey) (*Session, error) {
	if publicKey == nil {
		return nil, ErrNoPublicKey
	}

	aesKey := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, aesKey); err != nil {
		return nil, err
	}

	wrapped, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, publicKey, aesKey, nil)
	if err != nil {
		return nil, fmt.Errorf("wrap AES key: %w", err)
	}

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	return &Session{gcm: gcm, EncryptedKey: base64.StdEncoding.EncodeToString(wrapped)}, nil
}

// Seal encrypts plain under a fresh random nonce and returns the base64 ciphertext and nonce.
func (s *Session) Seal(plain string) (encrypted, nonce string, err error) {
	nonceBytes := make([]byte, s.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonceBytes); err != nil {
		return "", "", err
	}

	sealed := s.gcm.Seal(nil, nonceBytes, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(sealed), base64.StdEncoding.EncodeToString(nonceBytes), nil
}
