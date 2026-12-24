package wadpatch

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func readFixture(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("fixture unavailable: %v", err)
	}
	return b
}

func TestDevRoundtripWADs(t *testing.T) {
	files, _ := filepath.Glob("/tmp/opencode/patchers/*.wad")
	for _, f := range files {
		f := f
		t.Run(filepath.Base(f), func(t *testing.T) {
			raw := readFixture(t, f)
			title, err := LoadWAD(raw)
			if err != nil {
				t.Fatal(err)
			}
			out, err := title.DumpWAD()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(raw, out) {
				t.Fatalf("roundtrip mismatch len %d -> %d; %s", len(raw), len(out), diffBytes(raw, out))
			}
		})
	}
}

func TestDevTMDAndTicketFixtures(t *testing.T) {
	files, _ := filepath.Glob("/tmp/opencode/nustmd/*.tmd")
	if len(files) == 0 {
		t.Skip("no tmd fixtures")
	}
	for _, f := range files {
		raw := readFixture(t, f)
		tmd, err := ParseTMD(raw)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		out := tmd.Dump()
		if !bytes.Equal(raw[:len(out)], out) {
			t.Errorf("%s: tmd roundtrip mismatch %s", f, diffBytes(raw[:len(out)], out))
		}
	}
	files, _ = filepath.Glob("/tmp/opencode/patchers/verify/*.tmd")
	for _, f := range files {
		raw := readFixture(t, f)
		tmd, err := ParseTMD(raw)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if !bytes.Equal(raw, tmd.Dump()) {
			t.Errorf("%s: patched TMD roundtrip mismatch %s", f, diffBytes(raw, tmd.Dump()))
		}
	}
	tickets, _ := filepath.Glob("/tmp/opencode/nusall/*.cetk")
	for _, f := range tickets {
		raw := readFixture(t, f)
		tk, err := ParseTicket(raw)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		out := tk.Dump()
		if !bytes.Equal(raw[:len(out)], out) {
			t.Errorf("%s: ticket roundtrip mismatch %s", f, diffBytes(raw[:len(out)], out))
		}
	}
	tickets, _ = filepath.Glob("/tmp/opencode/patchers/verify/*.tik")
	for _, f := range tickets {
		raw := readFixture(t, f)
		ticket, err := ParseTicket(raw)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if !bytes.Equal(raw, ticket.Dump()) {
			t.Errorf("%s: patched ticket roundtrip mismatch %s", f, diffBytes(raw, ticket.Dump()))
		}
	}
}

