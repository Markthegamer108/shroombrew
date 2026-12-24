package wadpatch

// The Wiimmfi WAD URL and security patch follows WiiWare-Patcher v2.3.0
// (AGPL-3.0). Its upstream source credits MrBean35000vr and Leseratte for the
// Wiimmfi security-update routine.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	lzx11Magic   = 0x11
	lzx40Magic   = 0x40
	lzxWindow    = 0x1000
	lzxThreshold = 2
	lzxShortMax  = 0x10
	lzxMediumMax = 0x110
	lzxLongMax   = 0x10110
	lzxRawMax    = 0x00ffffff
)

// PatchWiiWare applies the URL rewrites and the Wiimmfi WiiWare security
// patch used by WiiWare-Patcher. LZ40 inputs are decoded and re-encoded as
// LZ11, matching WiiWare-Patcher's lzx -evb step.
func PatchWiiWare(data []byte) ([]byte, error) {
	compressed := len(data) > 0 && (data[0] == lzx11Magic || data[0] == lzx40Magic)
	plain := append([]byte(nil), data...)
	if compressed {
		var err error
		plain, err = decodeLZX(data)
		if err != nil {
			return nil, fmt.Errorf("decode LZX: %w", err)
		}
	}
	replaceWiiWareURLs(plain)
	if err := patchWiimmfiSecurity(plain); err != nil {
		return nil, err
	}
	if compressed {
		packed, err := encodeLZX11(plain)
		if err != nil {
			return nil, fmt.Errorf("encode LZX: %w", err)
		}
		return packed, nil
	}
	return plain, nil
}

func decodeLZX(data []byte) ([]byte, error) {
	if len(data) < 4 || (data[0] != lzx11Magic && data[0] != lzx40Magic) {
		return nil, errors.New("invalid LZX header")
	}
	want := int(data[1]) | int(data[2])<<8 | int(data[3])<<16
	if want < 0 || want > 128<<20 {
		return nil, errors.New("LZX output size exceeds limit")
	}
	out := make([]byte, 0, want)
	pos := 4
	for len(out) < want {
		if pos >= len(data) {
			return nil, errors.New("LZX flags truncated")
		}
		flags := data[pos]
		pos++
		if data[0] == lzx40Magic {
			flags = -flags
		}
		for mask := byte(0x80); mask != 0 && len(out) < want; mask >>= 1 {
			if flags&mask == 0 {
				if pos >= len(data) {
					return nil, errors.New("LZX literal truncated")
				}
				out = append(out, data[pos])
				pos++
				continue
			}
			var length, distance int
			if data[0] == lzx11Magic {
				if pos+2 > len(data) {
					return nil, errors.New("LZ11 match truncated")
				}
				word := int(data[pos])<<8 | int(data[pos+1])
				pos += 2
				tmp := word >> 12
				threshold := 0
				if tmp < 2 {
					word &= 0xfff
					if pos >= len(data) {
						return nil, errors.New("LZ11 extended match truncated")
					}
					word = word<<8 | int(data[pos])
					pos++
					threshold = 0x10
					if tmp != 0 {
						if pos >= len(data) {
							return nil, errors.New("LZ11 long match truncated")
						}
						word = word<<8 | int(data[pos])
						pos++
						threshold = 0x110
					}
				}
				length = (word >> 12) + threshold + 1
				distance = (word & 0xfff) + 1
			} else {
				if pos+2 > len(data) {
					return nil, errors.New("LZ40 match truncated")
				}
				word := int(data[pos]) | int(data[pos+1])<<8
				pos += 2
				tmp := word & 0xf
				if tmp < 2 {
					if pos >= len(data) {
						return nil, errors.New("LZ40 extended match truncated")
					}
					length = int(data[pos])
					pos++
					threshold := 0x10
					if tmp != 0 {
						if pos >= len(data) {
							return nil, errors.New("LZ40 long match truncated")
						}
						length |= int(data[pos]) << 8
						pos++
						threshold = 0x110
					}
					length += threshold
				} else {
					length = tmp
				}
				distance = word >> 4
			}
			if distance <= 0 || distance > len(out) {
				return nil, errors.New("LZX back-reference is out of range")
			}
			if length > want-len(out) {
				length = want - len(out)
			}
			for i := 0; i < length; i++ {
				out = append(out, out[len(out)-distance])
			}
		}
	}
	return out, nil
}

