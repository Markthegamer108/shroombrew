package flashpkg

import (
	"bytes"
	"testing"
)

func TestButtons(t *testing.T) {
	got, err := Buttons(map[string]string{"B": "Space", "nunchuk z": "p", "classic b": "x"})
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]string{}
	for _, e := range got {
		keys[e.Button] = e.Key
	}
	for button, key := range map[string]string{"KEY_BUTTON_LEFT": "KEY_LEFT", "KEY_CL_BUTTON_UP": "KEY_UP", "KEY_BUTTON_B": "32", "KEY_BUTTON_Z": "80", "KEY_CL_BUTTON_B": "88"} {
		if keys[button] != key {
			t.Errorf("%s = %q, want %q", button, keys[button], key)
		}
	}
	for _, bad := range []map[string]string{{"stick": "left"}, {"b": "banana"}, {"b": ""}} {
		if _, err := Buttons(bad); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
	if text := string(keymapFile([]KeymapEntry{{"KEY_CL_BUTTON_RIGHT", "KEY_RIGHT"}})); text != "KEY_CL_BUTTON_RIGHT  KEY_RIGHT\r\n" {
		t.Errorf("%q", text)
	}
}

func TestPreloadSaves(t *testing.T) {
	swf := makeSWF(8, 320, 240, nil, false)
	got, err := PreloadSaves(swf, []string{"store"})
	if err != nil {
		t.Fatal(err)
	}
	before, _, err := Validate(swf)
	if err != nil {
		t.Fatal(err)
	}
	after, _, err := Validate(got)
	if err != nil {
		t.Fatal(err)
	}
	if after.Width != before.Width || after.FrameCount != before.FrameCount || after.Version != before.Version {
		t.Fatalf("%+v became %+v", before, after)
	}
	_, old, _ := parseHeader(swf)
	_, body, _ := parseHeader(got)
	if !bytes.Contains(body, []byte("\x00store\x00")) || !bytes.HasSuffix(body, old[len(old)-2:]) {
		t.Fatalf("%x", body)
	}
	if same, err := PreloadSaves(swf, nil); err != nil || !bytes.Equal(same, swf) {
		t.Fatal("a movie without saves was changed")
	}
	if _, err := PreloadSaves(makeSWF(5, 320, 240, nil, false), []string{"x"}); err == nil {
		t.Fatal("Flash 5 has no saves")
	}
}
