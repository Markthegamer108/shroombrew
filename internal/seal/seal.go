// Package seal encrypts data for the operator only. The server holds just the
// operator's public key: it can seal (encrypt) but never open (decrypt).
// The private key stays with the operator, off the server.
//
// Each sealed stream gets a fresh AES-256 key: an ephemeral X25519 key pair is
// made, its shared secret with the operator's public key goes through
// HKDF-SHA256, and the result encrypts the data with AES-256-GCM in 64 KiB
// chunks (so a large backup never has to fit in memory). Chunk nonces are an
// 11-byte counter plus a byte that is 1 only on the last chunk, so chunks
// cannot be reordered, dropped or cut off without the open failing.
//
// Stream layout:
//
//	"SBSEAL1\n" | key id (8) | ephemeral public key (32) | chunks
//
// where key id is the first 8 bytes of SHA-256 of the operator's public key
// and every chunk but the last holds exactly 64 KiB of data plus a 16-byte tag.
package seal

import (
	"bufio"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	magic      = "SBSEAL1\n"
	chunkSize  = 64 << 10
	tagSize    = 16
	headerSize = len(magic) + 8 + 32
	publicTag  = "sbpub1:"
	privateTag = "sbkey1:"
	valueTag   = "sb1:"
	hkdfInfo   = "shroombrew seal v1"
)

// ErrWrongKey means the data was sealed for a different key.
var ErrWrongKey = errors.New("seal: sealed for a different key")

// PublicKey is an operator public key, the only key the server needs.
type PublicKey struct{ k *ecdh.PublicKey }

// PrivateKey is the operator's private key. It must never be on the server.
type PrivateKey struct{ k *ecdh.PrivateKey }

// GenerateKey makes a new operator key pair.
func GenerateKey() (*PrivateKey, error) {
	k, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return &PrivateKey{k}, nil
}

// Public returns the key the server is given.
func (p *PrivateKey) Public() *PublicKey { return &PublicKey{p.k.PublicKey()} }

// String encodes the private key as "sbkey1:<base64>".
func (p *PrivateKey) String() string {
	return privateTag + base64.StdEncoding.EncodeToString(p.k.Bytes())
}

// String encodes the public key as "sbpub1:<base64>".
func (p *PublicKey) String() string {
	return publicTag + base64.StdEncoding.EncodeToString(p.k.Bytes())
}

// ID is a short fingerprint of the public key, to tell keys apart.
func (p *PublicKey) ID() string { return fmt.Sprintf("%x", p.id()) }

func (p *PublicKey) id() []byte {
	h := sha256.Sum256(p.k.Bytes())
	return h[:8]
}

func decodeKey(s, tag string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, tag) {
		return nil, fmt.Errorf("seal: not a %q key", strings.TrimSuffix(tag, ":"))
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(s, tag))
	if err != nil || len(b) != 32 {
		return nil, errors.New("seal: damaged key")
	}
	return b, nil
}

// ParsePublicKey reads "sbpub1:<base64>". Surrounding space is ignored.
func ParsePublicKey(s string) (*PublicKey, error) {
	b, err := decodeKey(s, publicTag)
	if err != nil {
		return nil, err
	}
	k, err := ecdh.X25519().NewPublicKey(b)
	if err != nil {
		return nil, err
	}
	return &PublicKey{k}, nil
}

// ParsePrivateKey reads "sbkey1:<base64>". Surrounding space is ignored.
func ParsePrivateKey(s string) (*PrivateKey, error) {
	b, err := decodeKey(s, privateTag)
	if err != nil {
		return nil, err
	}
	k, err := ecdh.X25519().NewPrivateKey(b)
	if err != nil {
		return nil, err
	}
	return &PrivateKey{k}, nil
}

