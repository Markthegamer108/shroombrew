package flashpkg

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// The names the runtime knows (read from Back to Nature's program). There are
// none for the Nunchuk's or Classic Controller's sticks.
var wiiButtons = map[string]string{
	"left": "KEY_BUTTON_LEFT", "right": "KEY_BUTTON_RIGHT", "up": "KEY_BUTTON_UP", "down": "KEY_BUTTON_DOWN",
	"a": "KEY_BUTTON_A", "b": "KEY_BUTTON_B", "1": "KEY_BUTTON_1", "2": "KEY_BUTTON_2",
	"plus": "KEY_BUTTON_PLUS", "minus": "KEY_BUTTON_MINUS", "home": "KEY_BUTTON_HOME",
	"nunchuk c": "KEY_BUTTON_C", "nunchuk z": "KEY_BUTTON_Z",
	"classic left": "KEY_CL_BUTTON_LEFT", "classic right": "KEY_CL_BUTTON_RIGHT",
	"classic up": "KEY_CL_BUTTON_UP", "classic down": "KEY_CL_BUTTON_DOWN",
	"classic a": "KEY_CL_BUTTON_A", "classic b": "KEY_CL_BUTTON_B", "classic x": "KEY_CL_BUTTON_X", "classic y": "KEY_CL_BUTTON_Y",
	"classic l": "KEY_CL_TRIGGER_L", "classic r": "KEY_CL_TRIGGER_R", "classic zl": "KEY_CL_TRIGGER_ZL", "classic zr": "KEY_CL_TRIGGER_ZR",
	"classic plus": "KEY_CL_BUTTON_PLUS", "classic minus": "KEY_CL_BUTTON_MINUS", "classic home": "KEY_CL_BUTTON_HOME",
}

var flashKeys = map[string]string{
	"left": "KEY_LEFT", "right": "KEY_RIGHT", "up": "KEY_UP", "down": "KEY_DOWN",
	"enter": "KEY_ENTER", "escape": "KEY_ESCAPE", "tab": "KEY_TAB", "shift": "KEY_SHIFT", "ctrl": "KEY_CTRL",
	"backspace": "KEY_BACKSPACE", "delete": "KEY_DELETE", "insert": "KEY_INSERT", "home": "KEY_HOME", "end": "KEY_END",
	"page up": "KEY_PAGEUP", "page down": "KEY_PAGEDOWN", "space": "32",
}

// Buttons turns a game's button map ({"b": "space", "nunchuk z": "p"}) into
// the runtime's. Both D-pads are arrow keys unless the map says otherwise, and
// the Classic Controller's buttons follow the Wii Remote's of the same name.
func Buttons(m map[string]string) ([]KeymapEntry, error) {
	keys := map[string]string{} // HOME only opens the HOME Menu
	for _, d := range []string{"left", "right", "up", "down"} {
		keys[d], keys["classic "+d] = d, d
	}
	given := map[string]string{}
	for button, key := range m {
		button = strings.ToLower(strings.TrimSpace(button))
		if wiiButtons[button] == "" {
			return nil, fmt.Errorf("there is no button %q", button)
		}
		given[button] = strings.ToLower(strings.TrimSpace(key))
	}
	for button, key := range given {
		keys[button] = key
		if classic := "classic " + button; wiiButtons[classic] != "" && given[classic] == "" {
			keys[classic] = key
		}
	}
	names := make([]string, 0, len(keys))
	for button := range keys {
		names = append(names, button)
	}
	sort.Strings(names)
	var out []KeymapEntry
	for _, button := range names {
		key := keys[button]
		code := flashKeys[key]
		if len(key) == 1 && (key[0] >= 'a' && key[0] <= 'z' || key[0] >= '0' && key[0] <= '9') {
			code = strconv.Itoa(int(strings.ToUpper(key)[0]))
		}
		if code == "" {
			return nil, fmt.Errorf("there is no key %q (for %s)", key, button)
		}
		out = append(out, KeymapEntry{Button: wiiButtons[button], Key: code})
	}
	return out, nil
}
