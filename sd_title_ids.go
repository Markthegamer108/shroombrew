package main

// SD Card Menu safe title IDs for homebrew.
//
// The Shop copies a title to the SD card as private/wii/title/<ID>/content.bin,
// where <ID> is the low four bytes of the title ID used as characters. Retail
// IDs are always four letters or digits. The Open Shop Channel's homebrew IDs
// are "N" plus three hashed bytes, and most contain bytes a FAT short name
// cannot hold: control characters, * " / : < > ? \ |, characters that need a
// long file name (space . + , ; = [ ]), or lowercase letters FAT folds to
// uppercase (the folder would then name another title). The Shop's SD copy
// fails for those (error 209654, reproduced in Dolphin with WiiEAS, 4E2A66D2),
// and homebrew downloads only to the SD card. Such apps get a new ID when the
// catalogue loads; the old one stays an alias so old links still work.
//
// New IDs are "N", two letters or digits, and a digit. Retail IDs end in a
// region letter, so a new ID can never be an installed Nintendo title (an "N"
// ID ending in a letter could be a Virtual Console N64 game such as NAAE).

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
	"strings"
)

// sdUnsafeTitleByte reports whether b cannot stand for itself in a FAT short
// name, so an SD Card Menu folder named after the title ID would fail or
// come back as a different ID.
func sdUnsafeTitleByte(b byte) bool {
	switch {
	case b < 0x20 || b == 0x7f:
		return true
	case b >= 'a' && b <= 'z':
		return true
	}
	return strings.IndexByte("\"*/:<>?\\| .+,;=[]", b) >= 0
}

// sdSafeTitleID reports whether a 16-digit title ID can name its SD Card Menu
// folder unchanged.
func sdSafeTitleID(id string) bool {
	raw, err := hex.DecodeString(id)
	if err != nil || len(raw) != 8 {
		return false
	}
	for _, b := range raw[4:] {
		if sdUnsafeTitleByte(b) {
			return false
		}
	}
	return true
}

const sdIDAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// sdSafeHomebrewIDs gives every non-licensed app whose title ID is not SD
// safe a new one, in place, and returns old ID -> new ID (upper-case hex).
// The choice depends only on the slug and the IDs already taken, so it is the
// same every time the same catalogue loads.
func sdSafeHomebrewIDs(apps []catalogApp) map[string]string {
	taken := make(map[string]bool)
	var unsafe []int
	for i, a := range apps {
		id := classicTitleIDForApp(a)
		if !a.Licensed && !sdSafeTitleID(id) {
			unsafe = append(unsafe, i)
			continue
		}
		taken[id] = true
		for _, v := range a.Variants {
			taken[strings.ToUpper(v.TitleID)] = true
		}
	}
	sort.Slice(unsafe, func(x, y int) bool { return apps[unsafe[x]].Slug < apps[unsafe[y]].Slug })
	moved := make(map[string]string, len(unsafe))
	// Apps that already have an ID keep it; the others choose around them.
	var fresh []int
	for _, i := range unsafe {
		pin := strings.ToUpper(apps[i].SDTitleID)
		if strings.HasPrefix(pin, "00010001") && sdSafeTitleID(pin) && !taken[pin] {
			taken[pin] = true
			moved[classicTitleIDForApp(apps[i])] = pin
			apps[i].Shop.TitleId = pin
			continue
		}
		fresh = append(fresh, i)
	}
	for _, i := range fresh {
		old := classicTitleIDForApp(apps[i])
		for n := 0; ; n++ {
			sum := sha256.Sum256([]byte("shroombrew-sd-title:" + apps[i].Slug + ":" + strconv.Itoa(n)))
			low := []byte{'N', sdIDAlphabet[int(sum[0])%36], sdIDAlphabet[int(sum[1])%36], '0' + sum[2]%10}
			id := "00010001" + strings.ToUpper(hex.EncodeToString(low))
			if taken[id] {
				continue
			}
			taken[id] = true
			apps[i].Shop.TitleId = id
			moved[old] = id
			break
		}
	}
	return moved
}
