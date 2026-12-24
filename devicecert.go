package main

// Device certificate check for IAS Register.
//
// Every Wii has an ECC key pair in its OTP and a device ("NG") certificate for
// it, signed by Nintendo's MS00000002 key. The certificate's name holds the
// console's device ID. When the Shop registers, it sends that certificate
// (DeviceCert), an "AP" certificate signed with the console's private key
// (CertChain) and a signature made with the AP key (Signature).
//
// Checking DeviceCert against MS00000002 and CertChain against DeviceCert
// shows that the device ID is a real console's and that the sender holds
// that console's private key, so a made-up device ID cannot register.
// Dolphin's built-in keys are a real console's and pass; every Dolphin
// install using them shares one device ID, and the per-serial accounts
// (initUserbaseKey) keep those installs apart.
//
// The curve is sect233r1 (NIST B-233): y² + xy = x³ + x² + b over
// GF(2^233) with the reduction polynomial z^233 + z^74 + 1. Certificates
// hash with SHA-1 from the issuer field to the end.

import (
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"
	"strconv"
	"strings"
)

// gf233 is a GF(2^233) element, bit i of the polynomial in word i/64.
type gf233 [4]uint64

func gfFromBytes(b []byte) gf233 { // 30 bytes, big-endian
	var p [32]byte
	copy(p[2:], b)
	return gf233{
		binary.BigEndian.Uint64(p[24:]), binary.BigEndian.Uint64(p[16:]),
		binary.BigEndian.Uint64(p[8:]), binary.BigEndian.Uint64(p[0:]),
	}
}

func (a gf233) bytes() []byte {
	var p [32]byte
	binary.BigEndian.PutUint64(p[0:], a[3])
	binary.BigEndian.PutUint64(p[8:], a[2])
	binary.BigEndian.PutUint64(p[16:], a[1])
	binary.BigEndian.PutUint64(p[24:], a[0])
	return p[2:]
}

func (a gf233) isZero() bool { return a[0]|a[1]|a[2]|a[3] == 0 }
func (a gf233) isOne() bool  { return a[0] == 1 && a[1]|a[2]|a[3] == 0 }

func gfAdd(a, b gf233) gf233 { return gf233{a[0] ^ b[0], a[1] ^ b[1], a[2] ^ b[2], a[3] ^ b[3]} }

func gfMul(a, b gf233) gf233 {
	var r [8]uint64
	for i := 0; i < 233; i++ {
		if a[i/64]>>(i%64)&1 == 0 {
			continue
		}
		w, s := i/64, uint(i%64)
		for j := 0; j < 4; j++ {
			r[w+j] ^= b[j] << s
			if s != 0 {
				r[w+j+1] ^= b[j] >> (64 - s)
			}
		}
	}
	return gfReduce(r)
}

// gfReduce reduces a product of up to 465 bits: z^233 = z^74 + 1.
func gfReduce(r [8]uint64) gf233 {
	for i := 464; i >= 233; i-- {
		if r[i/64]>>(i%64)&1 == 0 {
			continue
		}
		r[i/64] ^= 1 << (i % 64)
		j := i - 233
		r[j/64] ^= 1 << (j % 64)
		j += 74
		r[j/64] ^= 1 << (j % 64)
	}
	return gf233{r[0], r[1], r[2], r[3]}
}

func gfDegree(a gf233) int {
	for w := 3; w >= 0; w-- {
		if a[w] != 0 {
			for b := 63; b >= 0; b-- {
				if a[w]>>b&1 != 0 {
					return w*64 + b
				}
			}
		}
	}
	return -1
}

func gfShr1(a gf233) gf233 {
	return gf233{a[0]>>1 | a[1]<<63, a[1]>>1 | a[2]<<63, a[2]>>1 | a[3]<<63, a[3] >> 1}
}

// gfPoly is the reduction polynomial z^233 + z^74 + 1.
var gfPoly = gf233{1, 1 << 10, 0, 1 << 41}

