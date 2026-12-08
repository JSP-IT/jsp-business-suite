// Package seal encrypts the secrets that the portal keeps in its database, such as the offline tokens of calendar
// subscriptions, with AES-256-GCM. The key comes from the portal's OIDC client secret through HKDF-SHA256, so no
// new secret is needed; changing the client secret makes the sealed values unreadable.
package seal

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"errors"
)

// info names the purpose and the version of the key. A new version gets a new info string and version byte.
const (
	info    = "jsp-business-suite portal sealed secrets v1"
	version = 1
)

// ErrOpen means a sealed value could not be opened: it was changed, belongs to another record, or was sealed with
// another key.
var ErrOpen = errors.New("sealed value cannot be opened")

// Sealer seals and opens values. It is safe for concurrent use.
type Sealer struct {
	aead cipher.AEAD
}

// New derives the key from secret.
func New(secret string) (*Sealer, error) {
	if secret == "" {
		return nil, errors.New("seal: the secret is empty")
	}
	key, err := hkdf.Key(sha256.New, []byte(secret), nil, info, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Sealer{aead: aead}, nil
}

// Seal encrypts plaintext. The additional data binds the result to its record (for example the person's subject):
// it is needed to open the value but is not stored in it. The result is the version byte, a random nonce and the
// ciphertext with its tag.
func (s *Sealer) Seal(plaintext []byte, additional string) []byte {
	out := make([]byte, 1+s.aead.NonceSize(), 1+s.aead.NonceSize()+len(plaintext)+s.aead.Overhead())
	out[0] = version
	if _, err := rand.Read(out[1:]); err != nil {
		panic(err) // crypto/rand does not fail on supported platforms
	}
	return s.aead.Seal(out, out[1:], plaintext, []byte(additional))
}

// Open decrypts a value from Seal with the same additional data.
func (s *Sealer) Open(sealed []byte, additional string) ([]byte, error) {
	n := s.aead.NonceSize()
	if len(sealed) < 1+n+s.aead.Overhead() || sealed[0] != version {
		return nil, ErrOpen
	}
	out, err := s.aead.Open(nil, sealed[1:1+n], sealed[1+n:], []byte(additional))
	if err != nil {
		return nil, ErrOpen
	}
	return out, nil
}
