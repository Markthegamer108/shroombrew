// Package wadpatch implements on-the-fly patching of Wii channel WADs.
//
// The binary structures here intentionally mirror the subset of libWiiPy
// used by the WiiLink and ReviveMii patchers so rebuilt WADs are byte-for-byte
// compatible with their releases, while keeping all data in bounded memory.
package wadpatch

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"errors"
)

var (
	commonKey      = mustHex("ebe42a225e8593e448d9c5457381aaf7")
	koreanKey      = mustHex("63b82bb4f4614e2e13f2fefbba4c9b7e")
	vwiiKey        = mustHex("30bfc76e7c19afbb23163330ced7c28d")
	developmentKey = mustHex("a1604a6a7123b529ae8bec32c816fcaa")
)

func mustHex(s string) []byte {
	b, err := hexDecode(s)
	if err != nil {
		panic(err)
	}
	return b
}

func hexDecode(s string) ([]byte, error) {
	out := make([]byte, len(s)/2)
	for i := 0; i < len(out); i++ {
		hi, ok1 := hexNibble(s[2*i])
		lo, ok2 := hexNibble(s[2*i+1])
		if !ok1 || !ok2 {
			return nil, errors.New("invalid hex")
		}
		out[i] = hi<<4 | lo
	}
	return out, nil
}

func hexNibble(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// commonKeyFor mirrors libWiiPy's get_common_key: unknown indexes fall back
// to the retail common key; the development key only replaces index 0.
func commonKeyFor(index int, dev bool) []byte {
	switch index {
	case 0:
		if dev {
			return developmentKey
		}
		return commonKey
	case 1:
		return koreanKey
	case 2:
		return vwiiKey
	default:
		return commonKey
	}
}

func titleKeyIV(titleID []byte) []byte {
	iv := make([]byte, 16)
	copy(iv, titleID)
	return iv
}

// DecryptTitleKey decrypts a 16-byte encrypted title key.
func DecryptTitleKey(enc []byte, commonKeyIndex int, titleID [8]byte, dev bool) ([]byte, error) {
	if len(enc) != 16 {
		return nil, errors.New("encrypted title key must be 16 bytes")
	}
	block, err := aes.NewCipher(commonKeyFor(commonKeyIndex, dev))
	if err != nil {
		return nil, err
	}
	out := make([]byte, 16)
	cipher.NewCBCDecrypter(block, titleKeyIV(titleID[:])).CryptBlocks(out, enc)
	return out, nil
}

// EncryptTitleKey encrypts a 16-byte title key.
func EncryptTitleKey(key []byte, commonKeyIndex int, titleID [8]byte, dev bool) ([]byte, error) {
	if len(key) != 16 {
		return nil, errors.New("title key must be 16 bytes")
	}
	block, err := aes.NewCipher(commonKeyFor(commonKeyIndex, dev))
	if err != nil {
		return nil, err
	}
	out := make([]byte, 16)
	cipher.NewCBCEncrypter(block, titleKeyIV(titleID[:])).CryptBlocks(out, key)
	return out, nil
}

func contentIV(index uint16) []byte {
	iv := make([]byte, 16)
	iv[0] = byte(index >> 8)
	iv[1] = byte(index)
	return iv
}

// DecryptContent decrypts encrypted content bytes and trims the result to
// contentLength. The input length must be a multiple of 16.
func DecryptContent(enc []byte, titleKey []byte, contentIndex uint16, contentLength uint64) ([]byte, error) {
	if len(titleKey) != 16 {
		return nil, errors.New("title key must be 16 bytes")
	}
	if len(enc)%16 != 0 {
		return nil, errors.New("encrypted content length is not a multiple of 16")
	}
	if contentLength > uint64(len(enc)) {
		return nil, errors.New("content length exceeds encrypted data")
	}
	block, err := aes.NewCipher(titleKey)
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(enc))
	cipher.NewCBCDecrypter(block, contentIV(contentIndex)).CryptBlocks(out, enc)
	return out[:contentLength], nil
}

// EncryptContent encrypts plaintext the way libWiiPy does: the plaintext is
// zero-padded to a 16-byte boundary (no extra block when already aligned) and
// encrypted with the content index as IV.
func EncryptContent(dec []byte, titleKey []byte, contentIndex uint16) ([]byte, error) {
	if len(titleKey) != 16 {
		return nil, errors.New("title key must be 16 bytes")
	}
	block, err := aes.NewCipher(titleKey)
	if err != nil {
		return nil, err
	}
	if rem := len(dec) % 16; rem != 0 {
		padded := make([]byte, len(dec)+16-rem)
		copy(padded, dec)
		dec = padded
	}
	if len(dec) == 0 {
		return []byte{}, nil
	}
	out := make([]byte, len(dec))
	cipher.NewCBCEncrypter(block, contentIV(contentIndex)).CryptBlocks(out, dec)
	return out, nil
}

func alignUp(v, a int) int {
	if rem := v % a; rem != 0 {
		return v + a - rem
	}
	return v
}

func alignUp64(v uint64, a uint64) uint64 {
	if rem := v % a; rem != 0 {
		return v + a - rem
	}
	return v
}

func zeroPad(buf *bytes.Buffer, alignment int) {
	for buf.Len()%alignment != 0 {
		buf.WriteByte(0)
	}
}
