package main

import "testing"

func TestLegacyWiiFrontendES3(t *testing.T) {
	in := "let a = 1; parent.goto(url); if (p >= Math.ceil(1000 * (1.15 ** owned))) {}"
	want := "var a = 1; parent['goto'](url); if (p >= Math.ceil(1000 * Math.pow(1.15, owned))) {}"
	if got := legacyWiiFrontend(in); got != want {
		t.Fatalf("legacyWiiFrontend:\n got %s\nwant %s", got, want)
	}
	// The console objects the desktop copies comment out come back.
	in = "//var shop = new wiiShop() ;\nvar kbd = null; //new wiiKeyboard();"
	want = "var shop = (typeof wiiShop != 'undefined') ? new wiiShop() : null;\nvar kbd = (typeof wiiKeyboard != 'undefined') ? new wiiKeyboard() : null;"
	if got := legacyWiiFrontend(in); got != want {
		t.Fatalf("console objects:\n got %s\nwant %s", got, want)
	}
}
