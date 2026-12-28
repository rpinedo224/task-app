package store

import (
	"context"

	"task-app/internal/store/sqlcdb"
)

const (
	notStartedID = "01900000-0000-7000-8000-000000000101"
	doneID       = "01900000-0000-7000-8000-000000000103"
)

func (s *Store) RepairStates(ctx context.Context) error {
	states, err := s.WriteQ.ListStates(ctx)
	if err != nil {
		return err
	}
	middle := make([]sqlcdb.TaskState, 0, len(states))
	for _, state := range states {
		if state.ID == notStartedID || state.ID == doneID {
			continue
		}
		middle = append(middle, state)
	}
	order := []string{notStartedID}
	for _, state := range middle {
		order = append(order, state.ID)
	}
	order = append(order, doneID)
	for i, id := range order {
		if err := s.WriteQ.UpdateStateOrder(ctx, sqlcdb.UpdateStateOrderParams{
			SortOrder: int64(i),
			ID:        id,
		}); err != nil {
			return err
		}
	}
	return nil
}
