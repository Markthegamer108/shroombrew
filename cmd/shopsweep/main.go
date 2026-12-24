// Command shopsweep requests every title the shop offers and records what the
// server answers. It is an operator tool, run on the server next to the shop.
//
//	shopsweep -mode headers   reads the first bytes of every licensed title's
//	                          source WAD (ticket + TMD) and checks them against
//	                          the catalogue, without downloading the game.
//	shopsweep -mode flow      walks the console's path for the selected titles:
//	                          title page, checkout (which builds the channel),
//	                          the destination page, then every CCS file the
//	                          console would download, with each content
//	                          decrypted and checked against the TMD hash.
//
// The flow mode buys titles with the wallet given by -wallet; use a throwaway
// wallet with enough points and remove it afterwards.
package main

import (
	"bufio"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/wii-tools/wadlib"
)

type app struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Flash    bool   `json:"flash"`
	Licensed bool   `json:"licensed"`
	URL      struct {
		Zip string `json:"zip"`
	} `json:"url"`
	FileSize struct {
		ZipCompressed int64 `json:"zip_compressed"`
	} `json:"file_size"`
	Size int64 `json:"size"`
	Shop struct {
		TitleId string `json:"title_id"`
		Version int    `json:"version"`
	} `json:"shop"`
}

func (a app) titleID() string {
	id := strings.ToUpper(a.Shop.TitleId)
	if len(id) == 16 {
		if _, err := hex.DecodeString(id); err == nil {
			return id
		}
	}
	sum := sha256.Sum256([]byte("shroombrew:" + a.Slug))
	return "00010001" + strings.ToUpper(hex.EncodeToString(sum[:4]))
}

func (a app) size() int64 {
	if a.FileSize.ZipCompressed > 0 {
		return a.FileSize.ZipCompressed
	}
	return a.Size
}

type result struct {
	Slug     string            `json:"slug"`
	Name     string            `json:"name"`
	Category string            `json:"category"`
	Licensed bool              `json:"licensed"`
	TitleID  string            `json:"title_id"`
	OK       bool              `json:"ok"`
	Problem  string            `json:"problem,omitempty"`
	Steps    []string          `json:"steps"`
	Info     map[string]string `json:"info,omitempty"`
	Seconds  float64           `json:"seconds"`
}

func (r *result) step(format string, args ...any) {
	r.Steps = append(r.Steps, fmt.Sprintf(format, args...))
}

func (r *result) fail(format string, args ...any) {
	r.OK = false
	if r.Problem == "" {
		r.Problem = fmt.Sprintf(format, args...)
	}
}

