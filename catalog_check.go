package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// catalogCheck loads a catalogue like the shop does at startup:
//
//	shroombrew catalog-check FILE [--like OLD] [--pins OUT]
//
// It returns 1, and the catalogue must not be used, if FILE does not load,
// has lost most of its titles, or (with --like) gives a title in OLD a
// different title ID than OLD does. --pins writes slug -> SD-safe title ID of
// every homebrew app that was given one, for the homebrew update to record.
func catalogCheck(args []string) int {
	fail := func(format string, a ...interface{}) int {
		fmt.Fprintf(os.Stderr, "catalog-check: "+format+"\n", a...)
		return 1
	}
	if len(args) == 0 {
		return fail("usage: catalog-check FILE [--like OLD] [--pins OUT]")
	}
	var like, pins string
	for i := 1; i < len(args); i++ {
		switch {
		case args[i] == "--like" && i+1 < len(args):
			like = args[i+1]
			i++
		case args[i] == "--pins" && i+1 < len(args):
			pins = args[i+1]
			i++
		default:
			return fail("unknown argument %q", args[i])
		}
	}
	s, err := newStorefront(args[0])
	if err != nil {
		return fail("%v", err)
	}
	homebrew, licensed := 0, 0
	for _, a := range s.apps {
		switch {
		case strings.HasPrefix(a.URL.Zip, "https://hbb1.oscwii.org/api/contents/"):
			homebrew++
		case a.Licensed || len(a.Variants) > 0:
			licensed++
		}
	}
	fmt.Printf("catalog-check: %d titles load (%d homebrew, %d WiiWare/VC/DLC/channels)\n", len(s.apps), homebrew, licensed)
	if len(s.apps) < 1000 || homebrew < 200 {
		return fail("far fewer titles than expected; refusing")
	}
	if like != "" {
		old, err := newStorefront(like)
		if err != nil {
			return fail("%s: %v", like, err)
		}
		changed := 0
		for slug, a := range old.bySlug {
			if b, ok := s.bySlug[slug]; ok && !strings.EqualFold(a.Shop.TitleId, b.Shop.TitleId) {
				fmt.Fprintf(os.Stderr, "catalog-check: %s would change title ID %s -> %s\n", slug, a.Shop.TitleId, b.Shop.TitleId)
				changed++
			}
		}
		if changed > 0 {
			return fail("%d title(s) would change their title ID; refusing", changed)
		}
	}
	if pins != "" {
		given := map[string]bool{}
		for _, id := range s.movedTitleIDs {
			given[strings.ToUpper(id)] = true
		}
		out := map[string]string{}
		for _, a := range s.apps {
			if id := strings.ToUpper(a.Shop.TitleId); !a.Licensed && given[id] {
				out[a.Slug] = id
			}
		}
		b, _ := json.MarshalIndent(out, "", " ")
		if err = os.WriteFile(pins, b, 0o644); err != nil {
			return fail("%v", err)
		}
	}
	return 0
}
