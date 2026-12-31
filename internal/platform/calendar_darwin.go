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

static NSLock *calendarLock(void) {
	static NSLock *lock = nil;
	static dispatch_once_t once;
	dispatch_once(&once, ^{
		lock = [[NSLock alloc] init];
	});
	return lock;
}

static void resetCalendarStore(void) {
	[calendarStore() reset];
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
	resetCalendarStore();
	return granted;
}

static const char *calendarSnapshotJSON(void) {
	@autoreleasepool {
		[calendarLock() lock];
		resetCalendarStore();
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
		[calendarLock() unlock];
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

static NSString *taskURLString(const char *taskID) {
	if (taskID == NULL || taskID[0] == '\0') {
		return nil;
	}
	return [NSString stringWithFormat:@"taskapp://task/%s", taskID];
}

static BOOL sameDay(NSDate *left, NSDate *right) {
	if (left == nil || right == nil) {
		return NO;
	}
	return [[NSCalendar currentCalendar] isDate:left inSameDayAsDate:right];
}

static NSDate *eventEndDay(EKEvent *event) {
	NSDate *end = event.endDate ?: event.startDate;
	if (end == nil) {
		return nil;
	}
	NSCalendar *calendar = [NSCalendar currentCalendar];
	NSDate *startOfEnd = [calendar startOfDayForDate:end];
	if (event.allDay && event.startDate != nil && [end isEqualToDate:startOfEnd] && [end compare:event.startDate] == NSOrderedDescending) {
		return [calendar dateByAddingUnit:NSCalendarUnitDay value:-1 toDate:startOfEnd options:0];
	}
	return startOfEnd;
}

static BOOL eventHasForeignURL(EKEvent *event, NSString *taskURL) {
	NSString *url = event.URL.absoluteString ?: @"";
	if (url.length == 0) {
		return NO;
	}
	if (taskURL != nil && [url isEqualToString:taskURL]) {
		return NO;
	}
	return [url hasPrefix:@"taskapp://task/"];
}

static BOOL eventMatchesTask(EKEvent *event, NSString *taskURL, NSString *title, NSDate *startDate, NSDate *endDate, BOOL allDay) {
	if (event == nil) {
		return NO;
	}
	NSString *url = event.URL.absoluteString ?: @"";
	if (taskURL != nil && [url isEqualToString:taskURL]) {
		return YES;
	}
	if (eventHasForeignURL(event, taskURL)) {
		return NO;
	}
	if (event.notes.length > 0) {
		return NO;
	}
	if (title == nil || event.title == nil || ![event.title isEqualToString:title]) {
		return NO;
	}
	if (event.allDay != allDay) {
		return NO;
	}
	if (!sameDay(event.startDate, startDate)) {
		return NO;
	}
	NSDate *wantEnd = endDate ?: startDate;
	if (allDay) {
		return sameDay(eventEndDay(event), wantEnd);
	}
	return sameDay(event.endDate ?: event.startDate, wantEnd);
}

static EKEvent *eventForIdentifier(EKEventStore *store, NSString *eventID) {
	if (eventID.length == 0) {
		return nil;
	}
	EKEvent *event = [store eventWithIdentifier:eventID];
	if (event != nil) {
		return event;
	}
	EKCalendarItem *item = [store calendarItemWithIdentifier:eventID];
	if ([item isKindOfClass:[EKEvent class]]) {
		return (EKEvent *)item;
	}
	return nil;
}

static void addUniqueEvent(NSMutableArray<EKEvent *> *events, EKEvent *event) {
	if (event == nil) {
		return;
	}
	NSString *identifier = event.eventIdentifier ?: event.calendarItemIdentifier;
	for (EKEvent *existing in events) {
		NSString *existingID = existing.eventIdentifier ?: existing.calendarItemIdentifier;
		if (existing == event || (identifier.length > 0 && [existingID isEqualToString:identifier])) {
			return;
		}
	}
	[events addObject:event];
}

static NSArray<EKEvent *> *matchingTaskEvents(EKEventStore *store, NSString *eventID, NSString *taskURL, NSString *title, NSDate *startDate, NSDate *endDate, BOOL allDay) {
	NSMutableArray<EKEvent *> *matches = [NSMutableArray array];
	addUniqueEvent(matches, eventForIdentifier(store, eventID));
	if (startDate == nil) {
		return matches;
	}
	NSCalendar *calendar = [NSCalendar currentCalendar];
	NSDate *from = [calendar dateByAddingUnit:NSCalendarUnitDay value:-2 toDate:startDate options:0];
	NSDate *toBase = endDate ?: startDate;
	NSDate *to = [calendar dateByAddingUnit:NSCalendarUnitDay value:3 toDate:toBase options:0];
	NSPredicate *predicate = [store predicateForEventsWithStartDate:from endDate:to calendars:nil];
	for (EKEvent *candidate in [store eventsMatchingPredicate:predicate]) {
		if (eventMatchesTask(candidate, taskURL, title, startDate, endDate, allDay)) {
			addUniqueEvent(matches, candidate);
		}
	}
	if (taskURL != nil) {
		NSDate *wideFrom = [calendar dateByAddingUnit:NSCalendarUnitYear value:-2 toDate:[NSDate date] options:0];
		NSDate *wideTo = [calendar dateByAddingUnit:NSCalendarUnitYear value:2 toDate:[NSDate date] options:0];
		NSPredicate *wide = [store predicateForEventsWithStartDate:wideFrom endDate:wideTo calendars:nil];
		for (EKEvent *candidate in [store eventsMatchingPredicate:wide]) {
			NSString *url = candidate.URL.absoluteString ?: @"";
			if ([url isEqualToString:taskURL]) {
				addUniqueEvent(matches, candidate);
			}
		}
	}
	return matches;
}

static BOOL removeEvent(EKEventStore *store, EKEvent *event) {
	if (event == nil) {
		return YES;
	}
	NSError *error = nil;
	return [store removeEvent:event span:EKSpanThisEvent commit:YES error:&error];
}

static const char *upsertCalendarEvent(const char *eventID, const char *taskID, const char *calendarID, const char *title, const char *notes, const char *start, const char *end, int allDay) {
	@autoreleasepool {
		[calendarLock() lock];
		resetCalendarStore();
		EKEventStore *store = calendarStore();
		EKAuthorizationStatus status = [EKEventStore authorizationStatusForEntityType:EKEntityTypeEvent];
		if (status != EKAuthorizationStatusFullAccess) {
			[calendarLock() unlock];
			return NULL;
		}
		NSDate *startDate = parseStamp(start);
		NSDate *endDate = parseStamp(end);
		if (startDate == nil) {
			[calendarLock() unlock];
			return NULL;
		}
		if (endDate == nil) {
			endDate = startDate;
		}
		NSString *eventIDString = eventID == NULL ? @"" : [NSString stringWithUTF8String:eventID];
		NSString *taskURL = taskURLString(taskID);
		NSString *titleString = title == NULL ? @"" : [NSString stringWithUTF8String:title];
		NSArray<EKEvent *> *matches = matchingTaskEvents(store, eventIDString, taskURL, titleString, startDate, endDate, allDay ? YES : NO);
		EKEvent *event = nil;
		if (eventIDString.length > 0) {
			event = eventForIdentifier(store, eventIDString);
		}
		if (event == nil && matches.count > 0) {
			event = matches[0];
		}
		for (EKEvent *match in matches) {
			if (event != nil && match != event && ![(match.eventIdentifier ?: @"") isEqualToString:(event.eventIdentifier ?: @"")]) {
				removeEvent(store, match);
			}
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
			[calendarLock() unlock];
			return NULL;
		}
		event.calendar = calendar;
		event.title = titleString;
		event.notes = notes == NULL ? @"" : [NSString stringWithUTF8String:notes];
		event.allDay = allDay ? YES : NO;
		if (taskURL != nil) {
			event.URL = [NSURL URLWithString:taskURL];
		}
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
			[calendarLock() unlock];
			return NULL;
		}
		NSString *savedID = event.eventIdentifier ?: event.calendarItemIdentifier;
		[calendarLock() unlock];
		if (savedID == nil) {
			return NULL;
		}
		return strdup(savedID.UTF8String);
	}
}

static int deleteCalendarEvent(const char *eventID) {
	@autoreleasepool {
		if (eventID == NULL || eventID[0] == '\0') {
			return 1;
		}
		[calendarLock() lock];
		resetCalendarStore();
		EKEventStore *store = calendarStore();
		EKAuthorizationStatus status = [EKEventStore authorizationStatusForEntityType:EKEntityTypeEvent];
		if (status != EKAuthorizationStatusFullAccess) {
			[calendarLock() unlock];
			return 0;
		}
		EKEvent *event = eventForIdentifier(store, [NSString stringWithUTF8String:eventID]);
		int ok = event == nil ? 1 : (removeEvent(store, event) ? 1 : 0);
		[calendarLock() unlock];
		return ok;
	}
}

static int deleteCalendarTaskEvents(const char *taskID, const char *eventID) {
	@autoreleasepool {
		[calendarLock() lock];
		resetCalendarStore();
		EKEventStore *store = calendarStore();
		EKAuthorizationStatus status = [EKEventStore authorizationStatusForEntityType:EKEntityTypeEvent];
		if (status != EKAuthorizationStatusFullAccess) {
			[calendarLock() unlock];
			return 0;
		}
		NSString *taskURL = taskURLString(taskID);
		NSString *eventIDString = eventID == NULL ? @"" : [NSString stringWithUTF8String:eventID];
		NSMutableArray<EKEvent *> *matches = [NSMutableArray array];
		addUniqueEvent(matches, eventForIdentifier(store, eventIDString));
		if (taskURL != nil) {
			NSCalendar *calendar = [NSCalendar currentCalendar];
			NSDate *from = [calendar dateByAddingUnit:NSCalendarUnitYear value:-2 toDate:[NSDate date] options:0];
			NSDate *to = [calendar dateByAddingUnit:NSCalendarUnitYear value:2 toDate:[NSDate date] options:0];
			NSPredicate *predicate = [store predicateForEventsWithStartDate:from endDate:to calendars:nil];
			for (EKEvent *candidate in [store eventsMatchingPredicate:predicate]) {
				NSString *url = candidate.URL.absoluteString ?: @"";
				if ([url isEqualToString:taskURL]) {
					addUniqueEvent(matches, candidate);
				}
			}
		}
		int ok = 1;
		for (EKEvent *event in matches) {
			if (!removeEvent(store, event)) {
				ok = 0;
			}
		}
		[calendarLock() unlock];
		return ok;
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
	cTask := C.CString(event.TaskID)
	cCal := C.CString(event.CalendarID)
	cTitle := C.CString(event.Title)
	cNotes := C.CString(event.Notes)
	cStart := C.CString(event.Start)
	cEnd := C.CString(event.End)
	defer C.free(unsafe.Pointer(cID))
	defer C.free(unsafe.Pointer(cTask))
	defer C.free(unsafe.Pointer(cCal))
	defer C.free(unsafe.Pointer(cTitle))
	defer C.free(unsafe.Pointer(cNotes))
	defer C.free(unsafe.Pointer(cStart))
	defer C.free(unsafe.Pointer(cEnd))
	allDay := 0
	if event.AllDay {
		allDay = 1
	}
	cOut := C.upsertCalendarEvent(cID, cTask, cCal, cTitle, cNotes, cStart, cEnd, C.int(allDay))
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

func DeleteCalendarTaskEvents(taskID, eventID string) error {
	cTask := C.CString(taskID)
	cID := C.CString(eventID)
	defer C.free(unsafe.Pointer(cTask))
	defer C.free(unsafe.Pointer(cID))
	if C.deleteCalendarTaskEvents(cTask, cID) == 0 {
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
