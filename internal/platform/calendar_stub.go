//go:build !darwin

package platform

func CalendarSetup() CalendarAccess {
	return CalendarAccess{Status: "unsupported", Calendars: []CalendarInfo{}}
}

func RequestCalendarAccess() CalendarAccess {
	return CalendarSetup()
}
