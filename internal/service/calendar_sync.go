package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"task-app/internal/config"
	"task-app/internal/days"
	"task-app/internal/platform"
	"task-app/internal/store"
	"task-app/internal/store/sqlcdb"
)

type calendarRefs struct {
	EventKit string `json:"eventkit,omitempty"`
}

var (
	calendarAccess = platform.CalendarSetup
	upsertCalendar = platform.UpsertCalendarEvent
	deleteCalendar = platform.DeleteCalendarEvent
)

func SyncCalendar(ctx context.Context, st *store.Store, configPath string) error {
	access := calendarAccess()
	if !access.Supported || (access.Status != "full" && access.Status != "write_only") {
		return nil
	}
	calendarID := access.DefaultID
	if configPath != "" {
		cfg, err := config.Load(configPath)
		if err != nil {
			return err
		}
		if cfg.Calendar.ID != "" {
			calendarID = cfg.Calendar.ID
		}
	}
	tasks, err := st.ReadQ.ListAllTasks(ctx)
	if err != nil {
		return err
	}
	now := time.Now()
	stamp := now.UTC().Format(time.RFC3339)
	for _, task := range tasks {
		refs := parseCalendarRefs(task.ExternalRefs)
		if task.ParentTaskID.Valid {
			if refs.EventKit != "" {
				_ = deleteCalendar(refs.EventKit)
				_ = st.WriteQ.UpdateTaskExternalRefs(ctx, sqlcdb.UpdateTaskExternalRefsParams{
					ExternalRefs: "{}",
					UpdatedAt:    stamp,
					ID:           task.ID,
				})
			}
			continue
		}
		if task.DeletedAt.Valid {
			if refs.EventKit != "" {
				_ = deleteCalendar(refs.EventKit)
				_ = st.WriteQ.UpdateTaskExternalRefs(ctx, sqlcdb.UpdateTaskExternalRefsParams{
					ExternalRefs: "{}",
					UpdatedAt:    stamp,
					ID:           task.ID,
				})
			}
			continue
		}
		event := calendarEventFromTask(task, calendarID, now)
		id, err := upsertCalendar(eventWithID(event, refs.EventKit))
		if err != nil {
			slog.Error("sync calendar event", "id", task.ID, "err", err)
			continue
		}
		if id != "" && id != refs.EventKit {
			refs.EventKit = id
			data, err := json.Marshal(refs)
			if err != nil {
				return err
			}
			if err := st.WriteQ.UpdateTaskExternalRefs(ctx, sqlcdb.UpdateTaskExternalRefsParams{
				ExternalRefs: string(data),
				UpdatedAt:    stamp,
				ID:           task.ID,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func eventWithID(event platform.CalendarEvent, id string) platform.CalendarEvent {
	event.ID = id
	return event
}

func calendarEventFromTask(task sqlcdb.Task, calendarID string, now time.Time) platform.CalendarEvent {
	start := days.LocalToday(now)
	end := start
	if task.StartsAt.Valid && task.StartsAt.String != "" {
		start = task.StartsAt.String
	}
	if task.DueAt.Valid && task.DueAt.String != "" {
		end = task.DueAt.String
	}
	startDay := days.LocalDay(start, now)
	endDay := days.LocalDay(end, now)
	allDay := startDay != endDay || !days.HasTime(start)
	if allDay {
		start = startDay
		end = endDay
	}
	return platform.CalendarEvent{
		Title:      task.Title,
		Notes:      "",
		CalendarID: calendarID,
		Start:      start,
		End:        end,
		AllDay:     allDay,
	}
}

func parseCalendarRefs(raw string) calendarRefs {
	var refs calendarRefs
	if raw == "" {
		return refs
	}
	_ = json.Unmarshal([]byte(raw), &refs)
	return refs
}