func streamCipher(shared, eph, recipient []byte) (cipher.AEAD, error) {
	salt := append(append([]byte{}, eph...), recipient...)
	key, err := hkdf.Key(sha256.New, shared, salt, hkdfInfo, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key) // 32-byte key: AES-256
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func nonce(counter uint64, last bool) []byte {
	n := make([]byte, 12)
	for i := 10; i >= 3; i-- { // 11-byte big-endian counter in n[0:11]
		n[i] = byte(counter)
		counter >>= 8
	}
	if last {
		n[11] = 1
	}
	return n
}

// Seal encrypts everything from r to w for the key's owner.
func Seal(w io.Writer, r io.Reader, to *PublicKey) error {
	eph, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	shared, err := eph.ECDH(to.k)
	if err != nil {
		return err
	}
	aead, err := streamCipher(shared, eph.PublicKey().Bytes(), to.k.Bytes())
	if err != nil {
		return err
	}
	header := append(append([]byte(magic), to.id()...), eph.PublicKey().Bytes()...)
	if _, err = w.Write(header); err != nil {
		return err
	}
	// Read one chunk ahead so the last chunk can be marked as last.
	cur, next := make([]byte, chunkSize), make([]byte, chunkSize)
	n, err := io.ReadFull(r, cur)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return err
	}
	out := make([]byte, 0, chunkSize+tagSize)
	for counter := uint64(0); ; counter++ {
		last := n < chunkSize
		m := 0
		if !last {
			m, err = io.ReadFull(r, next)
			if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
				return err
			}
			last = m == 0
		}
		out = aead.Seal(out[:0], nonce(counter, last), cur[:n], nil)
		if _, err = w.Write(out); err != nil {
			return err
		}
		if last {
			return nil
		}
		cur, next, n = next, cur, m
	}
}

// Open decrypts a sealed stream from r to w. It fails, without a usable
// result, if anything in the stream was changed, cut off or added.
// On failure w may hold part of the data and should be discarded.
func Open(w io.Writer, r io.Reader, with *PrivateKey) error {
	br := bufio.NewReaderSize(r, chunkSize+tagSize+1)
	header := make([]byte, headerSize)
	if _, err := io.ReadFull(br, header); err != nil {
		return errors.New("seal: not sealed data (too short)")
	}
	if string(header[:len(magic)]) != magic {
		return errors.New("seal: not sealed data")
	}
	pub := with.Public()
	if !bytes.Equal(header[len(magic):len(magic)+8], pub.id()) {
		return ErrWrongKey
	}
	ephBytes := header[len(magic)+8:]
	eph, err := ecdh.X25519().NewPublicKey(ephBytes)
	if err != nil {
		return err
	}
	shared, err := with.k.ECDH(eph)
	if err != nil {
		return err
	}
	aead, err := streamCipher(shared, ephBytes, pub.k.Bytes())
	if err != nil {
		return err
	}
	buf := make([]byte, chunkSize+tagSize)
	plain := make([]byte, 0, chunkSize)
	for counter := uint64(0); ; counter++ {
		n, err := io.ReadFull(br, buf)
		if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
			return err
		}
		if n < tagSize {
			return errors.New("seal: data is cut off")
		}
		_, peekErr := br.Peek(1)
		last := peekErr == io.EOF
		if peekErr != nil && peekErr != io.EOF {
			return peekErr
		}
		if !last && n != len(buf) {
			return errors.New("seal: damaged data")
		}
		plain, err = aead.Open(plain[:0], nonce(counter, last), buf[:n], nil)
		if err != nil {
			return errors.New("seal: damaged, changed or cut-off data")
		}
		if _, err = w.Write(plain); err != nil {
			return err
		}
		if last {
			return nil
		}
	}
}

// SealValue seals a short value as text ("sb1:<base64>") for a database column.
func SealValue(value string, to *PublicKey) (string, error) {
	var b bytes.Buffer
	if err := Seal(&b, strings.NewReader(value), to); err != nil {
		return "", err
	}
	return valueTag + base64.StdEncoding.EncodeToString(b.Bytes()), nil
}

// OpenValue opens a value made by SealValue.
func OpenValue(sealed string, with *PrivateKey) (string, error) {
	if !strings.HasPrefix(sealed, valueTag) {
		return "", errors.New("seal: not a sealed value")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(sealed, valueTag))
	if err != nil {
		return "", errors.New("seal: damaged value")
	}
	var b bytes.Buffer
	if err = Open(&b, bytes.NewReader(raw), with); err != nil {
		return "", err
	}
	return b.String(), nil
}