func lzxKey(data []byte, at int) uint32 {
	return uint32(data[at])<<16 | uint32(data[at+1])<<8 | uint32(data[at+2])
}

// encodeLZX11 is a Go port of the WiiWare-Patcher lzx -evb encoder. Its
// longest-match and distance tie-break rules intentionally mirror lzx.c so
// existing patch output hashes remain reproducible.
func encodeLZX11(data []byte) ([]byte, error) {
	if len(data) > lzxRawMax {
		return nil, errors.New("LZX input exceeds 24-bit size")
	}
	out := make([]byte, 4)
	out[0] = lzx11Magic
	out[1] = byte(len(data))
	out[2] = byte(len(data) >> 8)
	out[3] = byte(len(data) >> 16)
	if len(data) < 3 {
		return append(out, data...), nil
	}

	// Each position links to the previous input position with the same
	// three-byte prefix. This bounds indexing memory to roughly four bytes
	// per input byte instead of allocating a slice for every distinct key.
	prev := make([]int32, len(data))
	for i := range prev {
		prev[i] = -1
	}
	head := make(map[uint32]int32, len(data)/3)
	inserted := 0
	raw := 0
	var mask byte
	flagAt := 0
	for raw < len(data) {
		for inserted < raw {
			if inserted+2 < len(data) {
				key := lzxKey(data, inserted)
				if old, ok := head[key]; ok {
					prev[inserted] = old
				}
				head[key] = int32(inserted)
			}
			inserted++
		}
		mask >>= 1
		if mask == 0 {
			flagAt = len(out)
			out = append(out, 0)
			mask = 0x80
		}

		bestLen, bestDistance := lzxThreshold, 0
		maxDistance := raw
		if maxDistance > lzxWindow {
			maxDistance = lzxWindow
		}
		remaining := len(data) - raw
		maxLen := lzxLongMax
		if remaining < maxLen {
			maxLen = remaining
		}
		if remaining >= 3 && maxDistance >= 2 {
			candidate, found := head[lzxKey(data, raw)]
			for found && candidate >= 0 {
				distance := raw - int(candidate)
				if distance > maxDistance {
					break
				}
				if distance >= 2 {
					n := 0
					for n < maxLen && data[raw+n] == data[int(candidate)+n] {
						n++
					}
					if n > bestLen || (n == bestLen && distance > bestDistance) {
						bestLen = n
						bestDistance = distance
					}
					if n == maxLen && distance == maxDistance {
						break
					}
				}
				candidate = prev[candidate]
			}
		}
		if bestLen > lzxThreshold {
			out[flagAt] |= mask
			raw += bestLen
			d := bestDistance - 1
			if bestLen > lzxMediumMax {
				n := bestLen - lzxMediumMax - 1
				out = append(out,
					byte(0x10|(n>>12)),
					byte(n>>4),
					byte((n&0xf)<<4|d>>8),
					byte(d),
				)
			} else if bestLen > lzxShortMax {
				n := bestLen - lzxShortMax - 1
				out = append(out,
					byte(n>>4),
					byte((n&0xf)<<4|d>>8),
					byte(d),
				)
			} else {
				out = append(out, byte((bestLen-1)<<4|d>>8), byte(d))
			}
		} else {
			out = append(out, data[raw])
			raw++
		}
	}
	return out, nil
}

