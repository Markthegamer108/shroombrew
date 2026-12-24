package seal

import (
	"bytes"
	"crypto/rand"
	"errors"
	"testing"
)

func roundTrip(t *testing.T, size int) {
	t.Helper()
	key, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	plain := make([]byte, size)
	_, _ = rand.Read(plain)
	var sealed, opened bytes.Buffer
	if err = Seal(&sealed, bytes.NewReader(plain), key.Public()); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed.Bytes(), plain[:min(size, 32)]) && size >= 16 {
		t.Fatal("sealed data contains the plain text")
	}
	if err = Open(&opened, bytes.NewReader(sealed.Bytes()), key); err != nil {
		t.Fatalf("size %d: %v", size, err)
	}
	if !bytes.Equal(opened.Bytes(), plain) {
		t.Fatalf("size %d: opened data differs", size)
	}
}

func TestRoundTripSizes(t *testing.T) {
	for _, n := range []int{0, 1, 15, 16, chunkSize - 1, chunkSize, chunkSize + 1, 2 * chunkSize, 3*chunkSize + 7} {
		roundTrip(t, n)
	}
}

func sealedFixture(t *testing.T, size int) (*PrivateKey, []byte) {
	t.Helper()
	key, _ := GenerateKey()
	plain := make([]byte, size)
	_, _ = rand.Read(plain)
	var b bytes.Buffer
	if err := Seal(&b, bytes.NewReader(plain), key.Public()); err != nil {
		t.Fatal(err)
	}
	return key, b.Bytes()
}

func TestTamperingIsRefused(t *testing.T) {
	key, sealed := sealedFixture(t, 2*chunkSize+100)
	cases := map[string][]byte{
		"flipped bit":         append([]byte{}, sealed...),
		"cut at chunk border": sealed[:headerSize+chunkSize+tagSize],
		"cut in the middle":   sealed[:len(sealed)-50],
		"extra byte":          append(append([]byte{}, sealed...), 0),
		"header only":         sealed[:headerSize],
	}
	cases["flipped bit"][headerSize+5] ^= 1
	for name, b := range cases {
		if err := Open(&bytes.Buffer{}, bytes.NewReader(b), key); err == nil {
			t.Errorf("%s: opened without error", name)
		}
	}
}

func TestWrongKey(t *testing.T) {
	_, sealed := sealedFixture(t, 100)
	other, _ := GenerateKey()
	if err := Open(&bytes.Buffer{}, bytes.NewReader(sealed), other); !errors.Is(err, ErrWrongKey) {
		t.Fatalf("got %v, want ErrWrongKey", err)
	}
}

func TestEachSealIsDifferent(t *testing.T) {
	key, _ := GenerateKey()
	a, _ := SealValue("LU123456789", key.Public())
	b, _ := SealValue("LU123456789", key.Public())
	if a == b {
		t.Fatal("the same value sealed twice gave the same text")
	}
	for _, v := range []string{a, b} {
		got, err := OpenValue(v, key)
		if err != nil || got != "LU123456789" {
			t.Fatalf("OpenValue = %q, %v", got, err)
		}
	}
}

func TestKeyText(t *testing.T) {
	key, _ := GenerateKey()
	k2, err := ParsePrivateKey(" " + key.String() + "\n")
	if err != nil {
		t.Fatal(err)
	}
	p2, err := ParsePublicKey(key.Public().String() + "\n")
	if err != nil {
		t.Fatal(err)
	}
	if k2.Public().String() != p2.String() || p2.ID() != key.Public().ID() {
		t.Fatal("keys do not survive their text form")
	}
	if _, err = ParsePublicKey(key.String()); err == nil {
		t.Fatal("a private key was accepted as a public key")
	}
	if _, err = ParsePrivateKey(key.Public().String()); err == nil {
		t.Fatal("a public key was accepted as a private key")
	}
}