// gfInv is the binary extended Euclidean algorithm (Hankerson et al., 2.49).
func gfInv(a gf233) gf233 {
	u, v := a, gfPoly
	g1, g2 := gf233{1}, gf233{}
	for !u.isOne() && !v.isOne() {
		for u[0]&1 == 0 {
			u = gfShr1(u)
			if g1[0]&1 != 0 {
				g1 = gfAdd(g1, gfPoly)
			}
			g1 = gfShr1(g1)
		}
		for v[0]&1 == 0 {
			v = gfShr1(v)
			if g2[0]&1 != 0 {
				g2 = gfAdd(g2, gfPoly)
			}
			g2 = gfShr1(g2)
		}
		if gfDegree(u) > gfDegree(v) {
			u, g1 = gfAdd(u, v), gfAdd(g1, g2)
		} else {
			v, g2 = gfAdd(v, u), gfAdd(g2, g1)
		}
	}
	if u.isOne() {
		return g1
	}
	return g2
}

// b233Point is an affine point; inf marks the point at infinity.
type b233Point struct {
	x, y gf233
	inf  bool
}

var (
	b233B = gfFromBytes(mustHex("0066647ede6c332c7f8c0923bb58213b333b20e9ce4281fe115f7d8f90ad"))
	b233G = b233Point{
		x: gfFromBytes(mustHex("00fac9dfcbac8313bb2139f1bb755fef65bc391f8b36f8f8eb7371fd558b")),
		y: gfFromBytes(mustHex("01006a08a41903350678e58528bebf8a0beff867a7ca36716f7e01f81052")),
	}
	b233N, _ = new(big.Int).SetString("1000000000000000000000000000013e974e72f8a6922031d2603cfe0d7", 16)
)

func mustHex(s string) []byte {
	b := make([]byte, len(s)/2)
	for i := range b {
		fmt.Sscanf(s[2*i:2*i+2], "%02x", &b[i])
	}
	return b
}

func (p b233Point) onCurve() bool {
	if p.inf {
		return true
	}
	// y² + xy = x³ + x² + b
	x2 := gfMul(p.x, p.x)
	l := gfAdd(gfMul(p.y, p.y), gfMul(p.x, p.y))
	r := gfAdd(gfAdd(gfMul(x2, p.x), x2), b233B)
	return l == r
}

func b233Double(p b233Point) b233Point {
	if p.inf || p.x.isZero() {
		return b233Point{inf: true}
	}
	s := gfAdd(p.x, gfMul(p.y, gfInv(p.x)))
	x3 := gfAdd(gfAdd(gfMul(s, s), s), gf233{1})
	y3 := gfAdd(gfMul(p.x, p.x), gfMul(gfAdd(s, gf233{1}), x3))
	return b233Point{x: x3, y: y3}
}

func b233Add(p, q b233Point) b233Point {
	if p.inf {
		return q
	}
	if q.inf {
		return p
	}
	dx := gfAdd(p.x, q.x)
	if dx.isZero() {
		if p.y == q.y {
			return b233Double(p)
		}
		return b233Point{inf: true}
	}
	s := gfMul(gfAdd(p.y, q.y), gfInv(dx))
	x3 := gfAdd(gfAdd(gfAdd(gfMul(s, s), s), dx), gf233{1})
	y3 := gfAdd(gfAdd(gfMul(s, gfAdd(p.x, x3)), x3), p.y)
	return b233Point{x: x3, y: y3}
}

func b233Mul(k *big.Int, p b233Point) b233Point {
	r := b233Point{inf: true}
	for i := k.BitLen() - 1; i >= 0; i-- {
		r = b233Double(r)
		if k.Bit(i) == 1 {
			r = b233Add(r, p)
		}
	}
	return r
}

// eccVerify checks a 60-byte (r||s) signature over a SHA-1 hash with a
// 60-byte (x||y) public key, as IOS does.
func eccVerify(pub, sig []byte, hash []byte) bool {
	if len(pub) != 60 || len(sig) != 60 {
		return false
	}
	q := b233Point{x: gfFromBytes(pub[:30]), y: gfFromBytes(pub[30:])}
	if !q.onCurve() || (q.x.isZero() && q.y.isZero()) {
		return false
	}
	r := new(big.Int).SetBytes(sig[:30])
	s := new(big.Int).SetBytes(sig[30:])
	if r.Sign() <= 0 || s.Sign() <= 0 || r.Cmp(b233N) >= 0 || s.Cmp(b233N) >= 0 {
		return false
	}
	e := new(big.Int).SetBytes(hash)
	w := new(big.Int).ModInverse(s, b233N)
	u1 := new(big.Int).Mod(new(big.Int).Mul(e, w), b233N)
	u2 := new(big.Int).Mod(new(big.Int).Mul(r, w), b233N)
	x := b233Add(b233Mul(u1, b233G), b233Mul(u2, q))
	if x.inf {
		return false
	}
	v := new(big.Int).Mod(new(big.Int).SetBytes(x.x.bytes()), b233N)
	return v.Cmp(r) == 0
}

