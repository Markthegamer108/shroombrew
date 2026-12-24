package wadpatch

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// ReplaceInSWF replaces every literal occurrence in an SWF's tag payloads.
// It handles FWS and CWS files, updates AVM1 action and enclosing tag lengths,
// and preserves the original short/long tag-header form where it remains
// representable. CWS output is valid zlib, though its compressed bytes need
// not match a particular SWF editor's compressor.
func ReplaceInSWF(raw []byte, search, replacement string) ([]byte, error) {
	if len(raw) < 8 {
		return nil, errors.New("SWF header truncated")
	}
	if search == "" {
		return nil, errors.New("SWF search string is empty")
	}
	magic := string(raw[:3])
	if magic != "FWS" && magic != "CWS" {
		return nil, fmt.Errorf("unsupported SWF compression %q", magic)
	}
	version := raw[3]
	declaredSize := binary.LittleEndian.Uint32(raw[4:8])
	var body []byte
	if magic == "FWS" {
		body = append([]byte(nil), raw[8:]...)
	} else {
		zr, err := zlib.NewReader(bytes.NewReader(raw[8:]))
		if err != nil {
			return nil, fmt.Errorf("open SWF zlib stream: %w", err)
		}
		body, err = io.ReadAll(io.LimitReader(zr, 256<<20))
		closeErr := zr.Close()
		if err != nil {
			return nil, fmt.Errorf("inflate SWF: %w", err)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close SWF zlib stream: %w", closeErr)
		}
		if len(body) >= 256<<20 {
			return nil, errors.New("inflated SWF exceeds size limit")
		}
	}
	if declaredSize != uint32(len(body)+8) {
		return nil, fmt.Errorf("SWF declared size %d does not match body size %d", declaredSize, len(body)+8)
	}
	if len(body) == 0 {
		return nil, errors.New("SWF frame header missing")
	}
	rectBits := 5 + 4*int(body[0]>>3)
	frameHeaderSize := (rectBits+7)/8 + 4 // RECT, frame rate and frame count
	if frameHeaderSize > len(body) {
		return nil, errors.New("SWF frame header truncated")
	}
	patchedTags, count, err := rewriteSWFTags(body[frameHeaderSize:], []byte(search), []byte(replacement), 0)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, errors.New("SWF search string was not found in any tag")
	}
	patched := append(append([]byte(nil), body[:frameHeaderSize]...), patchedTags...)
	if uint64(len(patched))+8 > uint64(^uint32(0)) {
		return nil, errors.New("patched SWF too large")
	}
	out := make([]byte, 8)
	copy(out, magic)
	out[3] = version
	binary.LittleEndian.PutUint32(out[4:8], uint32(len(patched)+8))
	if magic == "FWS" {
		return append(out, patched...), nil
	}
	var compressed bytes.Buffer
	zw, err := zlib.NewWriterLevel(&compressed, zlib.DefaultCompression)
	if err != nil {
		return nil, err
	}
	if _, err := zw.Write(patched); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	out = append(out, compressed.Bytes()...)
	return out, nil
}