func TestDevReviveEUFakesign(t *testing.T) {
	raw := readFixture(t, "/tmp/opencode/patchers/yt-revive-eu.wad")
	title, err := LoadWAD(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !title.TMD.IsFakesigned() || !title.Ticket.IsFakesigned() {
		t.Fatal("reference EU YouTube title is not fakesigned")
	}
	if err := title.TMD.Fakesign(); err != nil {
		t.Fatal(err)
	}
	if err := title.Ticket.Fakesign(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(title.TMD.Dump(), func() []byte {
		_, sections, _ := ParseWAD(raw)
		return sections["tmd"]
	}()) {
		t.Error("EU TMD fakesign does not reproduce the reference")
	}
	if !bytes.Equal(title.Ticket.Dump(), func() []byte {
		_, sections, _ := ParseWAD(raw)
		return sections["ticket"]
	}()) {
		t.Error("EU ticket fakesign does not reproduce the reference")
	}
}

func TestDevReviveMiiYouTubeContentMatchesReference(t *testing.T) {
	stockRaw := readFixture(t, "/tmp/opencode/patchers/yt-us.wad")
	referenceRaw := readFixture(t, "/tmp/opencode/patchers/yt-revive-us.wad")
	stock, err := LoadWAD(stockRaw)
	if err != nil {
		t.Fatal(err)
	}
	reference, err := LoadWAD(referenceRaw)
	if err != nil {
		t.Fatal(err)
	}
	sourceArchive, err := stock.ContentPlain(2)
	if err != nil {
		t.Fatal(err)
	}
	parsedArchive, err := LoadU8(sourceArchive)
	if err != nil {
		t.Fatal(err)
	}
	repackedArchive, err := parsedArchive.Dump()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("stock U8 roundtrip sizes: %d -> %d (prefix %d)", len(sourceArchive), len(repackedArchive), len(parsedArchive.Prefix))
	sourceSWF, err := parsedArchive.OpenFile("trusted/wii_shim.swf")
	if err != nil {
		t.Fatal(err)
	}
	sameSWF, err := ReplaceInSWF(sourceSWF.Data, "https://www.youtube.com", "https://www.youtube.com")
	if err != nil {
		t.Fatal(err)
	}
	sameBody, err := inflateSWFBody(sameSWF)
	if err != nil {
		t.Fatal(err)
	}
	sourceBody := readFixture(t, "/tmp/opencode/swf1.raw")
	if !bytes.Equal(sameBody, sourceBody) {
		t.Fatalf("no-op SWF rewrite changed the inflated body: %s", diffBytes(sameBody, sourceBody))
	}
	if err := patchReviveMiiYouTube(stock, "http://ytv2.nossl.revivemii.xyz"); err != nil {
		t.Fatal(err)
	}
	if t.Failed() {
		return
	}
	for _, index := range []int{1, 2} {
		got, err := stock.ContentPlain(index)
		if err != nil {
			t.Fatal(err)
		}
		want, err := reference.ContentPlain(index)
		if err != nil {
			t.Fatal(err)
		}
		if index == 1 && !bytes.Equal(got, want) {
			gotHash := sha1.Sum(got)
			wantHash := sha1.Sum(want)
			t.Errorf("patched YouTube content %d differs: got %d bytes sha1=%x; want %d bytes sha1=%x",
				index, len(got), gotHash, len(want), wantHash)
		}
		if index == 2 {
			gotArchive, err := LoadU8(got)
			if err != nil {
				t.Fatal(err)
			}
			wantArchive, err := LoadU8(want)
			if err != nil {
				t.Fatal(err)
			}
			gotPCF, err := gotArchive.OpenFile("config/common.pcf")
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(gotPCF.Data, []byte("dummy=1")) || !bytes.Contains(gotPCF.Data, []byte("relax=2")) {
				t.Error("patched common.pcf does not contain the ReviveMii setting")
			}
			wantSWF, err := wantArchive.OpenFile("trusted/wii_shim.swf")
			if err != nil {
				t.Fatal(err)
			}
			gotSWF, err := gotArchive.OpenFile("trusted/wii_shim.swf")
			if err != nil {
				t.Fatal(err)
			}
			gotBody, err := inflateSWFBody(gotSWF.Data)
			if err != nil {
				t.Fatal(err)
			}
			wantBody, err := inflateSWFBody(wantSWF.Data)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(gotBody, wantBody) {
				t.Errorf("patched SWF body differs from reference: %s", diffBytes(gotBody, wantBody))
			}
		}
	}
}

func inflateSWFBody(raw []byte) ([]byte, error) {
	if len(raw) < 8 {
		return nil, errors.New("short SWF")
	}
	if string(raw[:3]) == "FWS" {
		return raw[8:], nil
	}
	zr, err := zlib.NewReader(bytes.NewReader(raw[8:]))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	return io.ReadAll(zr)
}

func TestDevYouTubeReviveContents(t *testing.T) {
	for _, name := range []string{"yt-us.wad", "yt-revive-us.wad", "yt-eu.wad", "yt-revive-eu.wad"} {
		raw := readFixture(t, "/tmp/opencode/patchers/"+name)
		title, err := LoadWAD(raw)
		if err != nil {
			t.Fatal(err)
		}
		for i := range title.Contents {
			dec, err := title.ContentPlain(i)
			if err != nil {
				t.Fatalf("%s content %d: %v", name, i, err)
			}
			_ = dec
		}
	}
}

func TestDevAllFixtureContentHashes(t *testing.T) {
	files, _ := filepath.Glob("/tmp/opencode/patchers/*.wad")
	for _, f := range files {
		raw := readFixture(t, f)
		title, err := LoadWAD(raw)
		if err != nil {
			t.Fatal(err)
		}
		for i := range title.Contents {
			if _, err := title.ContentPlain(i); err != nil {
				t.Errorf("%s content record %d: %v", filepath.Base(f), i, err)
				break
			}
		}
	}
}

func TestDevBSDiffForecast(t *testing.T) {
	log := readFixture(t, "/tmp/opencode/verify_results.txt")
	patchRE := regexp.MustCompile(`^  OK (.+) idx([0-9a-fA-F]+) src=(\d+) -> (\d+) outsha1=([0-9a-f]+) srcsha1=([0-9a-f]+)$`)
	headRE := regexp.MustCompile(`^=== .* tid=([0-9a-f]{16}) `)
	tid := ""
	count, stale := 0, 0
	for _, line := range strings.Split(string(log), "\n") {
		if m := headRE.FindStringSubmatch(line); m != nil {
			tid = m[1]
			continue
		}
		m := patchRE.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		name := m[1]
		index, err := strconv.ParseUint(m[2], 10, 16)
		if err != nil {
			t.Fatalf("bad content index %q: %v", m[2], err)
		}
		srcSize, _ := strconv.Atoi(m[3])
		outSize, _ := strconv.Atoi(m[4])
		srcHash, _ := hex.DecodeString(m[6])
		wantHash, _ := hex.DecodeString(m[5])
		basePath := filepath.Join("/tmp/opencode/dump", tid, fmt.Sprintf("content_%02d.bin", index))
		base, readErr := os.ReadFile(basePath)
		if readErr != nil {
			stale++
			continue
		}
		baseSum := sha1.Sum(base)
		if len(base) != srcSize || !bytes.Equal(baseSum[:], srcHash) {
			stale++
			continue
		}
		matches, _ := filepath.Glob(filepath.Join("/tmp/opencode/patchers/verify", "*__"+name+".bsdiff"))
		if len(matches) != 1 {
			t.Fatalf("patch %q: found %d artifacts", name, len(matches))
		}
		patch := readFixture(t, matches[0])
		got, err := ApplyBSDiff(base, patch)
		if err != nil {
			t.Fatalf("%s/%s: %v", tid, name, err)
		}
		sum := sha1.Sum(got)
		if len(got) != outSize || !bytes.Equal(sum[:], wantHash) {
			t.Errorf("%s/%s idx%d output len=%d sha1=%x; want len=%d sha1=%x", tid, name, index, len(got), sum, outSize, wantHash)
		}
		count++
	}
	if count == 0 {
		t.Fatal("no patch fixtures could be validated")
	}
	t.Logf("validated %d patches; skipped %d because the local stock dump is a different revision", count, stale)
}
