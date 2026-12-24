package wadpatch

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
	"strings"
)

var u8Magic = [4]byte{0x55, 0xaa, 0x38, 0x2d}

// U8Node is a file or directory in a Nintendo U8 archive.
type U8Node struct {
	Name     string
	Dir      bool
	Data     []byte
	Children []*U8Node
}

// U8Archive retains any prefix before the U8 data, such as a channel IMET
// header. Most title content archives have no prefix.
type U8Archive struct {
	Prefix []byte
	Root   *U8Node
}

// LoadU8 parses a U8 archive, including the two common IMET placements.
func LoadU8(raw []byte) (*U8Archive, error) {
	offset := -1
	for _, candidate := range []int{0, 0x600, 0x640} {
		if candidate+4 <= len(raw) && bytes.Equal(raw[candidate:candidate+4], u8Magic[:]) {
			offset = candidate
			break
		}
	}
	if offset < 0 {
		return nil, errors.New("U8 magic not found")
	}
	if len(raw)-offset < 0x20 {
		return nil, errors.New("U8 header truncated")
	}
	u8 := raw[offset:]
	rootOffset := binary.BigEndian.Uint32(u8[4:8])
	headerSize := binary.BigEndian.Uint32(u8[8:12])
	dataOffset := binary.BigEndian.Uint32(u8[12:16])
	if rootOffset < 0x20 || rootOffset > uint32(len(u8)-12) {
		return nil, errors.New("invalid U8 root node offset")
	}
	rootAt := int(rootOffset)
	rootKind := u8[rootAt]
	rootCount := binary.BigEndian.Uint32(u8[rootAt+8 : rootAt+12])
	if rootKind != 1 || rootCount == 0 || rootCount > 1<<20 {
		return nil, errors.New("invalid U8 root node")
	}
	nodeBytes := uint64(rootCount) * 12
	namesAt64 := uint64(rootOffset) + nodeBytes
	headerEnd64 := uint64(rootOffset) + uint64(headerSize)
	if namesAt64 > uint64(len(u8)) || headerEnd64 > uint64(len(u8)) ||
		uint64(dataOffset) < headerEnd64 || uint64(dataOffset) > uint64(len(u8)) {
		return nil, errors.New("U8 node table is out of range")
	}
	namesAt := int(namesAt64)

	type rawNode struct {
		kind       byte
		nameOffset uint32
		dataOffset uint32
		size       uint32
	}
	nodes := make([]rawNode, int(rootCount))
	for i := range nodes {
		at := rootAt + i*12
		if at+12 > len(u8) {
			return nil, errors.New("U8 node table truncated")
		}
		nodes[i] = rawNode{
			kind:       u8[at],
			nameOffset: uint32(u8[at+1])<<16 | uint32(u8[at+2])<<8 | uint32(u8[at+3]),
			dataOffset: binary.BigEndian.Uint32(u8[at+4 : at+8]),
			size:       binary.BigEndian.Uint32(u8[at+8 : at+12]),
		}
	}
	nameLimit := int(uint64(rootOffset) + uint64(headerSize))
	readName := func(offset uint32) (string, error) {
		start := namesAt + int(offset)
		if start < namesAt || start >= nameLimit {
			return "", errors.New("U8 name offset out of range")
		}
		end := bytes.IndexByte(u8[start:nameLimit], 0)
		if end < 0 {
			return "", errors.New("unterminated U8 node name")
		}
		return string(u8[start : start+end]), nil
	}

	root := &U8Node{Dir: true}
	type dirFrame struct {
		node *U8Node
		end  uint32
	}
	stack := []dirFrame{{node: root, end: rootCount}}
	for i := uint32(1); i < rootCount; i++ {
		for len(stack) > 1 && i >= stack[len(stack)-1].end {
			stack = stack[:len(stack)-1]
		}
		n := nodes[i]
		name, err := readName(n.nameOffset)
		if err != nil {
			return nil, fmt.Errorf("U8 node %d: %w", i, err)
		}
		node := &U8Node{Name: name, Dir: n.kind == 1}
		switch n.kind {
		case 0:
			start := uint64(n.dataOffset)
			end := start + uint64(n.size)
			if start < uint64(dataOffset) || end < start || end > uint64(len(u8)) {
				return nil, fmt.Errorf("U8 file %q is out of range", name)
			}
			node.Data = append([]byte(nil), u8[start:end]...)
		case 1:
			if n.size <= i || n.size > rootCount {
				return nil, fmt.Errorf("U8 directory %q has invalid node range", name)
			}
		default:
			return nil, fmt.Errorf("U8 node %d has invalid type %d", i, n.kind)
		}
		if len(stack) == 0 {
			return nil, errors.New("U8 node has no parent directory")
		}
		parent := stack[len(stack)-1]
		parent.node.Children = append(parent.node.Children, node)
		if node.Dir {
			stack = append(stack, dirFrame{node: node, end: n.size})
		}
	}
	prefix := append([]byte(nil), raw[:offset]...)
	return &U8Archive{Prefix: prefix, Root: root}, nil
}