func main() {
	mode := flag.String("mode", "", "headers or flow")
	catalog := flag.String("catalog", "/opt/shroombrew/catalog.json", "catalogue")
	out := flag.String("out", "", "JSON lines output (appended)")
	workers := flag.Int("workers", 4, "parallel requests (headers mode)")
	base := flag.String("base", "http://127.0.0.1:8080", "shop server")
	wallet := flag.String("wallet", "", "wallet ID used to buy titles (flow mode)")
	channels := flag.String("channels", "/opt/shroombrew/channels", "server channel packages")
	selectSet := flag.String("select", "homebrew", "homebrew, licensed-sample, all-licensed, or slugs=a,b,c")
	perCategory := flag.Int("per-category", 5, "licensed-sample titles per category")
	skipDone := flag.Bool("skip-done", true, "skip slugs already in -out")
	flag.Parse()

	raw, err := os.ReadFile(*catalog)
	if err != nil {
		log.Fatal(err)
	}
	var apps []app
	if err := json.Unmarshal(raw, &apps); err != nil {
		log.Fatal(err)
	}
	done := map[string]bool{}
	if *skipDone && *out != "" {
		if f, err := os.Open(*out); err == nil {
			sc := bufio.NewScanner(f)
			sc.Buffer(make([]byte, 1<<20), 1<<24)
			for sc.Scan() {
				var r result
				if json.Unmarshal(sc.Bytes(), &r) == nil {
					done[r.Slug] = true
				}
			}
			f.Close()
		}
	}
	var w io.Writer = os.Stdout
	if *out != "" {
		f, err := os.OpenFile(*out, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		w = f
	}
	var mu sync.Mutex
	emit := func(r result) {
		mu.Lock()
		defer mu.Unlock()
		b, _ := json.Marshal(r)
		w.Write(append(b, '\n'))
		status := "OK  "
		if !r.OK {
			status = "FAIL"
		}
		fmt.Fprintf(os.Stderr, "%s %-40s %6.1fs %s\n", status, r.Slug, r.Seconds, r.Problem)
	}

	switch *mode {
	case "headers":
		var list []app
		for _, a := range apps {
			if a.Licensed && !done[a.Slug] {
				list = append(list, a)
			}
		}
		jobs := make(chan app)
		var wg sync.WaitGroup
		for i := 0; i < *workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for a := range jobs {
					emit(checkHeaders(a))
				}
			}()
		}
		for _, a := range list {
			jobs <- a
		}
		close(jobs)
		wg.Wait()
	case "flow":
		if *wallet == "" {
			log.Fatal("-wallet is required")
		}
		for _, a := range pick(apps, *selectSet, *perCategory) {
			if done[a.Slug] {
				continue
			}
			emit(flow(*base, *wallet, *channels, a))
		}
	default:
		log.Fatal("-mode headers or flow")
	}
}

func pick(apps []app, set string, per int) []app {
	var list []app
	switch {
	case set == "homebrew":
		for _, a := range apps {
			if !a.Licensed {
				list = append(list, a)
			}
		}
	case set == "all-licensed":
		for _, a := range apps {
			if a.Licensed {
				list = append(list, a)
			}
		}
	case set == "licensed-sample":
		// The smallest titles of each licensed category, so the sample costs
		// little bandwidth but still covers every kind of package.
		by := map[string][]app{}
		for _, a := range apps {
			if a.Licensed {
				by[a.Category] = append(by[a.Category], a)
			}
		}
		var cats []string
		for c := range by {
			cats = append(cats, c)
		}
		sort.Strings(cats)
		for _, c := range cats {
			l := by[c]
			sort.Slice(l, func(i, j int) bool { return l[i].size() < l[j].size() })
			for i := 0; i < len(l) && i < per; i++ {
				list = append(list, l[i])
			}
		}
	case strings.HasPrefix(set, "slugs="):
		want := map[string]bool{}
		for _, s := range strings.Split(strings.TrimPrefix(set, "slugs="), ",") {
			want[strings.TrimSpace(s)] = true
		}
		for _, a := range apps {
			if want[a.Slug] {
				list = append(list, a)
			}
		}
	default:
		log.Fatalf("unknown -select %q", set)
	}
	return list
}

