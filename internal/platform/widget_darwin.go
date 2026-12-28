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
	for _, groupID := range []string{"P9Y469X4MQ.group.local.task-app", "group.local.task-app"} {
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
		add(filepath.Join(home, "Library/Group Containers/P9Y469X4MQ.group.local.task-app/widget-snapshot.json"))
		add(filepath.Join(home, "Library/Group Containers/P9Y469X4MQ.group.local.task-app/Library/Application Support/widget-snapshot.json"))
		add(filepath.Join(home, "Library/Group Containers/group.local.task-app/widget-snapshot.json"))
	}
	return paths
}