// OpenFile finds a path using slash-separated U8 names.
func (a *U8Archive) OpenFile(path string) (*U8Node, error) {
	if a == nil || a.Root == nil {
		return nil, errors.New("empty U8 archive")
	}
	current := a.Root
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for i, part := range parts {
		if part == "" {
			return nil, errors.New("empty U8 path component")
		}
		var found *U8Node
		for _, child := range current.Children {
			if child.Name == part {
				found = child
				break
			}
		}
		if found == nil {
			return nil, fmt.Errorf("U8 path %q not found", path)
		}
		if i < len(parts)-1 && !found.Dir {
			return nil, fmt.Errorf("U8 path %q crosses a file", path)
		}
		current = found
	}
	if current.Dir {
		return nil, fmt.Errorf("U8 path %q is a directory", path)
	}
	return current, nil
}

// SetFile replaces an existing U8 file.
func (a *U8Archive) SetFile(path string, data []byte) error {
	node, err := a.OpenFile(path)
	if err != nil {
		return err
	}
	node.Data = append(node.Data[:0], data...)
	return nil
}

type u8DumpNode struct {
	node       *U8Node
	nameOffset uint32
	dataOffset uint32
	size       uint32
	parent     uint32
}

// Dump serializes the archive in libWiiPy pack_u8 ordering: case-insensitive
// files first, followed by case-insensitive directories and their children.
func (a *U8Archive) Dump() ([]byte, error) {
	if a == nil || a.Root == nil || !a.Root.Dir {
		return nil, errors.New("empty U8 archive")
	}
	nodes := []u8DumpNode{{node: a.Root, size: 1}}
	names := []string{""}
	files := [][]byte{nil}
	var visit func(parent *U8Node, parentIndex uint32) error
	visit = func(parent *U8Node, parentIndex uint32) error {
		children := append([]*U8Node(nil), parent.Children...)
		for _, child := range children {
			if child == nil || child.Name == "" || strings.ContainsAny(child.Name, "/\x00") {
				return errors.New("invalid U8 node name")
			}
		}
		sort.SliceStable(children, func(i, j int) bool {
			if children[i].Dir != children[j].Dir {
				return !children[i].Dir
			}
			return strings.ToLower(children[i].Name) < strings.ToLower(children[j].Name)
		})
		for _, child := range children {
			if len(nodes) >= 1<<20 {
				return errors.New("U8 node count too large")
			}
			index := uint32(len(nodes))
			nodes = append(nodes, u8DumpNode{node: child, parent: parentIndex})
			names = append(names, child.Name)
			files = append(files, append([]byte(nil), child.Data...))
			if child.Dir {
				if err := visit(child, index); err != nil {
					return err
				}
				nodes[index].size = uint32(len(nodes))
			} else {
				if len(child.Data) > int(^uint32(0)) {
					return errors.New("U8 file too large")
				}
				nodes[index].size = uint32(len(child.Data))
			}
		}
		return nil
	}
	if err := visit(a.Root, 0); err != nil {
		return nil, err
	}

	nameTableSize := 0
	for _, name := range names {
		if len(name) > 0xffffff {
			return nil, errors.New("U8 node name too long")
		}
		nameTableSize += len(name) + 1
	}
	headerSize := len(nodes)*12 + nameTableSize
	dataOffset := alignUp(headerSize+0x20, 64)
	dataCursor := dataOffset
	nameCursor := uint32(0)
	for i := range nodes {
		nodes[i].nameOffset = nameCursor
		nameCursor += uint32(len(names[i]) + 1)
		if i > 0 && !nodes[i].node.Dir {
			dataCursor = alignUp(dataCursor, 32)
			nodes[i].dataOffset = uint32(dataCursor)
			dataCursor += alignUp(len(files[i]), 32)
		}
	}
	if dataCursor > int(^uint(0)>>1) {
		return nil, errors.New("U8 archive too large")
	}
	out := make([]byte, 0, len(a.Prefix)+dataCursor)
	out = append(out, a.Prefix...)
	u8Start := len(out)
	out = append(out, u8Magic[:]...)
	out = binary.BigEndian.AppendUint32(out, 0x20)
	out = binary.BigEndian.AppendUint32(out, uint32(headerSize))
	out = binary.BigEndian.AppendUint32(out, uint32(dataOffset))
	out = append(out, make([]byte, 16)...)
	for i, n := range nodes {
		if n.node.Dir {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
		out = append(out, byte(n.nameOffset>>16), byte(n.nameOffset>>8), byte(n.nameOffset))
		if n.node.Dir {
			out = binary.BigEndian.AppendUint32(out, n.parent)
		} else {
			out = binary.BigEndian.AppendUint32(out, n.dataOffset)
		}
		if i == 0 {
			out = binary.BigEndian.AppendUint32(out, uint32(len(nodes)))
		} else {
			out = binary.BigEndian.AppendUint32(out, n.size)
		}
	}
	for _, name := range names {
		out = append(out, name...)
		out = append(out, 0)
	}
	for len(out)-u8Start < dataOffset {
		out = append(out, 0)
	}
	for i := 1; i < len(nodes); i++ {
		if nodes[i].node.Dir {
			continue
		}
		target := u8Start + int(nodes[i].dataOffset)
		for len(out) < target {
			out = append(out, 0)
		}
		out = append(out, files[i]...)
		for len(out)%32 != u8Start%32 {
			out = append(out, 0)
		}
	}
	return out, nil
}