// ms00000002Key is the public key of Nintendo's retail device-certificate
// signer (key ID f2a1f812), from the MS00000002 certificate in the System
// Menu; that certificate verifies against Root-CA00000001 from cert.sys.
var ms00000002Key = mustHex("00fd5604182cf175092100c308ae4839911b6f9fa1d53a95af083349472b" +
	"0001713169b591ffd30cbf73da7664ba8d0df95b4d1104446435c0eda42f")

// eccCert is an ECC-signed certificate (0x180 bytes): signature type,
// signature (r||s), padding, issuer, key type, name, key ID, public key.
type eccCert struct {
	sig, pub, signed []byte
	issuer, name     string
}

func parseECCCert(b []byte) (eccCert, error) {
	if len(b) != 0x180 {
		return eccCert{}, fmt.Errorf("certificate is %d bytes, want 384", len(b))
	}
	if binary.BigEndian.Uint32(b) != 0x00010002 {
		return eccCert{}, errors.New("certificate is not ECC-signed")
	}
	if binary.BigEndian.Uint32(b[0xC0:]) != 2 {
		return eccCert{}, errors.New("certificate key is not ECC")
	}
	str := func(f []byte) string {
		if i := bytes.IndexByte(f, 0); i >= 0 {
			f = f[:i]
		}
		return string(f)
	}
	return eccCert{
		sig: b[4:64], pub: b[0x108:0x144], signed: b[0x80:],
		issuer: str(b[0x80:0xC0]), name: str(b[0xC4:0x104]),
	}, nil
}

func (c eccCert) signedBy(pub []byte) bool {
	h := sha1.Sum(c.signed)
	return eccVerify(pub, c.sig, h[:])
}

func decodeCertField(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawStdEncoding.DecodeString(strings.TrimRight(s, "="))
}

// verifyDeviceCert checks a Register request's DeviceCert and CertChain for
// the device ID it registers. It reports the first thing that is wrong.
func verifyDeviceCert(deviceID int, deviceCert, certChain string) error {
	if deviceCert == "" || certChain == "" {
		return errors.New("no device certificate")
	}
	ngRaw, err := decodeCertField(deviceCert)
	if err != nil {
		return errors.New("device certificate is not base64")
	}
	ng, err := parseECCCert(ngRaw)
	if err != nil {
		return fmt.Errorf("device certificate: %w", err)
	}
	if ng.issuer != "Root-CA00000001-MS00000002" {
		return fmt.Errorf("device certificate issuer %q", ng.issuer)
	}
	// The SOAP device ID carries the console type above the low 32 bits;
	// the certificate names only the low 32.
	wantName := fmt.Sprintf("NG%08x", uint32(deviceID))
	if ng.name != wantName {
		return errors.New("device certificate is for another device ID")
	}
	if !ng.signedBy(ms00000002Key) {
		return errors.New("device certificate signature is invalid")
	}
	apRaw, err := decodeCertField(certChain)
	if err != nil {
		return errors.New("AP certificate is not base64")
	}
	if len(apRaw) > 0x180 {
		apRaw = apRaw[:0x180]
	}
	ap, err := parseECCCert(apRaw)
	if err != nil {
		return fmt.Errorf("AP certificate: %w", err)
	}
	if ap.issuer != ng.issuer+"-"+wantName {
		// The issuer names a console (…-NGxxxxxxxx); this error is logged.
		return errors.New("AP certificate is issued by another device")
	}
	if !ap.signedBy(ng.pub) {
		return errors.New("AP certificate is not signed by the device key")
	}
	return nil
}

// deviceCertMode is "enforce" (refuse a Register that fails the check),
// "log" (report only) or "off". Config: <DeviceCertCheck>.
var deviceCertMode = "log"

// deviceCertExempt lists devices that may skip the check (config
// <DeviceCertExempt>: comma-separated "deviceID:publicKey", the key being the
// device certificate's 60-byte public key (x||y) in hex). An exempt console
// must still present a device certificate for its ID that carries exactly
// that key, and an AP certificate signed by it. Entries without a valid key
// are ignored, so knowing a device ID is never enough.
var deviceCertExempt = map[int][]byte{}

