package flashpkg

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
)

// PreloadSaves makes a movie ask for its saves on its first frame.
//
// The Wii's player loads a SharedObject in the background, as Flash Lite does:
// getLocal returns at once and the data arrives a moment later. Movies made for
// a PC read it on the next line, find nothing and start from zero, although the
// save is there. Asking early means the data has arrived when they look.
//
// names are the movie's own SharedObject.getLocal names. Nothing else in the
// movie changes. The result is always zlib-compressed.
func PreloadSaves(swf []byte, names []string) ([]byte, error) {
	if len(names) == 0 {
		return swf, nil
	}
	info, body, err := parseHeader(swf)
	if err != nil {
		return nil, err
	}
	if info.Version < 6 {
		return nil, fmt.Errorf("this SWF is version %d; saves need version 6 or newer", info.Version)
	}
	if err := parseBody(body, &info); err != nil {
		return nil, err
	}
	at := (5+4*int(body[0]>>3)+7)/8 + 4 // stage rectangle, frame rate, frame count
	if head := binary.LittleEndian.Uint16(body[at:]); head>>6 == 69 && head&0x3f != 0x3f {
		at += 2 + int(head&0x3f) // FileAttributes has to stay first
	}

	// _global.sbSave0 = SharedObject.getLocal("name");
	var code bytes.Buffer
	push := func(kind byte, value []byte) {
		code.WriteByte(0x96)
		_ = binary.Write(&code, binary.LittleEndian, uint16(1+len(value)))
		code.WriteByte(kind)
		code.Write(value)
	}
	text := func(s string) { push(0, append([]byte(s), 0)) }
	const getVariable, callMethod, setMember = 0x1C, 0x52, 0x4F
	for i, name := range names {
		if name == "" || len(name) > 255 || bytes.IndexByte([]byte(name), 0) >= 0 {
			return nil, fmt.Errorf("save name %q is not usable", name)
		}
		text("_global")
		code.WriteByte(getVariable)
		text(fmt.Sprintf("sbSave%d", i))
		text(name)
		push(7, []byte{1, 0, 0, 0}) // one argument
		text("SharedObject")
		code.WriteByte(getVariable)
		text("getLocal")
		code.WriteByte(callMethod)
		code.WriteByte(setMember)
	}
	code.WriteByte(0)

	var out bytes.Buffer
	out.Write([]byte{'C', 'W', 'S', info.Version})
	_ = binary.Write(&out, binary.LittleEndian, uint32(8+len(body)+6+code.Len()))
	zw, err := zlib.NewWriterLevel(&out, zlib.BestCompression)
	if err != nil {
		return nil, err
	}
	var tag [6]byte
	binary.LittleEndian.PutUint16(tag[:], 12<<6|0x3f) // DoAction
	binary.LittleEndian.PutUint32(tag[2:], uint32(code.Len()))
	for _, part := range [][]byte{body[:at], tag[:], code.Bytes(), body[at:]} {
		if _, err := zw.Write(part); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
