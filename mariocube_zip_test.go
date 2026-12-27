package main

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestRepackCopyToSDZip(t *testing.T) {
	var raw bytes.Buffer
	zw := zip.NewWriter(&raw)
	add := func(name, body string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	add("README.txt", "ignore me")
	add("COPY_TO_SD/WAD/loader.wad", "skip wad")
	add("COPY_TO_SD/apps/sfg_snes_sfox1/boot.dol", "DOL")
	add("COPY_TO_SD/apps/sfg_snes_sfox1/meta.xml", "<app/>")
	add("COPY_TO_SD/apps/sfg_snes_sfox1/icon.png", "PNGDATA")
	add("COPY_TO_SD/apps/sfg_snes_sfox1/rom/StarFox.smc", "ROM")
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	payload, icon, err := repackCopyToSDZip(raw.Bytes(), "sfg_snes_sfox1")
	if err != nil {
		t.Fatalf("repackCopyToSDZip: %v", err)
	}
	if string(icon) != "PNGDATA" {
		t.Fatalf("icon = %q, want PNGDATA", string(icon))
	}
	zr, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}
	manifest, err := readInstallArchive(zr, "", "sfg_snes_sfox1")
	if err != nil {
		t.Fatalf("readInstallArchive: %v", err)
	}
	if len(manifest.Files) != 4 {
		t.Fatalf("got %d files, want 4: %+v", len(manifest.Files), manifest.Files)
	}
	for _, f := range manifest.Files {
		if f.Path == "README.txt" || f.Path == "WAD/loader.wad" {
			t.Fatalf("unexpected file %q in repacked payload", f.Path)
		}
	}
}
