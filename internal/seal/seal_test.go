package seal

import (
	"bytes"
	"encoding/base64"
	"errors"
	"testing"
)

func key(t *testing.T) Key {
	t.Helper()
	k, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// A sealed value opens with its key and purpose, and with nothing else: another key, a changed
// byte anywhere, another purpose, or a value cut short.
func TestSealOpens(t *testing.T) {
	k := key(t)
	plain := []byte(`{"nodes":[{"id":"svc:api"}]}`)
	sealed, err := Seal(k, plain, []byte("model 7"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, plain) {
		t.Fatal("the sealed value carries the plain text")
	}
	got, err := Open(k, sealed, []byte("model 7"))
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("Open = %q, %v; want the value back", got, err)
	}

	again, _ := Seal(k, plain, []byte("model 7"))
	if bytes.Equal(again, sealed) {
		t.Error("sealing twice gave the same bytes: the nonce is not random")
	}

	for i := range sealed {
		tampered := bytes.Clone(sealed)
		tampered[i] ^= 0x01
		if _, err := Open(k, tampered, []byte("model 7")); !errors.Is(err, ErrOpen) {
			t.Fatalf("byte %d changed: Open = %v, want ErrOpen", i, err)
		}
	}
	if _, err := Open(key(t), sealed, []byte("model 7")); !errors.Is(err, ErrOpen) {
		t.Errorf("another key: %v, want ErrOpen", err)
	}
	if _, err := Open(k, sealed, []byte("model 8")); !errors.Is(err, ErrOpen) {
		t.Errorf("another purpose: %v, want ErrOpen", err)
	}
	if _, err := Open(k, sealed[:10], []byte("model 7")); !errors.Is(err, ErrOpen) {
		t.Errorf("cut short: %v, want ErrOpen", err)
	}
}

// An organisation's data key round-trips through the master key, and only for that organisation:
// a sealed key copied to another organisation's row does not open.
func TestOrganisationKey(t *testing.T) {
	master, data := key(t), key(t)
	sealed, err := SealKey(master, data, 41)
	if err != nil {
		t.Fatal(err)
	}
	got, err := OpenKey(master, sealed, 41)
	if err != nil || got != data {
		t.Fatalf("OpenKey = %v; want the data key back", err)
	}
	if _, err := OpenKey(master, sealed, 42); !errors.Is(err, ErrOpen) {
		t.Errorf("another organisation: %v, want ErrOpen", err)
	}
	if _, err := OpenKey(key(t), sealed, 41); !errors.Is(err, ErrOpen) {
		t.Errorf("another master key: %v, want ErrOpen", err)
	}
}

func TestParseKey(t *testing.T) {
	k := key(t)
	got, err := ParseKey(base64.StdEncoding.EncodeToString(k[:]))
	if err != nil || got != k {
		t.Fatalf("ParseKey = %v", err)
	}
	if _, err := ParseKey(base64.StdEncoding.EncodeToString(k[:16])); err == nil {
		t.Error("a 128-bit key was taken")
	}
	if _, err := ParseKey("not base64!"); err == nil {
		t.Error("not base64 was taken")
	}
}
