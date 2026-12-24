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

func main() {
	w, err := wadlib.LoadWADFromFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	fmt.Printf("title=%016x version=%d contents=%d access=%08x\n", w.TMD.TitleID, w.TMD.TitleVersion, w.TMD.NumberOfContents, w.TMD.AccessRightsFlags)
	dol, err := w.GetContent(1)
	if err != nil {
		panic(err)
	}
	fmt.Printf("dol bytes=%d\n", len(dol))
	re := regexp.MustCompile(`[\x20-\x7e]{5,}`)
	seen := map[string]bool{}
	for _, s := range re.FindAllString(string(dol), -1) {
		if (strings.Contains(s, "wii.com") || strings.Contains(s, "wiirw") || strings.Contains(s, "shroombrew") || strings.Contains(s, "oss-auth") || strings.Contains(s, "https://") || strings.Contains(s, "ecs.") || strings.Contains(s, "/oss/") || strings.Contains(s, "startup") || strings.Contains(s, "Register") || strings.Contains(s, "Check")) && !seen[s] {
			seen[s] = true
			fmt.Printf("DOL STR %q\n", s)
		}
	}
	arcData, err := w.GetContent(2)
	if err != nil {
		panic(err)
	}
	fmt.Printf("arc bytes=%d\n", len(arcData))
	arc, err := arclib.Load(arcData)
	if err != nil {
		panic(err)
	}
	count := 0
	walk(&arc.RootRecord, "", func(name string, data []byte) {
		count++
		lower := strings.ToLower(name)
		if strings.HasSuffix(lower, "oss.css") {
			text := string(data)
			if idx := strings.Index(text, "#line01"); idx >= 0 {
				fmt.Printf("CSS %s %q\n", name, text[idx:min(len(text), idx+300)])
			}
			fmt.Printf("CSS %s letter-spacing=%v\n", name, strings.Contains(text, "letter-spacing"))
		}
		if strings.Contains(lower, "w_01") || strings.HasSuffix(lower, "index.html") {
			text := string(data)
			fmt.Printf("HTML %s bytes=%d line01=%v dots=%d\n", name, len(data), strings.Contains(text, `id="line01"`), strings.Count(text, "･"))
		}
		if strings.Contains(string(data), "wiirw") || strings.Contains(string(data), "shroombrew") || strings.Contains(string(data), "wiishopchannel.net") {
			fmt.Printf("DOMAIN FILE %s\n", name)
		}
	})
	fmt.Printf("arc files=%d\n", count)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
