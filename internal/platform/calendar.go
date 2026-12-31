package platform

type CalendarInfo struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Source string `json:"source"`
}

type CalendarAccess struct {
	Supported bool           `json:"supported"`
	Status    string         `json:"status"`
	Calendars []CalendarInfo `json:"calendars"`
	DefaultID string         `json:"default_id"`
}

type CalendarEvent struct {
	ID         string
	TaskID     string
	Title      string
	Notes      string
	CalendarID string
	Start      string
	End        string
	AllDay     bool
}
