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
	"testing"
)

// TestSealRoundTrip decrypts with the same steps the TaxBandits addressbook service uses, so a
// change here that the server could not read fails the test.
func TestSealRoundTrip(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	for name, pemType := range map[string]string{"pkix": "PUBLIC KEY", "pkcs1": "RSA PUBLIC KEY"} {
		t.Run(name, func(t *testing.T) {
			var der []byte
			if pemType == "PUBLIC KEY" {
				der, _ = x509.MarshalPKIXPublicKey(&priv.PublicKey)
			} else {
				der = x509.MarshalPKCS1PublicKey(&priv.PublicKey)
			}
			pub, err := ParsePublicKey(string(pem.EncodeToMemory(&pem.Block{Type: pemType, Bytes: der})))
			if err != nil {
				t.Fatal(err)
			}

			session, err := NewSession(pub)
			if err != nil {
				t.Fatal(err)
			}
			encTIN, nonce, err := session.Seal("123-45-6789")
			if err != nil {
				t.Fatal(err)
			}

			wrapped, _ := base64.StdEncoding.DecodeString(session.EncryptedKey)
			aesKey, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, priv, wrapped, nil)
			if err != nil {
				t.Fatal(err)
			}
			block, _ := aes.NewCipher(aesKey)
			gcm, _ := cipher.NewGCM(block)
			cipherBytes, _ := base64.StdEncoding.DecodeString(encTIN)
			nonceBytes, _ := base64.StdEncoding.DecodeString(nonce)
			plain, err := gcm.Open(nil, nonceBytes, cipherBytes, nil)
			if err != nil {
				t.Fatal(err)
			}
			if string(plain) != "123-45-6789" {
				t.Fatalf("got %q", plain)
			}
		})
	}
}

func TestNoncesAreUnique(t *testing.T) {
	priv, _ := rsa.GenerateKey(rand.Reader, 2048)
	session, _ := NewSession(&priv.PublicKey)
	_, n1, _ := session.Seal("1")
	_, n2, _ := session.Seal("1")
	if n1 == n2 {
		t.Fatal("nonce reused")
	}
}

func TestParsePublicKeyRejectsGarbage(t *testing.T) {
	if _, err := ParsePublicKey("not a key"); err == nil {
		t.Fatal("expected error")
	}
	if _, err := NewSession(nil); err != ErrNoPublicKey {
		t.Fatalf("got %v", err)
	}
}
