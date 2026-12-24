package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// U8 archive (Wii): magic 0x55AA382D. Unpacks, decompresses inner files
// (Yaz0/Yay0/LZ77 variants) recursively, writes all decoded files to outdir,
// and searches each for "209815" in ascii/utf16.

func decompress(d []byte) ([]byte, string) {
	if len(d) < 8 {
		return d, ""
	}
	if bytes.Equal(d[:4], []byte("IMD5")) {
		for _, off := range []int{0x18, 0x20} {
			if len(d) > off {
				sub, comp := decompress(d[off:])
				if comp != "" {
					return sub, "imd5+" + comp
				}
				if len(sub) >= 4 && bytes.Equal(sub[:4], []byte{0x55, 0xaa, 0x38, 0x2d}) {
					return sub, "imd5"
				}
			}
		}
		return d, ""
	}
	switch {
	case bytes.Equal(d[:4], []byte("Yaz0")):
		size := binary.BigEndian.Uint32(d[4:8])
		return yaz0(d[8:], size), "yaz0"
	case bytes.Equal(d[:4], []byte("Yay0")):
		return yay0(d), "yay0"
	case bytes.Equal(d[:4], []byte("LZ77")):
		size := binary.BigEndian.Uint32(d[4:8])
		return lz77wc24(d[8:], size), "lz77"
	case d[0] == 0x10:
		size := uint32(d[1])<<16 | uint32(d[2])<<8 | uint32(d[3])
		if int(size) > len(d)*16 {
			return d, ""
		}
		return lz770x10(d[4:], size), "lz770x10"
	}
	return d, ""
}

func yaz0(src []byte, size uint32) []byte {
	out := make([]byte, 0, size)
	dst := 0
	srcPos := 0
	group := byte(0)
	mask := byte(0)
	for dst < int(size) && srcPos < len(src) {
		if mask == 0 {
			group = src[srcPos]
			srcPos++
			mask = 0x80
		}
		if group&mask != 0 {
			if srcPos >= len(src) {
				break
			}
			out = append(out, src[srcPos])
			srcPos++
			dst++
		} else {
			if srcPos+1 >= len(src) {
				break
			}
			b0, b1 := src[srcPos], src[srcPos+1]
			srcPos += 2
			ref := dst - int(b0&0x0F)<<8 - int(b1)
			length := int(b0>>4) + 2
			if int(b0>>4) == 0 {
				if srcPos >= len(src) {
					break
				}
				length = int(src[srcPos]) + 0x12
				srcPos++
			}
			for i := 0; i < length && dst < int(size); i++ {
				out = append(out, out[ref])
				ref++
				dst++
			}
		}
		mask >>= 1
	}
	return out
}

func yay0(src []byte) []byte {
	size := binary.BigEndian.Uint32(src[4:8])
	linkOff := int(binary.BigEndian.Uint32(src[8:12]))
	chunkOff := int(binary.BigEndian.Uint32(src[12:16]))
	out := make([]byte, 0, size)
	dst := 0
	srcPos := 0
	group := byte(0)
	mask := byte(0)
	for dst < int(size) {
		if mask == 0 {
			if chunkOff+srcPos >= len(src) {
				break
			}
			group = src[chunkOff+srcPos]
			srcPos++
			mask = 0x80
		}
		if group&mask != 0 {
			if chunkOff+srcPos >= len(src) {
				break
			}
			out = append(out, src[chunkOff+srcPos])
			srcPos++
			dst++
		} else {
			if linkOff+srcPos*4+4 > len(src) {
				break
			}
			le := binary.BigEndian.Uint32(src[linkOff+srcPos*4 : linkOff+srcPos*4+4])
			srcPos++
			ref := dst - int(le>>16)
			length := int(le>>24) & 0x0F
			if length == 0 {
				length = int(le&0xFFFF) + 0x11
			} else {
				length += 2
			}
			for i := 0; i < length && dst < int(size); i++ {
				out = append(out, out[ref])
				ref++
				dst++
			}
		}
		mask >>= 1
	}
	return out
}

func lz77wc24(src []byte, size uint32) []byte {
	out := make([]byte, 0, size)
	dst := 0
	srcPos := 0
	for dst < int(size) && srcPos+4 <= len(src) {
		ctl := binary.LittleEndian.Uint32(src[srcPos : srcPos+4])
		srcPos += 4
		for i := 0; i < 32 && dst < int(size) && srcPos < len(src); i++ {
			if ctl&1 != 0 {
				out = append(out, src[srcPos])
				srcPos++
				dst++
			} else {
				if srcPos+2 > len(src) {
					return out
				}
				b0, b1 := src[srcPos], src[srcPos+1]
				srcPos += 2
				ref := dst - int(b1&0xF0)<<4 - int(b0) - 1
				length := int(b1&0x0F) + 3
				for j := 0; j < length && dst < int(size); j++ {
					out = append(out, out[ref])
					ref++
					dst++
				}
			}
			ctl >>= 1
		}
	}
	return out
}

