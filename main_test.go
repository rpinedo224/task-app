package main

import "testing"

func TestMainWindowMinimumFitsLayout(t *testing.T) {
	if mainWindowMinWidth < 720 {
		t.Fatalf("min width = %d, want at least 720", mainWindowMinWidth)
	}
	if mainWindowMinHeight < 420 {
		t.Fatalf("min height = %d, want at least 420", mainWindowMinHeight)
	}
	if mainWindowMinWidth > mainWindowWidth {
		t.Fatalf("min width %d exceeds default width %d", mainWindowMinWidth, mainWindowWidth)
	}
	if mainWindowMinHeight > mainWindowHeight {
		t.Fatalf("min height %d exceeds default height %d", mainWindowMinHeight, mainWindowHeight)
	}
}