var client = &http.Client{
	Timeout: 30 * time.Minute,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func align64(n uint32) uint32 { return (n + 63) &^ 63 }

// checkHeaders reads the start of a source WAD: header, certificates, ticket
// and TMD, which is everything the build needs to know before the contents.
func checkHeaders(a app) (r result) {
	start := time.Now()
	r = result{Slug: a.Slug, Name: a.Name, Category: a.Category, Licensed: true, TitleID: a.titleID(), OK: true, Info: map[string]string{}}
	defer func() { r.Seconds = time.Since(start).Seconds() }()
	u := strings.TrimSpace(a.URL.Zip)
	if u == "" {
		r.fail("no source WAD URL in the catalogue")
		return
	}
	r.Info["url_host"] = hostOf(u)
	var head []byte
	var status int
	var total string
	for attempt := 0; attempt < 3; attempt++ {
		req, _ := http.NewRequest("GET", u, nil)
		req.Header.Set("Range", "bytes=0-65535")
		req.Header.Set("User-Agent", "shroombrew-shopsweep")
		resp, err := client.Do(req)
		if err != nil {
			r.step("GET source: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}
		status = resp.StatusCode
		total = resp.Header.Get("Content-Range")
		if total == "" {
			total = resp.Header.Get("Content-Length")
		}
		head, err = io.ReadAll(io.LimitReader(resp.Body, 65536))
		resp.Body.Close()
		if err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	r.step("source %d %s (%d bytes read)", status, total, len(head))
	r.Info["source_status"] = fmt.Sprint(status)
	if status != 206 && status != 200 {
		r.fail("source WAD answered HTTP %d", status)
		return
	}
	if len(head) < 0x40 {
		r.fail("source WAD is too short")
		return
	}
	be := binary.BigEndian
	hdrSize := be.Uint32(head[0:])
	certSize := be.Uint32(head[8:])
	tikSize := be.Uint32(head[16:])
	tmdSize := be.Uint32(head[20:])
	if hdrSize != 0x20 || tikSize != 0x2A4 || tmdSize < 0x1E4 {
		if bytes.HasPrefix(head, []byte("PK")) {
			r.fail("source is a ZIP, not a WAD")
		} else {
			r.fail("not a WAD (header %#x, ticket %#x, tmd %#x)", hdrSize, tikSize, tmdSize)
		}
		return
	}
	tikOff := align64(hdrSize) + align64(certSize)
	tmdOff := tikOff + align64(tikSize)
	if int(tmdOff+tmdSize) > len(head) {
		r.fail("ticket/TMD extend past the first %d bytes", len(head))
		return
	}
	tik := head[tikOff : tikOff+tikSize]
	tmd := head[tmdOff : tmdOff+tmdSize]
	tikTID := fmt.Sprintf("%016X", be.Uint64(tik[0x1DC:]))
	tmdTID := fmt.Sprintf("%016X", be.Uint64(tmd[0x18C:]))
	version := int(be.Uint16(tmd[0x1DC:]))
	n := int(be.Uint16(tmd[0x1DE:]))
	keyIndex := tik[0x1F1]
	r.Info["ticket_title"] = tikTID
	r.Info["tmd_title"] = tmdTID
	r.Info["tmd_version"] = fmt.Sprint(version)
	r.Info["contents"] = fmt.Sprint(n)
	r.Info["key_index"] = fmt.Sprint(keyIndex)
	r.Info["ios"] = fmt.Sprintf("%d", be.Uint32(tmd[0x188:]))
	if 0x1E4+36*n > len(tmd) {
		r.fail("TMD lists %d contents but is only %d bytes", n, len(tmd))
		return
	}
	hasIndex1 := false
	var dataSize uint64
	for i := 0; i < n; i++ {
		rec := tmd[0x1E4+36*i:]
		if be.Uint16(rec[4:]) == 1 {
			hasIndex1 = true
		}
		dataSize += be.Uint64(rec[8:])
	}
	r.Info["content_bytes"] = fmt.Sprint(dataSize)
	switch {
	case tikTID != tmdTID:
		r.fail("ticket is for %s but TMD is for %s", tikTID, tmdTID)
	case !strings.EqualFold(tmdTID, a.titleID()):
		r.fail("WAD is %s, catalogue says %s", tmdTID, a.titleID())
	case a.Shop.Version > 0 && version != a.Shop.Version:
		r.fail("WAD is version %d, catalogue says %d", version, a.Shop.Version)
	case (a.Category == "WiiWare" || a.Category == "Virtual Console") && !hasIndex1:
		r.fail("no content index 1 to patch")
	}
	if keyIndex > 2 {
		// normalizeSourceTicket repairs this at build time; record it.
		r.Info["key_index_note"] = "corrupt common-key index, repaired at build time"
	}
	return
}

func hostOf(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	return u.Host
}

const wiiUA = "Opera/9.30 (Nintendo Wii; U; ; 2071; Wii Shop Channel/21.0(N); en)"

func get(base, wallet, path string) (*http.Response, []byte, error) {
	return do(base, wallet, "GET", path, nil)
}

func do(base, wallet, method, path string, form url.Values) (*http.Response, []byte, error) {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequest(method, base+path, body)
	if err != nil {
		return nil, nil, err
	}
	req.Host = "oss-auth.wiirw.bot.nu"
	req.Header.Set("User-Agent", wiiUA)
	req.AddCookie(&http.Cookie{Name: "shroombrew_wallet", Value: wallet})
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := client.Do(req)
	// The shop restarts when it is redeployed: wait for it instead of
	// recording every title in that window as a failure.
	for tries := 0; err != nil && tries < 60 && strings.Contains(err.Error(), "connection refused"); tries++ {
		time.Sleep(2 * time.Second)
		if form != nil {
			req.Body = io.NopCloser(strings.NewReader(form.Encode()))
		}
		resp, err = client.Do(req)
	}
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	return resp, b, err
}

var csrfPattern = regexp.MustCompile(`name="csrf" value="([0-9a-fA-F]+)"`)
var messagePattern = regexp.MustCompile(`"Message":"([^"]*)"`)

// pageSummary names the page the server sent: a checkout page and its
// message, or the first line of an error.
func pageSummary(b []byte) string {
	s := string(b)
	if m := messagePattern.FindStringSubmatch(s); m != nil && m[1] != "" {
		return "message: " + m[1]
	}
	for _, p := range []string{"B_08", "B_09", "B_10"} {
		if strings.Contains(s, `"Page":"`+p+`"`) {
			return p
		}
	}
	if strings.Contains(s, "dlNand") || strings.Contains(s, "dlSd") {
		return "destination choice"
	}
	s = strings.TrimSpace(s)
	if len(s) > 160 {
		s = s[:160]
	}
	return s
}

func flow(base, wallet, channels string, a app) (r result) {
	start := time.Now()
	id := a.titleID()
	r = result{Slug: a.Slug, Name: a.Name, Category: a.Category, Licensed: a.Licensed, TitleID: id, OK: true, Info: map[string]string{}}
	defer func() { r.Seconds = time.Since(start).Seconds() }()

	path := "/wii-install/title/" + id
	resp, b, err := get(base, wallet, path)
	if err != nil {
		r.fail("title checkout: %v", err)
		return
	}
	r.step("GET %s -> %d %s %s", path, resp.StatusCode, resp.Header.Get("Location"), pageSummary(b))
	next := ""
	switch {
	case resp.StatusCode == 303 && strings.HasPrefix(resp.Header.Get("Location"), "/native-ec/title/"):
		next = resp.Header.Get("Location") // already built and offered
	case resp.StatusCode == 200 && strings.Contains(string(b), `"Page":"B_08"`):
		m := csrfPattern.FindSubmatch(b)
		if m == nil {
			r.fail("B_08 without a CSRF token")
			return
		}
		resp, b, err = get(base, wallet, path+"?confirm=1")
		if err != nil || resp.StatusCode != 200 {
			r.fail("B_09: %v %d", err, statusOf(resp))
			return
		}
		r.step("GET B_09 -> %d %s", resp.StatusCode, pageSummary(b))
		resp, b, err = do(base, wallet, "POST", path, url.Values{"csrf": {string(m[1])}})
		if err != nil {
			r.fail("checkout POST: %v", err)
			return
		}
		r.step("POST %s -> %d %s %s", path, resp.StatusCode, resp.Header.Get("Location"), pageSummary(b))
		loc := resp.Header.Get("Location")
		switch {
		case resp.StatusCode == 303 && strings.HasPrefix(loc, "/native-ec/title/"):
			next = loc
		case resp.StatusCode == 303 && strings.HasPrefix(loc, "/shop-download/"):
			r.Info["delivery"] = "sd-zip-job"
			r.fail("went to the SD ZIP job (%s), not a channel", loc)
			return
		case resp.StatusCode == 303 && strings.HasPrefix(loc, "/points"):
			r.fail("not enough points in the sweep wallet")
			return
		default:
			r.fail("checkout: HTTP %d %s", resp.StatusCode, pageSummary(b))
			return
		}
	default:
		r.fail("title page: HTTP %d %s", resp.StatusCode, pageSummary(b))
		return
	}
	resp, b, err = get(base, wallet, next)
	if err != nil {
		r.fail("destination page: %v", err)
		return
	}
	r.step("GET %s -> %d %s", next, resp.StatusCode, pageSummary(b))
	if resp.StatusCode != 200 {
		r.fail("destination page: HTTP %d %s", resp.StatusCode, pageSummary(b))
		return
	}
	// The server may offer the title under another ID (an SD-safe homebrew
	// ID): verify the package the destination page belongs to.
	if served := strings.TrimPrefix(strings.SplitN(next, "?", 2)[0], "/native-ec/title/"); len(served) == 16 && !strings.EqualFold(served, id) {
		r.Info["served_title_id"] = strings.ToUpper(served)
		id = strings.ToUpper(served)
	}
	verifyPackage(&r, base, channels, id)
	return
}

func statusOf(r *http.Response) int {
	if r == nil {
		return 0
	}
	return r.StatusCode
}

type manifest struct {
	TitleID  string   `json:"title_id"`
	Version  uint16   `json:"version"`
	Contents []string `json:"contents"`
	Kind     string   `json:"kind"`
	Recipe   string   `json:"recipe"`
	SDApp    string   `json:"sd_app"`
}

// findPackage locates the package the console is offered for a title: a
// recipe package (channels/recipes/<id>) or a plain one (channels/<title>).
func findPackage(channels, id string) (manifest, string, error) {
	lower := strings.ToLower(id)
	var m manifest
	try := func(dir string) bool {
		b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
		if err != nil || json.Unmarshal(b, &m) != nil || !strings.EqualFold(m.TitleID, lower) {
			return false
		}
		return true
	}
	if try(filepath.Join(channels, lower)) {
		return m, filepath.Join(channels, lower), nil
	}
	matches, _ := filepath.Glob(filepath.Join(channels, "recipes", "*"))
	var best string
	var bestTime time.Time
	var bestM manifest
	for _, dir := range matches {
		if try(dir) {
			st, err := os.Stat(filepath.Join(dir, "manifest.json"))
			if err == nil && st.ModTime().After(bestTime) {
				best, bestTime, bestM = dir, st.ModTime(), m
			}
		}
	}
	if best != "" {
		return bestM, best, nil
	}
	return manifest{}, "", errors.New("no package on disk")
}

// verifyPackage fetches what the console downloads from CCS and checks each
// content against the TMD with the package's ticket key.
func verifyPackage(r *result, base, channels, id string) {
	m, dir, err := findPackage(channels, id)
	if err != nil {
		r.fail("package: %v", err)
		return
	}
	r.Info["kind"] = m.Kind
	r.Info["recipe"] = m.Recipe
	r.Info["version"] = fmt.Sprint(m.Version)
	prefix := "/ccs/download/" + strings.ToLower(m.TitleID) + "/"
	if m.Recipe != "" {
		prefix = "/ccs/download/recipe/" + m.Recipe + "/" + strings.ToLower(m.TitleID) + "/"
	}
	tmdBytes, err := ccsGet(base, prefix+"tmd")
	if err != nil {
		r.fail("CCS tmd: %v", err)
		return
	}
	tikBytes, err := os.ReadFile(filepath.Join(dir, "ticket.bin"))
	if err != nil {
		r.fail("ticket: %v", err)
		return
	}
	var wd wadlib.WAD
	if err := wd.LoadTMD(tmdBytes); err != nil {
		r.fail("CCS tmd does not parse: %v", err)
		return
	}
	if err := wd.LoadTicket(tikBytes); err != nil {
		r.fail("ticket does not parse: %v", err)
		return
	}
	if got := fmt.Sprintf("%016x", wd.TMD.TitleID); got != strings.ToLower(m.TitleID) {
		r.fail("CCS tmd is for %s", got)
		return
	}
	key := wd.Ticket.GetTitleKey()
	r.Info["ios"] = fmt.Sprint(wd.TMD.SystemVersionLow)
	var total int64
	var wiimmfi, nwfc int
	for _, rec := range wd.TMD.Contents {
		name := fmt.Sprintf("%08x", rec.ID)
		sum, size, w, n, err := ccsContent(base, prefix+name, key, rec.Index, rec.Size)
		if err != nil {
			r.fail("content %s: %v", name, err)
			return
		}
		if size != int64(rec.Size) || !bytes.Equal(sum, rec.Hash[:]) {
			r.fail("content %s (index %d) does not match the TMD hash", name, rec.Index)
			return
		}
		total += size
		wiimmfi += w
		nwfc += n
	}
	r.Info["contents"] = fmt.Sprint(len(wd.TMD.Contents))
	r.Info["content_bytes"] = fmt.Sprint(total)
	r.Info["wiimmfi_strings"] = fmt.Sprint(wiimmfi)
	r.Info["nintendowifi_strings"] = fmt.Sprint(nwfc)
	r.step("CCS: %d contents, %d bytes, all hashes match", len(wd.TMD.Contents), total)
}

func ccsGet(base, path string) ([]byte, error) {
	req, _ := http.NewRequest("GET", base+path, nil)
	req.Host = "ccs.wiirw.bot.nu"
	req.Header.Set("User-Agent", "wii libnup/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}

// ccsContent streams one encrypted content, decrypting it as it arrives, and
// returns the SHA-1 of the plain data (trimmed to the TMD size).
func ccsContent(base, path string, key [16]byte, index uint16, size uint64) ([]byte, int64, int, int, error) {
	req, _ := http.NewRequest("GET", base+path, nil)
	req.Host = "ccs.wiirw.bot.nu"
	req.Header.Set("User-Agent", "wii libnup/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, 0, 0, 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	block, _ := aes.NewCipher(key[:])
	var iv [16]byte
	binary.BigEndian.PutUint16(iv[:], index)
	dec := cipher.NewCBCDecrypter(block, iv[:])
	h := sha1.New()
	buf := make([]byte, 1<<20)
	var got, plain int64
	var wiimmfi, nwfc int
	var tail []byte
	for {
		n, err := io.ReadFull(resp.Body, buf)
		n -= n % 16
		if n > 0 {
			dec.CryptBlocks(buf[:n], buf[:n])
			chunk := buf[:n]
			if remain := int64(size) - plain; int64(len(chunk)) > remain {
				chunk = chunk[:max(remain, 0)]
			}
			h.Write(chunk)
			plain += int64(len(chunk))
			// Count the WFC hosts, including ones split across chunks:
			// matches in (tail+head) that lie in neither part alone.
			head := chunk[:min(len(chunk), 15)]
			for _, p := range [][]byte{[]byte("wiimmfi.de"), []byte("nintendowifi.net")} {
				c := bytes.Count(chunk, p)
				edge := append(append([]byte{}, tail...), head...)
				c += bytes.Count(edge, p) - bytes.Count(tail, p) - bytes.Count(head, p)
				if p[0] == 'w' {
					wiimmfi += c
				} else {
					nwfc += c
				}
			}
			tail = append([]byte{}, chunk[max(len(chunk)-15, 0):]...)
			got += int64(n)
		}
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			return nil, 0, 0, 0, err
		}
	}
	return h.Sum(nil), plain, wiimmfi, nwfc, nil
}