func setDeviceCertExempt(v string) {
	deviceCertExempt = map[int][]byte{}
	for _, f := range strings.Split(v, ",") {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		idPart, keyPart, _ := strings.Cut(f, ":")
		var id int
		if _, err := fmt.Sscan(strings.TrimSpace(idPart), &id); err != nil || id <= 0 {
			log.Printf("config: DeviceCertExempt entry %q is not a device ID; ignored", f)
			continue
		}
		key, err := hex.DecodeString(strings.TrimSpace(keyPart))
		if err != nil || len(key) != 60 || !(b233Point{x: gfFromBytes(key[:30]), y: gfFromBytes(key[30:])}).onCurve() {
			log.Printf("config: DeviceCertExempt entry for %d has no valid public key (want deviceID:120 hex digits); ignored", id)
			continue
		}
		deviceCertExempt[id] = key
	}
}

// exemptCertOK reports whether a console whose certificate failed the check
// is a configured exempt device: its device certificate names its ID and
// carries the pinned key, and its AP certificate is signed with that key.
func exemptCertOK(deviceID int, deviceCert, certChain string) bool {
	key, ok := deviceCertExempt[deviceID]
	if !ok {
		return false
	}
	ngRaw, err := decodeCertField(deviceCert)
	if err != nil {
		return false
	}
	ng, err := parseECCCert(ngRaw)
	if err != nil || ng.name != fmt.Sprintf("NG%08x", uint32(deviceID)) || !bytes.Equal(ng.pub, key) {
		return false
	}
	apRaw, err := decodeCertField(certChain)
	if err != nil {
		return false
	}
	if len(apRaw) > 0x180 {
		apRaw = apRaw[:0x180]
	}
	ap, err := parseECCCert(apRaw)
	return err == nil && ap.issuer == ng.issuer+"-"+ng.name && ap.signedBy(key)
}

func setDeviceCertMode(v string) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "enforce", "on", "true":
		deviceCertMode = "enforce"
	case "off", "false":
		deviceCertMode = "off"
	default:
		deviceCertMode = "log"
	}
}

// checkRegisterCert runs the check for a Register request. It returns false
// (and writes the SOAP error) only when the request must be refused.
func checkRegisterCert(e *Envelope) bool {
	if deviceCertMode == "off" {
		return true
	}
	cert, _ := e.getKey("DeviceCert")
	chain, _ := e.getKey("CertChain")
	err := verifyDeviceCert(e.DeviceId(), cert, chain)
	if err != nil && exemptCertOK(e.DeviceId(), cert, chain) {
		log.Printf("ias Register: device certificate check skipped for exempt console %s (pinned key matched): %v", logDeviceTag(e.DeviceId()), err)
		return true
	}
	if _, listed := deviceCertExempt[e.DeviceId()]; err != nil && listed {
		log.Printf("ias Register: exempt console %s presented a different key; not exempt", logDeviceTag(e.DeviceId()))
	}
	if err == nil {
		log.Printf("ias Register: device certificate OK for console %s", logDeviceTag(e.DeviceId()))
		return true
	}
	log.Printf("ias Register: device certificate check failed for console %s (%s): %v%s", logDeviceTag(e.DeviceId()), deviceCertMode, err, apChainNote(cert, chain))
	if deviceCertMode != "enforce" {
		return true
	}
	e.Error(7, "this console's device certificate could not be verified", err)
	return false
}

// apChainNote says whether the AP certificate is signed by the device
// certificate's key even when the device certificate itself failed, so the
// log shows which link of the chain broke.
func apChainNote(deviceCert, certChain string) string {
	ngRaw, err1 := decodeCertField(deviceCert)
	apRaw, err2 := decodeCertField(certChain)
	if err1 != nil || err2 != nil || len(apRaw) < 0x180 {
		return ""
	}
	ng, err1 := parseECCCert(ngRaw)
	ap, err2 := parseECCCert(apRaw[:0x180])
	if err1 != nil || err2 != nil {
		return ""
	}
	if ap.signedBy(ng.pub) {
		return " (AP certificate is signed by the device key)"
	}
	return " (AP certificate is not signed by the device key either)"
}

// logDeviceTag names a console in the program log without its device ID: a
// short keyed fingerprint tells repeated registrations of one console apart,
// but cannot be turned back into the ID without the server's secret key.
func logDeviceTag(id int) string {
	return "c-" + hmacHex("log-device", strconv.Itoa(id))[:10]
}
