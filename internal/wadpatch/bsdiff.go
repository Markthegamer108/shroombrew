package wadpatch

import (
	"bytes"
	"compress/bzip2"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// bsdiff off_t is a sign-magnitude little-endian 64-bit integer.
func offtIn(b []byte) int64 {
	y := int64(b[7] & 0x7f)
	for i := 6; i >= 0; i-- {
		y = y*256 + int64(b[i])
	}
	if b[7]&0x80 != 0 {
		y = -y
	}
	return y
}

type bsdiffStreams struct {
	ctrl  []byte
	diff  []byte
	extra []byte
}

func readBSDIFFStreams(patch []byte) (*bsdiffStreams, int64, error) {
	if len(patch) < 32 || string(patch[:8]) != "BSDIFF40" {
		return nil, 0, errors.New("not a BSDIFF40 patch")
	}
	ctrlLen := offtIn(patch[8:16])
	diffLen := offtIn(patch[16:24])
	newSize := offtIn(patch[24:32])
	if ctrlLen < 0 || diffLen < 0 || newSize < 0 {
		return nil, 0, errors.New("negative bsdiff header length")
	}
	endCtrl := int64(32) + ctrlLen
	endDiff := endCtrl + diffLen
	if endCtrl < 32 || endDiff < endCtrl || endDiff > int64(len(patch)) {
		return nil, 0, errors.New("bsdiff streams out of range")
	}
	decompress := func(b []byte) ([]byte, error) {
		zr := bzip2.NewReader(bytes.NewReader(b))
		out, err := io.ReadAll(zr)
		if err != nil {
			return nil, err
		}
		return out, nil
	}
	s := &bsdiffStreams{}
	var err error
	if s.ctrl, err = decompress(patch[32:endCtrl]); err != nil {
		return nil, 0, fmt.Errorf("bsdiff control stream: %w", err)
	}
	if s.diff, err = decompress(patch[endCtrl:endDiff]); err != nil {
		return nil, 0, fmt.Errorf("bsdiff diff stream: %w", err)
	}
	if s.extra, err = decompress(patch[endDiff:]); err != nil {
		return nil, 0, fmt.Errorf("bsdiff extra stream: %w", err)
	}
	return s, newSize, nil
}

// BSDiffNewSize returns the output size recorded in a BSDIFF40 header.
func BSDiffNewSize(patch []byte) (int64, error) {
	if len(patch) < 32 || string(patch[:8]) != "BSDIFF40" {
		return 0, errors.New("not a BSDIFF40 patch")
	}
	n := offtIn(patch[24:32])
	if n < 0 {
		return 0, errors.New("negative bsdiff output size")
	}
	return n, nil
}

// ApplyBSDiff applies a BSDIFF40 patch (bzip2 control, diff and extra
// streams) to old and returns the patched bytes.
func ApplyBSDiff(old, patch []byte) ([]byte, error) {
	s, newSize, err := readBSDIFFStreams(patch)
	if err != nil {
		return nil, err
	}
	if newSize > int64(1)<<31 {
		return nil, errors.New("bsdiff output too large")
	}
	out := make([]byte, int(newSize))
	var oldPos, newPos int64
	ctrlPos, diffPos, extraPos := 0, 0, 0
	for newPos < newSize {
		if ctrlPos+24 > len(s.ctrl) {
			return nil, errors.New("bsdiff control stream truncated")
		}
		x := offtIn(s.ctrl[ctrlPos : ctrlPos+8])
		y := offtIn(s.ctrl[ctrlPos+8 : ctrlPos+16])
		z := offtIn(s.ctrl[ctrlPos+16 : ctrlPos+24])
		ctrlPos += 24
		if x < 0 || y < 0 || newPos+x > newSize || diffPos+int(x) > len(s.diff) || extraPos+int(y) > len(s.extra) {
			return nil, errors.New("corrupt bsdiff control entry")
		}
		for i := int64(0); i < x; i++ {
			var ob byte
			if op := oldPos + i; op >= 0 && op < int64(len(old)) {
				ob = old[op]
			}
			out[newPos+i] = s.diff[diffPos+int(i)] + ob
		}
		newPos += x
		oldPos += x
		diffPos += int(x)
		copy(out[newPos:newPos+y], s.extra[extraPos:extraPos+int(y)])
		newPos += y
		extraPos += int(y)
		oldPos += z
	}
	return out, nil
}

// encodeOffT writes a sign-magnitude 64-bit integer, exposed for tests.
func encodeOffT(v int64) [8]byte {
	var b [8]byte
	neg := v < 0
	if neg {
		v = -v
	}
	for i := 0; i < 7; i++ {
		b[i] = byte(v)
		v >>= 8
	}
	b[7] = byte(v)
	if neg {
		b[7] |= 0x80
	}
	return b
}

var _ = binary.BigEndian