func replaceWiiWareURLs(data []byte) {
	https := []byte("https://")
	domain := []byte("nintendowifi.net")
	wii := []byte("wiimmfi.de")
	for from := 0; ; {
		at := bytes.Index(data[from:], https)
		if at < 0 {
			break
		}
		at += from
		end := bytes.IndexByte(data[at:], 0)
		if end < 0 {
			break
		}
		end += at
		url := append([]byte(nil), data[at:end]...)
		if len(url) > 4 {
			url = append(url[:4], url[5:]...)
		}
		if hit := bytes.Index(url, domain); hit >= 0 {
			url = append(url[:hit], append(wii, url[hit+len(domain):]...)...)
		}
		copy(data[at:end], url)
		for i := at + len(url); i < end; i++ {
			data[i] = 0
		}
		from = at + 1
	}
	for from := 0; ; {
		at := bytes.Index(data[from:], domain)
		if at < 0 {
			break
		}
		at += from
		end := bytes.IndexByte(data[at:], 0)
		if end < 0 {
			break
		}
		end += at
		tail := data[at:end]
		suffix := append([]byte(nil), tail[len(domain):]...)
		copy(tail, wii)
		copy(tail[len(wii):], suffix)
		for i := len(wii) + len(suffix); i < len(tail); i++ {
			tail[i] = 0
		}
		from = at + 1
	}
}

var p2pOpcodesV1 = [...]byte{32, 32, 21, 21, 21, 21, 20, 20, 31, 40, 21, 20, 20, 31, 31, 10, 20, 36, 21, 44, 36, 16}
var p2pOpcodesV2 = [...]byte{32, 32, 21, 21, 20, 21, 20, 21, 31, 40, 21, 20, 20, 31, 31, 10, 20, 36, 21, 44, 36, 16}
var masterOpcodesV1 = [...]byte{21, 21, 21, 21, 40, 20, 20, 20, 20, 31, 31, 14, 31, 20, 21, 44, 21, 36, 36, 18, 11, 16}
var masterOpcodesV2 = [...]byte{21, 21, 21, 21, 40, 20, 20, 20, 20, 31, 31, 14, 31, 20, 21, 36, 21, 44, 36, 18, 11, 16}

func readInstruction(data []byte, at int) uint32 {
	return binary.BigEndian.Uint32(data[at : at+4])
}

func writeInstruction(data []byte, at int, value uint32) {
	binary.BigEndian.PutUint32(data[at:at+4], value)
}

func instructionOpcode(word uint32) byte       { return byte(word >> 26) }
func instructionImm(word uint32) uint16        { return uint16(word) }
func instructionLoadReg(word uint32) uint32    { return (word >> 21) & 31 }
func instructionCompareReg(word uint32) uint32 { return (word >> 16) & 31 }

