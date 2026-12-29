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

static NSDate *parseStamp(const char *value) {
	if (value == NULL) {
		return nil;
	}
	NSString *text = [NSString stringWithUTF8String:value];
	NSISO8601DateFormatter *iso = [[NSISO8601DateFormatter alloc] init];
	iso.formatOptions = NSISO8601DateFormatWithInternetDateTime;
	NSDate *stamp = [iso dateFromString:text];
	if (stamp != nil) {
		return stamp;
	}
	NSDateFormatter *local = [[NSDateFormatter alloc] init];
	local.locale = [NSLocale localeWithLocaleIdentifier:@"en_US_POSIX"];
	local.timeZone = [NSTimeZone localTimeZone];
	if (text.length > 10) {
		local.dateFormat = @"yyyy-MM-dd'T'HH:mm:ss";
		stamp = [local dateFromString:text];
		if (stamp != nil) {
			return stamp;
		}
	}
	local.dateFormat = @"yyyy-MM-dd";
	return [local dateFromString:text];
}

static const char *upsertCalendarEvent(const char *eventID, const char *calendarID, const char *title, const char *notes, const char *start, const char *end, int allDay) {
	@autoreleasepool {
		EKEventStore *store = calendarStore();
		EKAuthorizationStatus status = [EKEventStore authorizationStatusForEntityType:EKEntityTypeEvent];
		if (status != EKAuthorizationStatusFullAccess && status != EKAuthorizationStatusWriteOnly) {
			return NULL;
		}
		EKEvent *event = nil;
		if (eventID != NULL && eventID[0] != '\0') {
			event = [store eventWithIdentifier:[NSString stringWithUTF8String:eventID]];
		}
		if (event == nil) {
			event = [EKEvent eventWithEventStore:store];
		}
		EKCalendar *calendar = nil;
		if (calendarID != NULL && calendarID[0] != '\0') {
			calendar = [store calendarWithIdentifier:[NSString stringWithUTF8String:calendarID]];
		}
		if (calendar == nil) {
			calendar = store.defaultCalendarForNewEvents;
		}
		if (calendar == nil) {
			return NULL;
		}
		NSDate *startDate = parseStamp(start);
		NSDate *endDate = parseStamp(end);
		if (startDate == nil) {
			return NULL;
		}
		if (endDate == nil) {
			endDate = startDate;
		}
		event.calendar = calendar;
		event.title = title == NULL ? @"" : [NSString stringWithUTF8String:title];
		event.notes = notes == NULL ? @"" : [NSString stringWithUTF8String:notes];
		event.allDay = allDay ? YES : NO;
		if (allDay) {
			NSCalendar *gregorian = [NSCalendar currentCalendar];
			NSDate *startDay = [gregorian startOfDayForDate:startDate];
			NSDate *endDay = [gregorian startOfDayForDate:endDate];
			event.startDate = startDay;
			event.endDate = endDay;
		} else {
			event.startDate = startDate;
			event.endDate = [endDate compare:startDate] == NSOrderedDescending ? endDate : [startDate dateByAddingTimeInterval:3600];
		}
		NSError *error = nil;
		if (![store saveEvent:event span:EKSpanThisEvent commit:YES error:&error]) {
			return NULL;
		}
		if (event.eventIdentifier == nil) {
			return NULL;
		}
		return strdup(event.eventIdentifier.UTF8String);
	}
}

static int deleteCalendarEvent(const char *eventID) {
	@autoreleasepool {
		if (eventID == NULL || eventID[0] == '\0') {
			return 1;
		}
		EKEventStore *store = calendarStore();
		EKAuthorizationStatus status = [EKEventStore authorizationStatusForEntityType:EKEntityTypeEvent];
		if (status != EKAuthorizationStatusFullAccess && status != EKAuthorizationStatusWriteOnly) {
			return 0;
		}
		EKEvent *event = [store eventWithIdentifier:[NSString stringWithUTF8String:eventID]];
		if (event == nil) {
			return 1;
		}
		NSError *error = nil;
		return [store removeEvent:event span:EKSpanThisEvent commit:YES error:&error] ? 1 : 0;
	}
}
*/
import "C"

import (
	"encoding/json"
	"errors"
	"unsafe"
)

var errCalendarWrite = errors.New("calendar write failed")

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

func UpsertCalendarEvent(event CalendarEvent) (string, error) {
	cID := C.CString(event.ID)
	cCal := C.CString(event.CalendarID)
	cTitle := C.CString(event.Title)
	cNotes := C.CString(event.Notes)
	cStart := C.CString(event.Start)
	cEnd := C.CString(event.End)
	defer C.free(unsafe.Pointer(cID))
	defer C.free(unsafe.Pointer(cCal))
	defer C.free(unsafe.Pointer(cTitle))
	defer C.free(unsafe.Pointer(cNotes))
	defer C.free(unsafe.Pointer(cStart))
	defer C.free(unsafe.Pointer(cEnd))
	allDay := 0
	if event.AllDay {
		allDay = 1
	}
	cOut := C.upsertCalendarEvent(cID, cCal, cTitle, cNotes, cStart, cEnd, C.int(allDay))
	if cOut == nil {
		return "", errCalendarWrite
	}
	defer C.free(unsafe.Pointer(cOut))
	return C.GoString(cOut), nil
}

func DeleteCalendarEvent(id string) error {
	cID := C.CString(id)
	defer C.free(unsafe.Pointer(cID))
	if C.deleteCalendarEvent(cID) == 0 {
		return errCalendarWrite
	}
	return nil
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
