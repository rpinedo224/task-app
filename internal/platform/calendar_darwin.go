//go:build darwin

package platform

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation -framework EventKit
#import <Foundation/Foundation.h>
#import <EventKit/EventKit.h>

static EKEventStore *calendarStore(void) {
	static EKEventStore *store = nil;
	static dispatch_once_t once;
	dispatch_once(&once, ^{
		store = [[EKEventStore alloc] init];
	});
	return store;
}

static int calendarAuthStatus(void) {
	return (int)[EKEventStore authorizationStatusForEntityType:EKEntityTypeEvent];
}

static int requestFullCalendarAccess(void) {
	EKEventStore *store = calendarStore();
	dispatch_semaphore_t sem = dispatch_semaphore_create(0);
	__block int granted = 0;
	[store requestFullAccessToEventsWithCompletion:^(BOOL ok, NSError *error) {
		granted = ok ? 1 : 0;
		dispatch_semaphore_signal(sem);
	}];
	dispatch_semaphore_wait(sem, dispatch_time(DISPATCH_TIME_NOW, (int64_t)60 * NSEC_PER_SEC));
	return granted;
}

static const char *calendarSnapshotJSON(void) {
	@autoreleasepool {
		EKEventStore *store = calendarStore();
		NSMutableArray *rows = [NSMutableArray array];
		NSString *defaultID = @"";
		EKAuthorizationStatus status = [EKEventStore authorizationStatusForEntityType:EKEntityTypeEvent];
		if (status == EKAuthorizationStatusFullAccess) {
			EKCalendar *fallback = store.defaultCalendarForNewEvents;
			if (fallback.calendarIdentifier != nil) {
				defaultID = fallback.calendarIdentifier;
			}
			for (EKCalendar *calendar in [store calendarsForEntityType:EKEntityTypeEvent]) {
				if (!calendar.allowsContentModifications) {
					continue;
				}
				NSString *source = calendar.source.title ?: @"";
				[rows addObject:@{
					@"id": calendar.calendarIdentifier ?: @"",
					@"title": calendar.title ?: @"",
					@"source": source,
				}];
			}
		}
		NSDictionary *payload = @{
			@"status": @(status),
			@"default_id": defaultID,
			@"calendars": rows,
		};
		NSData *data = [NSJSONSerialization dataWithJSONObject:payload options:0 error:nil];
		if (data == nil) {
			return strdup("{\"status\":0,\"default_id\":\"\",\"calendars\":[]}");
		}
		NSString *json = [[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding];
		return strdup(json.UTF8String);
	}
}
*/
import "C"

import (
	"encoding/json"
	"unsafe"
)

type calendarNative struct {
	Status    int            `json:"status"`
	DefaultID string         `json:"default_id"`
	Calendars []CalendarInfo `json:"calendars"`
}

func CalendarSetup() CalendarAccess {
	return calendarAccessFromNative(readCalendarNative())
}

func RequestCalendarAccess() CalendarAccess {
	status := int(C.calendarAuthStatus())
	if status == 0 || status == 4 {
		C.requestFullCalendarAccess()
	}
	return CalendarSetup()
}

func readCalendarNative() calendarNative {
	cJSON := C.calendarSnapshotJSON()
	if cJSON == nil {
		return calendarNative{Calendars: []CalendarInfo{}}
	}
	defer C.free(unsafe.Pointer(cJSON))
	var native calendarNative
	if err := json.Unmarshal([]byte(C.GoString(cJSON)), &native); err != nil {
		return calendarNative{Calendars: []CalendarInfo{}}
	}
	if native.Calendars == nil {
		native.Calendars = []CalendarInfo{}
	}
	return native
}

func calendarAccessFromNative(native calendarNative) CalendarAccess {
	return CalendarAccess{
		Supported: true,
		Status:    calendarStatusName(native.Status),
		Calendars: native.Calendars,
		DefaultID: native.DefaultID,
	}
}

func calendarStatusName(status int) string {
	switch status {
	case 1:
		return "restricted"
	case 2:
		return "denied"
	case 3:
		return "full"
	case 4:
		return "write_only"
	default:
		return "not_determined"
	}
}
