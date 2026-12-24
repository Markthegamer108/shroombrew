package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"math/big"
	"testing"
)

// Dolphin's built-in console identity (Source/Core/Core/IOS/IOSC.cpp): a
// real console's device key, ID and the MS00000002 signature of its device
// certificate.
var (
	dolphinDeviceID   = 0x0403AC68
	dolphinKeyID      = uint32(0x6AAB8C59)
	dolphinPrivateKey = mustHex("00abeec1ddb4a6166b70fd7e5667705755273" + "8a326c54616f762c9ed73f2")
	dolphinNGSig      = mustHex("00d88163b2006b0b5482886381" + "1c007112edb7fd21ab0e500e1fbf78ad37" +
		"00718d8241ee4511c73bac08b683dc05b8a8901fa82a0e4e76ef447299f8")
)

func makeECCCert(issuer, name string, keyID uint32, pub []byte) []byte {
	c := make([]byte, 0x180)
	binary.BigEndian.PutUint32(c, 0x00010002)
	copy(c[0x80:0xC0], issuer)
	binary.BigEndian.PutUint32(c[0xC0:], 2)
	copy(c[0xC4:0x104], name)
	binary.BigEndian.PutUint32(c[0x104:], keyID)
	copy(c[0x108:0x144], pub)
	return c
}

func testPub(priv []byte) []byte {
	p := b233Mul(new(big.Int).SetBytes(priv), b233G)
	return append(p.x.bytes(), p.y.bytes()...)
}

// testSign is ECDSA as IOS does it, with a fixed nonce (tests only).
func testSign(priv, hash []byte, k int64) []byte {
	kk := big.NewInt(k)
	r := new(big.Int).Mod(new(big.Int).SetBytes(b233Mul(kk, b233G).x.bytes()), b233N)
	s := new(big.Int).Mul(r, new(big.Int).SetBytes(priv))
	s.Add(s, new(big.Int).SetBytes(hash))
	s.Mul(s, new(big.Int).ModInverse(kk, b233N)).Mod(s, b233N)
	out := make([]byte, 60)
	r.FillBytes(out[:30])
	s.FillBytes(out[30:])
	return out
}

func dolphinCerts(t *testing.T, apPriv []byte) (ng, ap []byte) {
	t.Helper()
	pub := testPub(dolphinPrivateKey)
	if !(b233Point{x: gfFromBytes(pub[:30]), y: gfFromBytes(pub[30:])}).onCurve() {
		t.Fatal("derived public key is not on the curve")
	}
	ng = makeECCCert("Root-CA00000001-MS00000002", "NG0403ac68", dolphinKeyID, pub)
	copy(ng[4:64], dolphinNGSig)
	ap = makeECCCert("Root-CA00000001-MS00000002-NG0403ac68", "AP0001000248414241", 0, testPub(apPriv))
	h := sha1.Sum(ap[0x80:])
	copy(ap[4:64], testSign(dolphinPrivateKey, h[:], 0x1234567))
	return ng, ap
}

func TestGF233InverseAndCurve(t *testing.T) {
	a := gfFromBytes(mustHex("0123456789abcdef0123456789abcdef0123456789abcdef0123456789ab"))
	if p := gfMul(a, gfInv(a)); !p.isOne() {
		t.Fatalf("a * a^-1 = %x", p.bytes())
	}
	if !b233G.onCurve() {
		t.Fatal("base point is not on the curve")
	}
	if p := b233Mul(b233N, b233G); !p.inf {
		t.Fatal("n * G is not the point at infinity")
	}
}

// The real MS00000002 signature on Dolphin's built-in device certificate
// must verify: this checks the curve code against Nintendo's own data.
func TestDolphinDeviceCertVerifies(t *testing.T) {
	ng, ap := dolphinCerts(t, mustHex("000000000000000000000000000000000000000000000000000000000001"))
	enc := base64.StdEncoding.EncodeToString
	if err := verifyDeviceCert(1<<32|dolphinDeviceID, enc(ng), enc(ap)); err != nil {
		t.Fatal(err)
	}
}

