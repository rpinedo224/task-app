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
	if mainWindowWidth != 954 || mainWindowHeight != 535 {
		t.Fatalf("default size = %dx%d, want 954x535", mainWindowWidth, mainWindowHeight)
	}
	if captureWindowWidth > 480 || captureWindowHeight > 168 {
		t.Fatalf("capture size = %dx%d, want a compact window", captureWindowWidth, captureWindowHeight)
	}
}

func TestCaptureURLDetection(t *testing.T) {
	if !isCaptureURL("taskapp://capture") {
		t.Fatal("expected capture url")
	}
	if isCaptureURL("taskapp://open") {
		t.Fatal("did not expect capture url")
	}
}

func TestWidgetOpensCaptureOnlyOnColdStart(t *testing.T) {
	if !widgetOpensCapture(true) {
		t.Fatal("cold start from the widget should open quick capture")
	}
	if widgetOpensCapture(false) {
		t.Fatal("a running app should open the main window")
	}
}
