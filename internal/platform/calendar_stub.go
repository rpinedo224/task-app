//go:build !darwin

package platform

func CalendarSetup() CalendarAccess {
	return CalendarAccess{Status: "unsupported", Calendars: []CalendarInfo{}}
}

func RequestCalendarAccess() CalendarAccess {
	return CalendarSetup()
}

func UpsertCalendarEvent(event CalendarEvent) (string, error) {
	return event.ID, nil
}

func DeleteCalendarEvent(id string) error {
	return nil
}

func DeleteCalendarTaskEvents(taskID, eventID string) error {
	return nil
}
