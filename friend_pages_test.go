package main

import (
	"strings"
	"testing"
)

func TestGiftRows(t *testing.T) {
	out := giftRows([]giftView{
		{ID: "abc123", Name: "<b>Wii Colors</b>", Other: "VB5G-FR62-D68X"},
		{ID: "x');alert(1);//", Name: "bad"},
	})
	if !strings.Contains(out, "&lt;b&gt;Wii Colors&lt;/b&gt;") || strings.Contains(out, "<b>Wii") {
		t.Fatal("gift name must be escaped")
	}
	if !strings.Contains(out, "G_02.html?id=abc123") || !strings.Contains(out, "gift_a.gif") {
		t.Fatal("row must link to the gift on Nintendo's gift banner")
	}
	if strings.Contains(out, "alert") {
		t.Fatal("unexpected gift IDs must be skipped")
	}
}
