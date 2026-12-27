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

func TestLicensedZipSkipsWiimmfiRecipe(t *testing.T) {
	app := catalogApp{
		Slug:     "sfg_snes_sfox1",
		Category: "Virtual Console",
		Licensed: true,
		Shop:     Shop{TitleId: "000100014A315346", Version: 1},
	}
	app.URL.Zip = "https://repo.mariocube.com/WADs/Injects/saulfabre/Star_Fox.zip"
	if isWiimmfiWADGame(app) {
		t.Fatalf("expected isWiimmfiWADGame to be false for .zip forwarder")
	}
	if _, ok := recipeForApp(app); ok {
		t.Fatalf("expected no Wiimmfi WAD recipe for .zip forwarder")
	}
	if !canSynthesize(app) {
		t.Fatalf("expected canSynthesize to be true for licensed .zip forwarder")
	}
}
