package main

import (
	"os"
	"strings"
	"testing"
)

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
	if captureWindowHeight < 148 {
		t.Fatalf("capture height = %d, want enough room for the title-bar inset and field", captureWindowHeight)
	}
}

func TestAppDisplayName(t *testing.T) {
	if displayName != "Task App" {
		t.Fatalf("displayName = %q, want Task App", displayName)
	}
	if appName != "task-app" {
		t.Fatalf("appName = %q, want task-app", appName)
	}
}

func TestAppBundleUsesDisplayName(t *testing.T) {
	for _, path := range []string{"build/darwin/Info.plist", "build/darwin/Info.dev.plist"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if !strings.Contains(text, "<string>Task App</string>") {
			t.Fatalf("%s missing Task App display name", path)
		}
		if strings.Contains(text, "© 2026, task-app") {
			t.Fatalf("%s still shows task-app in the copyright", path)
		}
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
