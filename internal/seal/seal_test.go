package seal

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	s, err := New("client-secret-for-tests")
	if err != nil {
		t.Fatal(err)
	}
	a := s.Seal([]byte("offline refresh token"), "refresh_token:sub-1")
	b := s.Seal([]byte("offline refresh token"), "refresh_token:sub-1")
	if bytes.Equal(a, b) {
		t.Error("two seals of the same value are equal: the nonce is not random")
	}
	if bytes.Contains(a, []byte("offline")) {
		t.Error("the plaintext shows in the sealed value")
	}
	for _, v := range [][]byte{a, b} {
		got, err := s.Open(v, "refresh_token:sub-1")
		if err != nil || string(got) != "offline refresh token" {
			t.Errorf("open: %q %v", got, err)
		}
	}
	if got, err := s.Open(s.Seal(nil, "x"), "x"); err != nil || len(got) != 0 {
		t.Errorf("empty value: %q %v", got, err)
	}

	// The same secret gives the same key.
	again, _ := New("client-secret-for-tests")
	if got, err := again.Open(a, "refresh_token:sub-1"); err != nil || string(got) != "offline refresh token" {
		t.Errorf("open with a new sealer: %q %v", got, err)
	}
}

func TestTamperDetection(t *testing.T) {
	s, _ := New("client-secret-for-tests")
	sealed := s.Seal([]byte("offline refresh token"), "refresh_token:sub-1")
	other, _ := New("another-secret")

	cases := map[string]func() ([]byte, error){
		"another person": func() ([]byte, error) { return s.Open(sealed, "refresh_token:sub-2") },
		"another field":  func() ([]byte, error) { return s.Open(sealed, "address_token:sub-1") },
		"another key":    func() ([]byte, error) { return other.Open(sealed, "refresh_token:sub-1") },
		"empty":          func() ([]byte, error) { return s.Open(nil, "refresh_token:sub-1") },
		"truncated":      func() ([]byte, error) { return s.Open(sealed[:20], "refresh_token:sub-1") },
		"unknown version": func() ([]byte, error) {
			v := bytes.Clone(sealed)
			v[0] = 2
			return s.Open(v, "refresh_token:sub-1")
		},
	}
	for i := 1; i < len(sealed); i += 7 {
		cases[fmt.Sprintf("flipped byte %d", i)] = func() ([]byte, error) {
			v := bytes.Clone(sealed)
			v[i] ^= 0x40
			return s.Open(v, "refresh_token:sub-1")
		}
	}
	for name, open := range cases {
		if got, err := open(); !errors.Is(err, ErrOpen) || got != nil {
			t.Errorf("%s: %q %v", name, got, err)
		}
	}
	if _, err := New(""); err == nil {
		t.Error("an empty secret was accepted")
	}
}
