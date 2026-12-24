// hunt-in-wad: search a string in every file of a Wii channel WAD
// (raw contents, the DOL, and every file inside the 00000002.app ARC).
// Usage: hunt-in-wad FILE.wad STRING
package main

import (
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/wii-tools/arclib"
	"github.com/wii-tools/wadlib"
)

func walk(dir *arclib.ARCDir, prefix string, visit func(string, []byte)) {
	for i := range dir.Files {
		f := &dir.Files[i]
		visit(path.Join(prefix, f.Filename), f.Data)
	}
	for i := range dir.Subdirs {
		sub := &dir.Subdirs[i]
		walk(sub, path.Join(prefix, sub.Filename), visit)
	}
}

func ctx(data []byte, idx int) string {
	lo := idx - 60
	if lo < 0 {
		lo = 0
	}
	hi := idx + 80
	if hi > len(data) {
		hi = len(data)
	}
	s := string(data[lo:hi])
	clean := regexp.MustCompile(`[\x00-\x1f\x7f]+`).ReplaceAllString(s, "·")
	return clean
}

func hits(tag, name string, data []byte, needle string) {
	for off := 0; ; {
		idx := strings.Index(string(data[off:]), needle)
		if idx < 0 {
			return
		}
		idx += off
		fmt.Printf("%s %s @%d (0x%x): …%s…\n", tag, name, idx, idx, ctx(data, idx))
		off = idx + 1
		if off >= len(data) {
			return
		}
	}
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: hunt-in-wad FILE.wad STRING")
		os.Exit(1)
	}
	w, err := wadlib.LoadWADFromFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	needle := os.Args[2]
	fmt.Printf("title=%016x version=%d contents=%d\n", w.TMD.TitleID, w.TMD.TitleVersion, w.TMD.NumberOfContents)

	for i := 0; i < int(w.TMD.NumberOfContents); i++ {
		data, err := w.GetContent(i)
		if err != nil {
			fmt.Printf("content %d: err %v\n", i, err)
			continue
		}
		hits(fmt.Sprintf("content[%d]", i), fmt.Sprintf("raw %dB", len(data)), data, needle)
		// the .app ARC: auto-detect by magic, walk every file in it
		if len(data) > 4 && string(data[:3]) == "ARC" {
			arc, err := arclib.Load(data)
			if err != nil {
				fmt.Printf("content 2: arc load err %v\n", err)
				continue
			}
			n := 0
			walk(&arc.RootRecord, "", func(name string, d []byte) {
				n++
				hits("arc", name, d, needle)
			})
			fmt.Printf("arc files walked: %d\n", n)
		}
	}
}
