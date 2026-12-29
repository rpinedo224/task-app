package store

import (
	"context"
	"database/sql"
	"time"

	"task-app/internal/days"
	"task-app/internal/store/sqlcdb"
)

func (s *Store) NormalizeDays(ctx context.Context) error {
	tasks, err := s.WriteQ.ListAllVisibleTasks(ctx)
	if err != nil {
		return err
	}
	now := time.Now()
	today := days.LocalToday(now)
	stamp := now.UTC().Format(time.RFC3339)
	for _, task := range tasks {
		start := today
		if task.StartsAt.Valid {
			if day := days.LocalDay(task.StartsAt.String, now); day != "" {
				start = day
			}
		} else if task.DueAt.Valid {
			if day := days.LocalDay(task.DueAt.String, now); day != "" {
				start = day
			}
		}
		end := start
		if task.DueAt.Valid {
			if day := days.LocalDay(task.DueAt.String, now); day != "" {
				end = day
			}
		}
		if end < start {
			end = start
		}
		startValue := start
		endValue := end
		if start == end && task.StartsAt.Valid && days.HasTime(task.StartsAt.String) {
			if stampTime, ok := days.ParseStamp(task.StartsAt.String, now); ok {
				startValue = days.CombineDayTime(start, stampTime.Hour(), stampTime.Minute(), now)
				endValue = startValue
				if task.DueAt.Valid && days.HasTime(task.DueAt.String) {
					if dueTime, ok := days.ParseStamp(task.DueAt.String, now); ok {
						endValue = days.CombineDayTime(end, dueTime.Hour(), dueTime.Minute(), now)
					}
				}
			}
		}
		if err := s.WriteQ.UpdateTaskDates(ctx, sqlcdb.UpdateTaskDatesParams{
			StartsAt:  sql.NullString{String: startValue, Valid: true},
			DueAt:     sql.NullString{String: endValue, Valid: true},
			UpdatedAt: stamp,
			ID:        task.ID,
		}); err != nil {
			return err
		}
		if task.StateID.Valid && task.StateID.String == "01900000-0000-7000-8000-000000000103" && !task.FinishedAt.Valid {
			if _, err := s.WriteQ.UpdateTaskState(ctx, sqlcdb.UpdateTaskStateParams{
				StateID:    task.StateID,
				FinishedAt: sql.NullString{String: today, Valid: true},
				UpdatedAt:  stamp,
				ID:         task.ID,
			}); err != nil {
				return err
			}
		}
		if task.FinishedAt.Valid {
			if day := days.LocalDay(task.FinishedAt.String, now); day != "" && day != task.FinishedAt.String {
				if _, err := s.WriteQ.UpdateTaskState(ctx, sqlcdb.UpdateTaskStateParams{
					StateID:    task.StateID,
					FinishedAt: sql.NullString{String: day, Valid: true},
					UpdatedAt:  stamp,
					ID:         task.ID,
				}); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
