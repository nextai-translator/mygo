//go:build windows && (amd64 || arm64)

package windows

import "testing"

func TestQuietKeyMenu(t *testing.T) {
	drawn := &window{surface: &surface{}}
	if !drawn.quietKeyMenu(scKeyMenu, 0) {
		t.Fatal("Alt alone takes a drawn window without a menu bar to its window menu")
	}
	if drawn.quietKeyMenu(scKeyMenu, ' ') {
		t.Fatal("Alt and Space no longer open the window menu")
	}
	if drawn.quietKeyMenu(scKeyMenu, 'f') {
		t.Fatal("Alt and a letter are kept from the window")
	}
	if (&window{surface: &surface{}, hmenu: 1}).quietKeyMenu(scKeyMenu, 0) {
		t.Fatal("Alt alone no longer takes the keyboard to the menu bar")
	}
	if (&window{}).quietKeyMenu(scKeyMenu, 0) {
		t.Fatal("a webview window keeps Alt from the webview's own handling")
	}
	if drawn.quietKeyMenu(scClose, 0) {
		t.Fatal("other window commands are kept")
	}
}