func rewriteSWFTags(data, search, replacement []byte, depth int) ([]byte, int, error) {
	if depth > 64 {
		return nil, 0, errors.New("SWF sprite nesting too deep")
	}
	var out bytes.Buffer
	replaced := 0
	for pos := 0; pos < len(data); {
		if pos+2 > len(data) {
			return nil, replaced, errors.New("SWF tag header truncated")
		}
		header := binary.LittleEndian.Uint16(data[pos : pos+2])
		code := header >> 6
		tagSize := int(header & 0x3f)
		headerLen := 2
		if tagSize == 0x3f {
			if pos+6 > len(data) {
				return nil, replaced, errors.New("SWF extended tag header truncated")
			}
			n := binary.LittleEndian.Uint32(data[pos+2 : pos+6])
			if uint64(n) > uint64(len(data)-pos-6) {
				return nil, replaced, errors.New("SWF tag payload truncated")
			}
			tagSize = int(n)
			headerLen = 6
		} else if tagSize > len(data)-pos-headerLen {
			return nil, replaced, errors.New("SWF tag payload truncated")
		}
		payloadStart := pos + headerLen
		payloadEnd := payloadStart + tagSize
		payload := append([]byte(nil), data[payloadStart:payloadEnd]...)
		if code == 39 { // DefineSprite: four-byte sprite header + nested tags.
			if len(payload) < 4 {
				return nil, replaced, errors.New("SWF DefineSprite header truncated")
			}
			nested, n, err := rewriteSWFTags(payload[4:], search, replacement, depth+1)
			if err != nil {
				return nil, replaced + n, err
			}
			payload = append(payload[:4], nested...)
			replaced += n
		} else if code == 12 { // DoAction: AVM1 action records.
			actions, n, actionErr := rewriteSWFActions(payload, search, replacement)
			if actionErr != nil {
				return nil, replaced + n, actionErr
			}
			payload = actions
			replaced += n
		} else if code == 59 { // DoInitAction: sprite ID followed by AVM1 actions.
			if len(payload) < 2 {
				return nil, replaced, errors.New("SWF DoInitAction header truncated")
			}
			actions, count, actionErr := rewriteSWFActions(payload[2:], search, replacement)
			if actionErr != nil {
				return nil, replaced + count, actionErr
			}
			payload = append(payload[:2], actions...)
			replaced += count
		} else {
			n := bytes.Count(payload, search)
			if n > 0 {
				payload = bytes.ReplaceAll(payload, search, replacement)
				replaced += n
			}
		}
		if code > 0x3ff {
			return nil, replaced, errors.New("SWF tag code out of range")
		}
		newLen := len(payload)
		// Long tag headers are legal for short bodies too. Keep one when the
		// input used it; only promote a short header when the body no longer fits.
		if newLen < 0x3f && headerLen == 2 {
			var h [2]byte
			binary.LittleEndian.PutUint16(h[:], code<<6|uint16(newLen))
			out.Write(h[:])
		} else {
			var h [6]byte
			binary.LittleEndian.PutUint16(h[:2], code<<6|0x3f)
			binary.LittleEndian.PutUint32(h[2:], uint32(newLen))
			out.Write(h[:])
		}
		out.Write(payload)
		pos = payloadEnd
		if code == 0 {
			// End is the final tag in a frame or sprite. Retain any trailing
			// bytes if a producer placed them after it.
			out.Write(data[pos:])
			break
		}
	}
	return out.Bytes(), replaced, nil
}

// rewriteSWFActions parses AVM1 action records so a changed string also
// updates that action's own UI16 length. Merely adjusting the enclosing SWF
// tag length corrupts ActionPush/ActionConstantPool data because each action
// record has an independent payload length.
func rewriteSWFActions(data, search, replacement []byte) ([]byte, int, error) {
	var out bytes.Buffer
	replaced := 0
	for pos := 0; pos < len(data); {
		code := data[pos]
		pos++
		out.WriteByte(code)
		if code == 0 {
			out.Write(data[pos:])
			break
		}
		if code < 0x80 {
			continue
		}
		if pos+2 > len(data) {
			return nil, replaced, errors.New("SWF action length truncated")
		}
		size := int(binary.LittleEndian.Uint16(data[pos : pos+2]))
		pos += 2
		if size > len(data)-pos {
			return nil, replaced, errors.New("SWF action payload truncated")
		}
		payload := data[pos : pos+size]
		pos += size
		count := bytes.Count(payload, search)
		if count > 0 {
			payload = bytes.ReplaceAll(payload, search, replacement)
			replaced += count
		}
		if len(payload) > 0xffff {
			return nil, replaced, errors.New("patched SWF action exceeds UI16 length")
		}
		var length [2]byte
		binary.LittleEndian.PutUint16(length[:], uint16(len(payload)))
		out.Write(length[:])
		out.Write(payload)
	}
	return out.Bytes(), replaced, nil
}