func TestDeviceCertRejectsForgeries(t *testing.T) {
	ng, ap := dolphinCerts(t, mustHex("000000000000000000000000000000000000000000000000000000000001"))
	enc := base64.StdEncoding.EncodeToString
	if verifyDeviceCert(1<<32|0x08EE9E71, enc(ng), enc(ap)) == nil {
		t.Fatal("certificate accepted for another device ID")
	}
	// An edited device ID with the original signature (like an edited keys.bin).
	edited := append([]byte(nil), ng...)
	copy(edited[0xC4:0x104], "NG08ee9e71")
	if verifyDeviceCert(1<<32|0x08EE9E71, enc(edited), enc(ap)) == nil {
		t.Fatal("edited device certificate accepted")
	}
	// An AP certificate signed by some other key.
	other := append([]byte(nil), ap...)
	h := sha1.Sum(other[0x80:])
	copy(other[4:64], testSign(mustHex("0000000000000000000000000000000000000000000000000000000000ff"), h[:], 99))
	if verifyDeviceCert(1<<32|dolphinDeviceID, enc(ng), enc(other)) == nil {
		t.Fatal("AP certificate from another key accepted")
	}
	if verifyDeviceCert(1<<32|dolphinDeviceID, "", "") == nil {
		t.Fatal("missing certificate accepted")
	}
}

func TestDeviceCertConfig(t *testing.T) {
	defer setDeviceCertMode("log")
	defer setDeviceCertExempt("")
	pub := testPub(mustHex("000000000000000000000000000000000000000000000000000000000077"))
	setDeviceCertExempt(" 4444823153, x,12:00, 13:" + hex.EncodeToString(pub))
	if len(deviceCertExempt) != 1 || !bytes.Equal(deviceCertExempt[13], pub) {
		t.Fatalf("exempt = %v (bare IDs and bad keys must be ignored)", deviceCertExempt)
	}
	for in, want := range map[string]string{"enforce": "enforce", "OFF": "off", "": "log", "log": "log"} {
		if setDeviceCertMode(in); deviceCertMode != want {
			t.Fatalf("mode %q = %q, want %q", in, deviceCertMode, want)
		}
	}
}

// An exempt entry only helps a console that holds the pinned key: an edited
// keys.bin (valid key, unsigned ID) passes, a stranger using the same device
// ID with another key does not.
func TestDeviceCertExemptPinned(t *testing.T) {
	defer setDeviceCertExempt("")
	enc := base64.StdEncoding.EncodeToString
	const id = 1<<32 | 0x08EE9E71
	priv := mustHex("000000000000000000000000000000000000000000000000000000000abc")
	mk := func(signer []byte) (string, string) {
		ng := makeECCCert("Root-CA00000001-MS00000002", "NG08ee9e71", 1, testPub(priv))
		ap := makeECCCert("Root-CA00000001-MS00000002-NG08ee9e71", "AP0001000248414241", 0, testPub(mustHex("000000000000000000000000000000000000000000000000000000000001")))
		h := sha1.Sum(ap[0x80:])
		copy(ap[4:64], testSign(signer, h[:], 0x4242))
		return enc(ng), enc(ap)
	}
	ng, ap := mk(priv)
	if verifyDeviceCert(id, ng, ap) == nil {
		t.Fatal("unsigned device certificate verified")
	}
	setDeviceCertExempt("4444823153")
	if exemptCertOK(id, ng, ap) {
		t.Fatal("bare device ID exempted")
	}
	setDeviceCertExempt("4444823153:" + hex.EncodeToString(testPub(priv)))
	if !exemptCertOK(id, ng, ap) {
		t.Fatal("pinned key not accepted")
	}
	if exemptCertOK(id+1, ng, ap) {
		t.Fatal("exemption applied to another device ID")
	}
	if ng2, ap2 := mk(mustHex("000000000000000000000000000000000000000000000000000000000def")); exemptCertOK(id, ng2, ap2) {
		t.Fatal("AP certificate signed by another key accepted")
	}
	setDeviceCertExempt("4444823153:" + hex.EncodeToString(testPub(mustHex("000000000000000000000000000000000000000000000000000000000123"))))
	if exemptCertOK(id, ng, ap) {
		t.Fatal("different pinned key accepted")
	}
}