func patchWiimmfiSecurity(data []byte) error {
	const gt2 = "<GT2> RECV-0x%02x <- [--------:-----] [pid=%u]"
	gt2Needle := []byte(gt2)
	hasGT2 := bytes.Count(data, gt2Needle) > 0
	if bytes.Count(data, gt2Needle) > 1 {
		return errors.New("multiple GT2 error strings found")
	}
	userAgent := []byte("User-Agent\x00\x00RVL SDK/")
	for from := 0; ; {
		at := bytes.Index(data[from:], userAgent)
		if at < 0 {
			break
		}
		at += from
		if at+18 <= len(data) {
			if hasGT2 {
				copy(data[at+12:at+18], []byte("J-3-1\x00"))
			} else {
				copy(data[at+12:at+18], []byte("J-3-0\x00"))
			}
		}
		from = at + 1
	}
	if !hasGT2 {
		return nil
	}

	locator := []byte{0x38, 0x61, 0x00, 0x08, 0x38, 0xa0, 0x00, 0x14}
	successfulSecurity := 0
	for from := 0; ; {
		at := bytes.Index(data[from:], locator)
		if at < 0 {
			break
		}
		at += from
		if at+0x64 <= len(data) {
			p2p1, p2p2 := true, true
			for i := range p2pOpcodesV1 {
				word := readInstruction(data, at+12+i*4)
				op := instructionOpcode(word)
				if op != p2pOpcodesV1[i] {
					p2p1 = false
				}
				if op != p2pOpcodesV2[i] {
					p2p2 = false
				}
			}
			masterAt := -1
			for dynamic := 0; dynamic < 40; dynamic += 4 {
				match := true
				base := at + 12 + dynamic
				if base+21*4+4 > len(data) {
					continue
				}
				for i := range masterOpcodesV1 {
					op := instructionOpcode(readInstruction(data, base+i*4))
					if op != masterOpcodesV1[i] && op != masterOpcodesV2[i] {
						match = false
						break
					}
				}
				if match {
					masterAt = base
					break
				}
			}
			if p2p1 || p2p2 {
				w0 := readInstruction(data, at+0x0c)
				w1 := readInstruction(data, at+0x10)
				w12 := readInstruction(data, at+0x30)
				w18 := readInstruction(data, at+0x48)
				w20 := readInstruction(data, at+0x50)
				w22 := readInstruction(data, at+0x58)
				w23 := readInstruction(data, at+0x5c)
				w24 := readInstruction(data, at+0x60)
				if instructionImm(w0) == 0x0c && instructionImm(w1) == 0x18 &&
					instructionImm(w12) == 0x12 && instructionImm(w18) == 0x5a &&
					instructionImm(w20) == 0x0c && instructionImm(w22) == 0x12 &&
					instructionImm(w23) == 0x18 && instructionImm(w24) == 0x18 &&
					at+0x64 <= len(data) {
					loadedReg := instructionLoadReg(readInstruction(data, at+0x14))
					compareReg := instructionCompareReg(w18)
					writeInstruction(data, at+0x14, 0x88010011|(compareReg<<21))
					writeInstruction(data, at+0x18, 0x28000080|(compareReg<<16))
					if p2p1 {
						writeInstruction(data, at+0x24, 0x41810064)
						writeInstruction(data, at+0x28, 0x60000000)
						writeInstruction(data, at+0x2c, 0x60000000)
						writeInstruction(data, at+0x34, 0x3c005a00|(compareReg<<21))
						writeInstruction(data, at+0x48, 0x7c000000|(compareReg<<16)|(loadedReg<<11))
					} else {
						loadedReg = 12
						writeInstruction(data, at+0x1c, 0x41810070)
						copy(data[at+0x24:at+0x28], data[at+0x28:at+0x2c])
						writeInstruction(data, at+0x28, 0x8001000c|(loadedReg<<21))
						writeInstruction(data, at+0x2c, 0x3c005a00|(compareReg<<21))
						writeInstruction(data, at+0x34, 0x7c000000|(compareReg<<16)|(loadedReg<<11))
						writeInstruction(data, at+0x48, 0x60000000)
					}
					successfulSecurity++
				}
			} else if masterAt >= 0 {
				if masterAt+0x58 <= len(data) &&
					instructionImm(readInstruction(data, masterAt+0x10)) == 0x12 &&
					instructionImm(readInstruction(data, masterAt+0x2c)) == 0x04 &&
					instructionImm(readInstruction(data, masterAt+0x48)) == 0x18 &&
					instructionImm(readInstruction(data, masterAt+0x50)) == 0 &&
					instructionImm(readInstruction(data, masterAt+0x54)) == 0x18 {
					version := 0
					if instructionImm(readInstruction(data, masterAt+0x3c)) == 0x12 &&
						instructionImm(readInstruction(data, masterAt+0x44)) == 0x0c {
						version = 1
					} else if instructionImm(readInstruction(data, masterAt+0x3c)) == 0x0c &&
						instructionImm(readInstruction(data, masterAt+0x44)) == 0x12 {
						version = 2
					}
					if version != 0 {
						if version == 2 {
							copy(data[masterAt+0x3c:masterAt+0x40], data[masterAt+0x44:masterAt+0x48])
						}
						first := readInstruction(data, masterAt)
						rY := instructionCompareReg(first)
						rX := instructionLoadReg(first)
						writeInstruction(data, masterAt, 0x38000004|(rX<<21))
						writeInstruction(data, masterAt+0x04, 0x7c00042c|(rY<<21)|(3<<16)|(rX<<11))
						writeInstruction(data, masterAt+0x14, 0x9000000c|(rY<<21)|(1<<16))
						writeInstruction(data, masterAt+0x18, 0x88000011|(rY<<21)|(1<<16))
						writeInstruction(data, masterAt+0x28, 0x28000080|(rY<<16))
						writeInstruction(data, masterAt+0x38, 0x60000000)
						writeInstruction(data, masterAt+0x44, 0x41810014)
						successfulSecurity++
					}
				}
			}
		}
		from = at + 1
	}
	if successfulSecurity == 0 {
		return errors.New("GT2 Wiimmfi security patch pattern not found")
	}
	return nil
}
