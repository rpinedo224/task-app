//go:build darwin

package platform

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation
#import <Foundation/Foundation.h>

static const char *groupContainerPath(const char *groupID) {
	@autoreleasepool {
		NSString *identifier = [NSString stringWithUTF8String:groupID];
		NSURL *url = [[NSFileManager defaultManager] containerURLForSecurityApplicationGroupIdentifier:identifier];
		if (url == nil) {
			return NULL;
		}
		return strdup(url.fileSystemRepresentation);
	}
}
*/
import "C"

import (
	"os"
	"path/filepath"
	"strings"
	"unsafe"
)

func WidgetGroupSnapshotPaths() []string {
	seen := map[string]bool{}
	var paths []string
	add := func(path string) {
		if path == "" || seen[path] {
			return
		}
		seen[path] = true
		paths = append(paths, path)
	}
	for _, groupID := range widgetGroupIDs() {
		cID := C.CString(groupID)
		cPath := C.groupContainerPath(cID)
		C.free(unsafe.Pointer(cID))
		if cPath == nil {
			continue
		}
		path := C.GoString(cPath)
		C.free(unsafe.Pointer(cPath))
		if path != "" {
			add(filepath.Join(path, "widget-snapshot.json"))
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		for _, groupID := range widgetGroupIDs() {
			add(filepath.Join(home, "Library/Group Containers", groupID, "widget-snapshot.json"))
			add(filepath.Join(home, "Library/Group Containers", groupID, "Library/Application Support/widget-snapshot.json"))
		}
	}
	return paths
}

func widgetGroupIDs() []string {
	ids := []string{"group.local.task-app"}
	if team := widgetTeamID(); team != "" {
		ids = append([]string{team + ".group.local.task-app"}, ids...)
	}
	return ids
}

func widgetTeamID() string {
	if team := strings.TrimSpace(os.Getenv("TASK_APP_TEAM_ID")); team != "" {
		return team
	}
	if exe, err := os.Executable(); err == nil {
		data, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "..", "Resources", "team-id"))
		if err == nil {
			return strings.TrimSpace(string(data))
		}
	}
	return ""
}