func lz770x10(src []byte, size uint32) []byte {
	out := make([]byte, 0, size)
	dst := 0
	srcPos := 0
	flags := byte(0)
	mask := byte(0)
	for dst < int(size) && srcPos < len(src) {
		if mask == 0 {
			flags = src[srcPos]
			srcPos++
			mask = 0x80
		}
		if flags&mask != 0 {
			out = append(out, src[srcPos])
			srcPos++
			dst++
		} else {
			if srcPos+1 >= len(src) {
				break
			}
			b := binary.BigEndian.Uint16(src[srcPos : srcPos+2])
			srcPos += 2
			ref := dst - int(b>>12) - 1
			length := int(b&0x0FFF) + 3
			for j := 0; j < length && dst < int(size); j++ {
				out = append(out, out[ref])
				ref++
				dst++
			}
		}
		mask >>= 1
	}
	return out
}

var needleVariants = map[string][]byte{
	"ascii":   []byte("209815"),
	"utf16le": []byte{'2', 0, '0', 0, '9', 0, '8', 0, '1', 0, '5', 0},
	"utf16be": []byte{0, '2', 0, '0', 0, '9', 0, '8', 0, '1', 0, '5'},
}

func findAll(hay, needle []byte) []int {
	var offs []int
	i := bytes.Index(hay, needle)
	for i >= 0 {
		offs = append(offs, i)
		nx := bytes.Index(hay[i+1:], needle)
		if nx < 0 {
			break
		}
		i = i + 1 + nx
	}
	return offs
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

var (
	totalFiles int
	hits       int
)

func process(name string, d []byte, outDir, comp string) {
	totalFiles++
	suffix := ""
	if comp != "" {
		suffix = "." + comp
	}
	_ = os.WriteFile(filepath.Join(outDir, sanitize(name)+suffix+".dec"), d, 0o644)
	for kind, needle := range needleVariants {
		if offs := findAll(d, needle); len(offs) > 0 {
			hits++
			fmt.Printf("HIT [%s] %s %s @ %v\n", kind, name, comp, offs[:min(5, len(offs))])
		}
	}
}

func sanitize(s string) string {
	s = strings.ReplaceAll(s, "/", "__")
	s = strings.ReplaceAll(s, ":", "__")
	return s
}

func unpackU8(d []byte, label, outDir string, depth int) {
	if depth > 6 || len(d) < 0x30 || !bytes.Equal(d[:4], []byte{0x55, 0xaa, 0x38, 0x2d}) {
		return
	}
	// U8 header: magic, rootNodeOffset(0x20), headerSize(0x08), dataOffset(0x0C).
	// Nodes are 12 bytes each; the root node at 0x20 has the total node count in its size field.
	nodeCount := int(binary.BigEndian.Uint32(d[0x20+8 : 0x20+12]))
	strtab := 0x20 + nodeCount*12
	if nodeCount < 1 || strtab > len(d) {
		return
	}

	var walk func(off int, prefix string) int
	walk = func(off int, prefix string) int {
		if off >= nodeCount {
			return off
		}
		nodeBase := 0x20 + off*12
		typ := d[nodeBase]
		nameStart := strtab + int(d[nodeBase+1])<<16 + int(d[nodeBase+2])<<8 + int(d[nodeBase+3])
		if nameStart >= len(d) {
			return nodeCount
		}
		nameEnd := bytes.IndexByte(d[nameStart:], 0)
		if nameEnd < 0 {
			return nodeCount
		}
		name := string(d[nameStart : nameStart+nameEnd])
		path := name
		if prefix != "" {
			path = prefix + "/" + name
		}
		if typ == 1 {
			subtree := int(binary.BigEndian.Uint32(d[nodeBase+8 : nodeBase+12]))
			child := off + 1
			end := off + subtree
			for child < end && child < nodeCount {
				child = walk(child, path)
			}
			return end
		}
		data := int(binary.BigEndian.Uint32(d[nodeBase+4 : nodeBase+8]))
		size := int(binary.BigEndian.Uint32(d[nodeBase+8 : nodeBase+12]))
		start := data
		end := start + size
		if start >= 0 && end <= len(d) && end >= start {
			raw := d[start:end]
			dec, comp := decompress(raw)
			process(label+"::"+path, dec, outDir, comp)
			if len(dec) >= 4 && bytes.Equal(dec[:4], []byte{0x55, 0xaa, 0x38, 0x2d}) {
				unpackU8(dec, label+"::"+path, outDir, depth+1)
			}
		}
		return off + 1
	}
	walk(0, "")
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: u8hunt <u8-file-or-dir> [outdir]")
		os.Exit(1)
	}
	outDir := "/home/ubuntu/u8out"
	if len(os.Args) > 2 {
		outDir = os.Args[2]
	}
	_ = os.MkdirAll(outDir, 0o755)

	var files []string
	if st, err := os.Stat(os.Args[1]); err == nil && st.IsDir() {
		_ = filepath.Walk(os.Args[1], func(p string, _ os.FileInfo, _ error) error {
			files = append(files, p)
			return nil
		})
	} else {
		files = []string{os.Args[1]}
	}

	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil || info.IsDir() {
			continue
		}
		d, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		dec, comp := decompress(d)
		base := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
		process(base, dec, outDir, comp)
		if len(dec) >= 4 && bytes.Equal(dec[:4], []byte{0x55, 0xaa, 0x38, 0x2d}) {
			unpackU8(dec, base, outDir, 0)
		}
	}
	fmt.Printf("done: %d files scanned, %d hits\n", totalFiles, hits)
}
