package main

import (
	"fmt"
	"os"

	"github.com/wii-tools/wadlib"
)

func main() {
	for _, p := range os.Args[1:] {
		w, err := wadlib.LoadWADFromFile(p)
		if err != nil {
			panic(err)
		}
		t := w.TMD
		fmt.Printf("%s\n  tmd sig=%08x issuer=%q vwii=%v sys=%08x.%08x type=%08x group=%04x region=%04x access=%08x ver=%d contents=%d boot=%d\n",
			p, t.SignatureType, t.Issuer, t.IsvWii, t.SystemVersionHigh, t.SystemVersionLow, t.TitleType, t.GroupID, t.Region, t.AccessRightsFlags, t.TitleVersion, t.NumberOfContents, t.BootIndex)
		k := w.Ticket
		fmt.Printf("  ticket sig=%08x issuer=%q title=%016x ver=%d accessmask=%x/%x lic=%d key=%d\n",
			k.SignatureType, k.Issuer, k.TitleID, k.TitleVersion, k.SystemAccessMask[0], k.SystemAccessMask[1], k.LicenseType, k.KeyType)
	}
}
