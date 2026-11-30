package ui

import (
	"runtime"
	"testing"
)

func TestPasswordMaskFollowsThePlatform(t *testing.T) {
	want := "•"
	if runtime.GOOS == "darwin" {
		want = "⦁"
	}
	if passwordMask != want {
		t.Fatalf("passwordMask = %q, want %q", passwordMask, want)
	}
	ed := &editor{password: true}
	ed.buf.set("abc")
	if got := ed.displayText(); got != want+want+want {
		t.Fatalf("displayText = %q", got)
	}
}
