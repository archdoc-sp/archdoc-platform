// Package seal keeps private output unreadable without its organisation's key (platform-plan §8.7):
// each organisation has a data key of its own, kept sealed by the master key; a private model or
// site is sealed by its organisation's key. Deleting the organisation deletes its key, and every copy
// of what it sealed — backups included — can no longer be opened.
//
// AES-256-GCM from Go's standard library: a sealed value is a random nonce followed by the
// ciphertext and its tag. What a value is for is bound to it as additional data, so a value sealed for
// one place cannot be moved to another and opened there.
package seal

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
)

// KeySize is the size of every key: AES-256.
const KeySize = 32

// Key is a 256-bit key: the master key, or an organisation's data key.
type Key [KeySize]byte

// ErrOpen is every failure to open: a wrong key, a value changed, a value sealed for another place.
// Which one is not said.
var ErrOpen = errors.New("seal: the value cannot be opened")

// NewKey is a random key.
func NewKey() (Key, error) {
	var k Key
	_, err := rand.Read(k[:])
	return k, err
}

// ParseKey reads a key written in standard base64, as the master key is given to the API and worker.
func ParseKey(s string) (Key, error) {
	var k Key
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return k, fmt.Errorf("seal: the key is not base64: %w", err)
	}
	if len(b) != KeySize {
		return k, fmt.Errorf("seal: the key is %d bytes; want %d", len(b), KeySize)
	}
	copy(k[:], b)
	return k, nil
}

// Seal encrypts plain with k, bound to what it is for.
func Seal(k Key, plain, what []byte) ([]byte, error) {
	aead, err := gcm(k)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize(), aead.NonceSize()+len(plain)+aead.Overhead())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, plain, what), nil
}

// Open decrypts what Seal made, with the same key and for the same purpose; anything else is ErrOpen.
func Open(k Key, sealed, what []byte) ([]byte, error) {
	aead, err := gcm(k)
	if err != nil {
		return nil, err
	}
	if len(sealed) < aead.NonceSize()+aead.Overhead() {
		return nil, ErrOpen
	}
	nonce, body := sealed[:aead.NonceSize()], sealed[aead.NonceSize():]
	plain, err := aead.Open(nil, nonce, body, what)
	if err != nil {
		return nil, ErrOpen
	}
	return plain, nil
}

// SealKey seals an organisation's data key with the master key, bound to that organisation.
func SealKey(master, data Key, organisation int64) ([]byte, error) {
	return Seal(master, data[:], keyPurpose(organisation))
}

// OpenKey opens an organisation's sealed data key.
func OpenKey(master Key, sealed []byte, organisation int64) (Key, error) {
	var k Key
	b, err := Open(master, sealed, keyPurpose(organisation))
	if err != nil {
		return k, err
	}
	if len(b) != KeySize {
		return k, ErrOpen
	}
	copy(k[:], b)
	return k, nil
}

func keyPurpose(organisation int64) []byte {
	return fmt.Appendf(nil, "archdoc organisation key %d", organisation)
}

func gcm(k Key) (cipher.AEAD, error) {
	block, err := aes.NewCipher(k[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
