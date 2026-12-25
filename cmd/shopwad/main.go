// Command shopwad puts together a version of the Shroombrew Wii Shop Channel:
// it sets the version, swaps contents, adds the start program that installs
// updates, and writes the update folder the start program downloads from.
//
//	shopwad -in OLD.wad -out NEW.wad -version 22 [-start shopupdate.dol] [-set 2=arc.u8]... [-update DIR -key update.key]
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"crypto/sha1"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
	"github.com/wii-tools/wadlib"
)

const startIndex = 18 // the start program's content; Nintendo's own stays at 17

type sets []string

func (s *sets) String() string     { return strings.Join(*s, " ") }
func (s *sets) Set(v string) error { *s = append(*s, v); return nil }

func main() {
	in := flag.String("in", "", "WAD to start from")
	out := flag.String("out", "", "WAD to write")
	version := flag.Uint("version", 0, "title version")
	start := flag.String("start", "", "start program (DOL)")
	update := flag.String("update", "", "folder for the update files")
	key := flag.String("key", "", "ed25519 key (PEM) the update is signed with")
	var set sets
	flag.Var(&set, "set", "INDEX=FILE: replace a content")
	flag.Parse()
	if err := run(*in, *out, uint16(*version), *start, set, *update, *key); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func slot(w *wadlib.WAD, index uint16) int {
	for i := range w.Data {
		if w.Data[i].Record != nil && w.Data[i].Record.Index == index {
			return i
		}
	}
	return -1
}

func run(in, out string, version uint16, start string, set []string, update, key string) error {
	w, err := wadlib.LoadWADFromFile(in)
	if err != nil {
		return err
	}
	if id := w.TMD.TitleID; id != 0x0001000248414241 && id != 0x000100024841424B {
		return fmt.Errorf("not a Wii Shop Channel (title %016X)", id)
	}
	if version <= w.TMD.TitleVersion && in != out {
		return fmt.Errorf("version %d is not newer than %d", version, w.TMD.TitleVersion)
	}
	if start != "" {
		set = append(set, fmt.Sprintf("%d=%s", startIndex, start))
	}
	// A changed content gets a number of its own, never used before, so an
	// installed file is not mistaken for the new one.
	next := uint32(0)
	for _, c := range w.TMD.Contents {
		next = max(next, c.ID)
	}
	next = max(next, 0x1000+uint32(version)*32)
	for _, s := range set {
		n, file, ok := strings.Cut(s, "=")
		index, err := strconv.ParseUint(n, 10, 16)
		if !ok || err != nil {
			return fmt.Errorf("bad -set %q", s)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		i := slot(w, uint16(index))
		if i < 0 {
			if index != startIndex {
				return fmt.Errorf("no content %d", index)
			}
			i = len(w.Data)
			w.TMD.Contents = append(w.TMD.Contents, wadlib.ContentRecord{Index: startIndex, Type: 1})
			w.TMD.NumberOfContents++
			w.TMD.BootIndex = startIndex
			w.Data = append(w.Data, wadlib.WADFile{})
			relink(w)
		}
		rec := w.Data[i].Record
		if sum := sha1.Sum(data); sum == rec.Hash {
			continue
		}
		rec.ID = next
		next++
		if err = w.UpdateContent(i, data); err != nil {
			return err
		}
	}
	relink(w)
	w.TMD.TitleVersion = version
	tmd, err := w.GetTMD()
	if err != nil {
		return err
	}
	if err = channelpkg.FakesignTMDAt(tmd, channelpkg.FakesignFieldTMD); err != nil {
		return err
	}
	if err = w.LoadTMD(tmd); err != nil {
		return err
	}
	relink(w)
	raw, err := w.GetWAD(w.Header.WADType)
	if err != nil {
		return err
	}
	if err = os.WriteFile(out, raw, 0o644); err != nil {
		return err
	}
	if update == "" {
		return nil
	}
	return writeUpdate(w, tmd, update, key)
}

// relink points every data entry at its record again after the records moved.
func relink(w *wadlib.WAD) {
	for i := range w.Data {
		w.Data[i].Record = &w.TMD.Contents[i]
	}
}

func writeUpdate(w *wadlib.WAD, tmd []byte, dir, keyFile string) error {
	b, err := os.ReadFile(keyFile)
	if err != nil {
		return err
	}
	p, _ := pem.Decode(b)
	if p == nil {
		return errors.New("the key is not a PEM file")
	}
	k, err := x509.ParsePKCS8PrivateKey(p.Bytes)
	if err != nil {
		return err
	}
	key, ok := k.(ed25519.PrivateKey)
	if !ok {
		return errors.New("the key is not an ed25519 key")
	}
	n := 484 + 36*len(w.TMD.Contents)
	tmd = tmd[:n]
	dir = filepath.Join(dir, fmt.Sprintf("%016x", w.TMD.TitleID), strconv.Itoa(int(w.TMD.TitleVersion)))
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var l bytes.Buffer
	put := func(v any) { _ = binary.Write(&l, binary.BigEndian, v) }
	l.WriteString("SBU1")
	put(w.TMD.TitleID)
	put(uint32(w.TMD.TitleVersion))
	put(uint32(len(w.Data)))
	put(uint32(n))
	put(sha256.Sum256(tmd))
	for _, d := range w.Data {
		data := d.RawData
		if pad := (16 - len(data)%16) % 16; pad != 0 {
			return fmt.Errorf("content %08x is not a whole number of cipher blocks", d.Record.ID)
		}
		put(d.Record.ID)
		put(uint32(d.Record.Index))
		put(uint32(len(data)))
		put(sha256.Sum256(data))
		if err = os.WriteFile(filepath.Join(dir, fmt.Sprintf("%08x.app", d.Record.ID)), data, 0o644); err != nil {
			return err
		}
	}
	l.Write(ed25519.Sign(key, l.Bytes()))
	if err = os.WriteFile(filepath.Join(dir, "tmd"), tmd, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "list"), l.Bytes(), 0o644)
}
