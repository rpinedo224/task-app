package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v3/pkg/application"
	"task-app/internal/config"
	"task-app/internal/days"
	"task-app/internal/llm"
	"task-app/internal/platform"
	appruntime "task-app/internal/runtime"
	"task-app/internal/store"
	"task-app/internal/store/sqlcdb"
)

const maxInputRunes = 4000

type Board struct {
	Pending []sqlcdb.Capture    `json:"pending"`
	Tasks   []sqlcdb.Task       `json:"tasks"`
	Recent  []sqlcdb.Task       `json:"recent"`
	Tags    map[string][]string `json:"tags"`
	States  []sqlcdb.TaskState  `json:"states"`
}

type TaskService struct {
	store        *store.Store
	wakeCh       chan struct{}
	snapshotPath string
	parser       llm.Parser
	cancel       context.CancelFunc
	backupDir    string
	configPath   string
	trainCheck   func()
	showMain     func()
	runtime      *appruntime.Manager
}

func (s *TaskService) checkTrain() {
	if s.trainCheck != nil {
		s.trainCheck()
	}
}

func (s *TaskService) SetShowMain(show func()) {
	s.showMain = show
}

func (s *TaskService) ShowMain() {
	if s.showMain != nil {
		s.showMain()
	}
}

func (s *TaskService) AttachRuntime(manager *appruntime.Manager) {
	s.runtime = manager
}

func (s *TaskService) RuntimeStatus() appruntime.Progress {
	if s.runtime == nil {
		return appruntime.Progress{Ready: true}
	}
	return s.runtime.Status()
}

func NewTaskService(st *store.Store, parser llm.Parser, snapshotPath, backupDir, configPath string, trainCheck func()) *TaskService {
	return &TaskService{
		store:        st,
		wakeCh:       make(chan struct{}, 1),
		snapshotPath: snapshotPath,
		parser:       parser,
		backupDir:    backupDir,
		configPath:   configPath,
		trainCheck:   trainCheck,
	}
}

func (s *TaskService) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	runCtx, cancel := context.WithCancel(ctx)
	s.cancel = cancel

	worker := llm.NewWorker(s.store, s.parser, s.wakeCh, s.snapshotPath, func(id string) {
		if app := application.Get(); app != nil {
			app.Event.Emit("tasks:updated", id)
		}
		s.checkTrain()
		go func() {
			if err := SyncCalendar(context.Background(), s.store, s.configPath); err != nil {
				slog.Error("sync calendar", "err", err)
			}
		}()
	})
	go worker.Run(runCtx)
	if s.runtime != nil {
		go s.runtime.Start(runCtx)
	}
	go s.backupLoop(runCtx)
	s.checkTrain()
	go func() {
		if err := SyncCalendar(context.Background(), s.store, s.configPath); err != nil {
			slog.Error("sync calendar", "err", err)
		}
	}()
	return nil
}

func (s *TaskService) ServiceShutdown() error {
	if s.runtime != nil {
		s.runtime.Stop()
	}
	if s.cancel != nil {
		s.cancel()
	}
	if s.store != nil {
		return s.store.Close()
	}
	return nil
}

func (s *TaskService) Capture(ctx context.Context, rawInput string) (sqlcdb.Capture, error) {
	capture, err := Capture(ctx, s.store, s.snapshotPath, rawInput)
	if err != nil {
		return sqlcdb.Capture{}, err
	}
	s.wake()
	if app := application.Get(); app != nil {
		app.Event.Emit("tasks:updated", capture.ID)
	}
	s.checkTrain()
	return capture, nil
}

type TaskEdit struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Category    string   `json:"category"`
	Priority    string   `json:"priority"`
	DueAt       *string  `json:"due_at"`
	StartsAt    *string  `json:"starts_at"`
	Description string   `json:"description"`
	StateID     string   `json:"state_id"`
	Tags        []string `json:"tags"`
}

func (s *TaskService) UpdateTask(ctx context.Context, edit TaskEdit) (sqlcdb.Task, error) {
	title := strings.TrimSpace(edit.Title)
	if title == "" {
		return sqlcdb.Task{}, errors.New("task text is empty")
	}
	if utf8.RuneCountInString(title) > maxInputRunes {
		return sqlcdb.Task{}, fmt.Errorf("task text exceeds %d characters", maxInputRunes)
	}
	current, err := s.store.ReadQ.GetTask(ctx, edit.ID)
	if err != nil {
		return sqlcdb.Task{}, err
	}
	category := strings.TrimSpace(edit.Category)
	if category == "" {
		category = current.Category
	}
	priority := edit.Priority
	if priority == "" {
		priority = current.Priority
	}
	start, end, err := s.editDays(current, edit)
	if err != nil {
		return sqlcdb.Task{}, err
	}
	stateID := current.StateID
	if strings.TrimSpace(edit.StateID) != "" {
		stateID = sql.NullString{String: edit.StateID, Valid: true}
	}
	if !stateID.Valid {
		first, err := s.store.ReadQ.GetFirstState(ctx)
		if err != nil {
			return sqlcdb.Task{}, err
		}
		stateID = sql.NullString{String: first.ID, Valid: true}
	}
	description := edit.Description
	if description == "" {
		description = current.Description
	}
	now := time.Now()
	stamp := now.UTC().Format(time.RFC3339)
	finished := current.FinishedAt
	if _, err := s.store.WriteQ.UpdateTaskFields(ctx, sqlcdb.UpdateTaskFieldsParams{
		Title:       title,
		Category:    category,
		Priority:    priority,
		DueAt:       sql.NullString{String: end, Valid: true},
		StartsAt:    sql.NullString{String: start, Valid: true},
		Description: description,
		StateID:     current.StateID,
		FinishedAt:  finished,
		UpdatedAt:   stamp,
		ID:          edit.ID,
	}); err != nil {
		return sqlcdb.Task{}, err
	}
	if !current.ParentTaskID.Valid {
		if err := s.copyDatesToChildren(ctx, current.ID, start, end, stamp); err != nil {
			return sqlcdb.Task{}, err
		}
	}
	if err := s.replaceTags(ctx, current.ID, edit.Tags); err != nil {
		return sqlcdb.Task{}, err
	}
	if current.CaptureID.Valid {
		_ = s.store.WriteQ.MarkCaptureEdited(ctx, sqlcdb.MarkCaptureEditedParams{UpdatedAt: stamp, ID: current.CaptureID.String})
	}
	if stateID.Valid && (!current.StateID.Valid || current.StateID.String != stateID.String) {
		if _, err := s.MoveTaskState(ctx, current.ID, stateID.String); err != nil {
			return sqlcdb.Task{}, err
		}
	}
	task, err := s.store.ReadQ.GetTask(ctx, current.ID)
	if err != nil {
		return sqlcdb.Task{}, err
	}
	s.changed(task.ID)
	return task, nil
}

func (s *TaskService) MoveTaskState(ctx context.Context, id, stateID string) (sqlcdb.Task, error) {
	task, err := s.store.ReadQ.GetTask(ctx, id)
	if err != nil {
		return sqlcdb.Task{}, err
	}
	states, err := s.store.ReadQ.ListStates(ctx)
	if err != nil {
		return sqlcdb.Task{}, err
	}
	target, ok := stateByID(states, stateID)
	if !ok {
		return sqlcdb.Task{}, errors.New("unknown state")
	}
	if task.ParentTaskID.Valid {
		parent, err := s.store.ReadQ.GetTask(ctx, task.ParentTaskID.String)
		if err != nil {
			return sqlcdb.Task{}, err
		}
		if stateIndex(states, target.ID) < stateIndex(states, parent.StateID.String) {
			return sqlcdb.Task{}, errors.New("subtask cannot move above its parent")
		}
	}
	now := time.Now()
	stamp := now.UTC().Format(time.RFC3339)
	today := days.LocalToday(now)
	doneID := lastState(states).ID
	if err := s.applyState(ctx, task, target.ID, doneID, today, stamp); err != nil {
		return sqlcdb.Task{}, err
	}
	if !task.ParentTaskID.Valid {
		children, err := s.store.ReadQ.ListChildTasks(ctx, sql.NullString{String: task.ID, Valid: true})
		if err != nil {
			return sqlcdb.Task{}, err
		}
		oldIndex := stateIndex(states, task.StateID.String)
		newIndex := stateIndex(states, target.ID)
		leavingDone := task.StateID.String == doneID && target.ID != doneID
		enteringDone := target.ID == doneID
		for _, child := range children {
			childIndex := stateIndex(states, child.StateID.String)
			switch {
			case enteringDone || leavingDone:
				if err := s.applyState(ctx, child, target.ID, doneID, today, stamp); err != nil {
					return sqlcdb.Task{}, err
				}
			case child.StateID.String == task.StateID.String:
				if err := s.applyState(ctx, child, target.ID, doneID, today, stamp); err != nil {
					return sqlcdb.Task{}, err
				}
			case child.StateID.String == target.ID:
			case newIndex < oldIndex && childIndex < newIndex:
				if err := s.applyState(ctx, child, target.ID, doneID, today, stamp); err != nil {
					return sqlcdb.Task{}, err
				}
			}
		}
	}
	updated, err := s.store.ReadQ.GetTask(ctx, id)
	if err != nil {
		return sqlcdb.Task{}, err
	}
	s.changed(updated.ID)
	return updated, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, id string) error {
	current, err := s.store.ReadQ.GetTask(ctx, id)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if !current.ParentTaskID.Valid {
		if err := s.store.WriteQ.SoftDeleteChildren(ctx, sqlcdb.SoftDeleteChildrenParams{
			DeletedAt:    sql.NullString{String: now, Valid: true},
			UpdatedAt:    now,
			ParentTaskID: sql.NullString{String: id, Valid: true},
		}); err != nil {
			return err
		}
	}
	if err := s.store.WriteQ.SoftDeleteTask(ctx, sqlcdb.SoftDeleteTaskParams{
		DeletedAt: sql.NullString{String: now, Valid: true},
		UpdatedAt: now,
		ID:        id,
	}); err != nil {
		return err
	}
	if current.CaptureID.Valid {
		_ = s.store.WriteQ.MarkCaptureEdited(ctx, sqlcdb.MarkCaptureEditedParams{UpdatedAt: now, ID: current.CaptureID.String})
	}
	s.changed(id)
	return nil
}

func (s *TaskService) AddTask(ctx context.Context, captureID, title string) (sqlcdb.Task, error) {
	clean := strings.TrimSpace(title)
	if clean == "" {
		return sqlcdb.Task{}, errors.New("task text is empty")
	}
	capture, err := s.store.ReadQ.GetCapture(ctx, captureID)
	if err != nil {
		return sqlcdb.Task{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return sqlcdb.Task{}, err
	}
	first, err := s.store.ReadQ.GetFirstState(ctx)
	if err != nil {
		return sqlcdb.Task{}, err
	}
	now := time.Now()
	stamp := now.UTC().Format(time.RFC3339)
	days := llm.ResolveTextDays(clean, now, true)
	task, err := s.store.WriteQ.InsertExtractedTask(ctx, sqlcdb.InsertExtractedTaskParams{
		ID:          id.String(),
		CaptureID:   sql.NullString{String: capture.ID, Valid: true},
		SortOrder:   0,
		RawInput:    capture.RawText,
		Title:       clean,
		Category:    "Inbox",
		Priority:    "normal",
		DueAt:       sql.NullString{String: days.End, Valid: true},
		SourceQuote: clean,
		StateID:     sql.NullString{String: first.ID, Valid: true},
		Description: capture.RawText,
		StartsAt:    sql.NullString{String: days.Start, Valid: true},
		NextRunAt:   stamp,
		CreatedAt:   stamp,
		UpdatedAt:   stamp,
	})
	if err != nil {
		return sqlcdb.Task{}, err
	}
	_ = s.store.WriteQ.MarkCaptureEdited(ctx, sqlcdb.MarkCaptureEditedParams{UpdatedAt: stamp, ID: capture.ID})
	s.changed(task.ID)
	return task, nil
}

func (s *TaskService) ListBoard(ctx context.Context) (Board, error) {
	pending, err := s.store.ReadQ.ListOpenCaptures(ctx)
	if err != nil {
		return Board{}, err
	}
	tasks, err := s.store.ReadQ.ListVisibleTasks(ctx)
	if err != nil {
		return Board{}, err
	}
	recent, err := s.store.ReadQ.ListRecentTopLevel(ctx)
	if err != nil {
		return Board{}, err
	}
	states, err := s.store.ReadQ.ListStates(ctx)
	if err != nil {
		return Board{}, err
	}
	rows, err := s.store.ReadQ.ListAllTaskTags(ctx)
	if err != nil {
		return Board{}, err
	}
	if pending == nil {
		pending = []sqlcdb.Capture{}
	}
	if tasks == nil {
		tasks = []sqlcdb.Task{}
	}
	if recent == nil {
		recent = []sqlcdb.Task{}
	}
	if states == nil {
		states = []sqlcdb.TaskState{}
	}
	tags := map[string][]string{}
	for _, row := range rows {
		tags[row.TaskID] = append(tags[row.TaskID], row.Name)
	}
	return Board{Pending: pending, Tasks: tasks, Recent: recent, Tags: tags, States: states}, nil
}

func (s *TaskService) ListStates(ctx context.Context) ([]sqlcdb.TaskState, error) {
	states, err := s.store.ReadQ.ListStates(ctx)
	if states == nil {
		return []sqlcdb.TaskState{}, err
	}
	return states, err
}

func (s *TaskService) CreateState(ctx context.Context, name string) (sqlcdb.TaskState, error) {
	clean := strings.TrimSpace(name)
	if clean == "" {
		return sqlcdb.TaskState{}, errors.New("state name is empty")
	}
	if _, err := s.store.ReadQ.GetStateByName(ctx, clean); err == nil {
		return sqlcdb.TaskState{}, errors.New("state name is taken")
	} else if !errors.Is(err, sql.ErrNoRows) {
		return sqlcdb.TaskState{}, err
	}
	done, err := s.store.ReadQ.GetLastState(ctx)
	if err != nil {
		return sqlcdb.TaskState{}, err
	}
	if err := s.store.WriteQ.UpdateStateOrder(ctx, sqlcdb.UpdateStateOrderParams{
		SortOrder: done.SortOrder + 1,
		ID:        done.ID,
	}); err != nil {
		return sqlcdb.TaskState{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return sqlcdb.TaskState{}, err
	}
	state, err := s.store.WriteQ.InsertState(ctx, sqlcdb.InsertStateParams{
		ID:        id.String(),
		Name:      clean,
		SortOrder: done.SortOrder,
		Locked:    0,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return sqlcdb.TaskState{}, err
	}
	s.changed(state.ID)
	return state, nil
}

func (s *TaskService) RenameState(ctx context.Context, id, name string) (sqlcdb.TaskState, error) {
	clean := strings.TrimSpace(name)
	if clean == "" {
		return sqlcdb.TaskState{}, errors.New("state name is empty")
	}
	current, err := s.store.ReadQ.GetState(ctx, id)
	if err != nil {
		return sqlcdb.TaskState{}, err
	}
	if current.Locked == 1 {
		return sqlcdb.TaskState{}, errors.New("state is locked")
	}
	if existing, err := s.store.ReadQ.GetStateByName(ctx, clean); err == nil && existing.ID != id {
		return sqlcdb.TaskState{}, errors.New("state name is taken")
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return sqlcdb.TaskState{}, err
	}
	state, err := s.store.WriteQ.RenameState(ctx, sqlcdb.RenameStateParams{Name: clean, ID: id})
	if err != nil {
		return sqlcdb.TaskState{}, err
	}
	s.changed(state.ID)
	return state, nil
}

func (s *TaskService) ReorderStates(ctx context.Context, ids []string) error {
	states, err := s.store.ReadQ.ListStates(ctx)
	if err != nil {
		return err
	}
	if len(ids) != len(states) {
		return errors.New("state order is incomplete")
	}
	if ids[0] != states[0].ID || ids[len(ids)-1] != states[len(states)-1].ID {
		return errors.New("locked states cannot move")
	}
	known := map[string]sqlcdb.TaskState{}
	for _, state := range states {
		known[state.ID] = state
	}
	for i, id := range ids {
		state, ok := known[id]
		if !ok {
			return errors.New("unknown state")
		}
		if state.Locked == 1 && ((i == 0 && id != states[0].ID) || (i == len(ids)-1 && id != states[len(states)-1].ID) || (i != 0 && i != len(ids)-1)) {
			return errors.New("locked states cannot move")
		}
		if err := s.store.WriteQ.UpdateStateOrder(ctx, sqlcdb.UpdateStateOrderParams{
			SortOrder: int64(i),
			ID:        id,
		}); err != nil {
			return err
		}
	}
	if err := s.pullSubtasks(ctx); err != nil {
		return err
	}
	s.changed("states")
	return nil
}

func (s *TaskService) DeleteState(ctx context.Context, id string) error {
	current, err := s.store.ReadQ.GetState(ctx, id)
	if err != nil {
		return err
	}
	if current.Locked == 1 {
		return errors.New("state is locked")
	}
	first, err := s.store.ReadQ.GetFirstState(ctx)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.store.WriteQ.ReassignTasksToState(ctx, sqlcdb.ReassignTasksToStateParams{
		StateID:   sql.NullString{String: first.ID, Valid: true},
		UpdatedAt: now,
		StateID_2: sql.NullString{String: id, Valid: true},
	}); err != nil {
		return err
	}
	if err := s.store.WriteQ.DeleteState(ctx, id); err != nil {
		return err
	}
	if err := s.pullSubtasks(ctx); err != nil {
		return err
	}
	s.changed(id)
	return nil
}

func (s *TaskService) RetryCapture(ctx context.Context, id string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.store.WriteQ.RequeueCapture(ctx, sqlcdb.RequeueCaptureParams{
		NextRunAt: now,
		UpdatedAt: now,
		ID:        id,
	}); err != nil {
		return err
	}
	s.wake()
	s.changed(id)
	return nil
}

func (s *TaskService) DismissCapture(ctx context.Context, id string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.store.WriteQ.DismissCapture(ctx, sqlcdb.DismissCaptureParams{
		UpdatedAt: now,
		ID:        id,
	}); err != nil {
		return err
	}
	s.changed(id)
	return nil
}

func (s *TaskService) SkipDeleteConfirm(ctx context.Context) (bool, error) {
	if s.configPath == "" {
		return false, nil
	}
	cfg, err := config.Load(s.configPath)
	if err != nil {
		return false, err
	}
	return cfg.UI.SkipDeleteConfirm, nil
}

func (s *TaskService) SetSkipDeleteConfirm(ctx context.Context, skip bool) error {
	if s.configPath == "" {
		return nil
	}
	cfg, err := config.Load(s.configPath)
	if err != nil {
		return err
	}
	cfg.UI.SkipDeleteConfirm = skip
	return config.Write(s.configPath, cfg)
}

type CalendarSetup struct {
	Supported  bool                    `json:"supported"`
	Status     string                  `json:"status"`
	Calendars  []platform.CalendarInfo `json:"calendars"`
	SelectedID string                  `json:"selected_id"`
	DefaultID  string                  `json:"default_id"`
}

func (s *TaskService) CalendarStatus(ctx context.Context) (CalendarSetup, error) {
	return s.calendarSetup(false)
}

func (s *TaskService) RequestCalendarAccess(ctx context.Context) (CalendarSetup, error) {
	return s.calendarSetup(true)
}

func (s *TaskService) SetCalendarID(ctx context.Context, id string) (CalendarSetup, error) {
	if s.configPath != "" {
		cfg, err := config.Load(s.configPath)
		if err != nil {
			return CalendarSetup{}, err
		}
		cfg.Calendar.ID = strings.TrimSpace(id)
		if err := config.Write(s.configPath, cfg); err != nil {
			return CalendarSetup{}, err
		}
	}
	setup, err := s.calendarSetup(false)
	if err != nil {
		return CalendarSetup{}, err
	}
	go func() {
		if err := SyncCalendar(context.Background(), s.store, s.configPath); err != nil {
			slog.Error("sync calendar", "err", err)
		}
	}()
	return setup, nil
}

func (s *TaskService) calendarSetup(request bool) (CalendarSetup, error) {
	access := platform.CalendarSetup()
	if request {
		access = platform.RequestCalendarAccess()
	}
	setup := CalendarSetup{
		Supported: access.Supported,
		Status:    access.Status,
		Calendars: access.Calendars,
		DefaultID: access.DefaultID,
	}
	if setup.Calendars == nil {
		setup.Calendars = []platform.CalendarInfo{}
	}
	if s.configPath == "" {
		setup.SelectedID = setup.DefaultID
		return setup, nil
	}
	cfg, err := config.Load(s.configPath)
	if err != nil {
		return CalendarSetup{}, err
	}
	setup.SelectedID = cfg.Calendar.ID
	if setup.Status == "full" && setup.SelectedID == "" && setup.DefaultID != "" {
		setup.SelectedID = setup.DefaultID
		cfg.Calendar.ID = setup.DefaultID
		if err := config.Write(s.configPath, cfg); err != nil {
			return CalendarSetup{}, err
		}
	}
	if setup.SelectedID != "" && !calendarListed(setup.Calendars, setup.SelectedID) && setup.DefaultID != "" {
		setup.SelectedID = setup.DefaultID
	}
	return setup, nil
}

func calendarListed(calendars []platform.CalendarInfo, id string) bool {
	for _, calendar := range calendars {
		if calendar.ID == id {
			return true
		}
	}
	return false
}

func (s *TaskService) replaceTags(ctx context.Context, taskID string, names []string) error {
	if err := s.store.WriteQ.ClearTaskTags(ctx, taskID); err != nil {
		return err
	}
	seen := map[string]struct{}{}
	for _, name := range names {
		clean := strings.TrimSpace(name)
		if clean == "" {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		tag, err := s.store.ReadQ.GetTagByName(ctx, clean)
		if err != nil {
			id, idErr := uuid.NewV7()
			if idErr != nil {
				return idErr
			}
			tag, err = s.store.WriteQ.InsertTag(ctx, sqlcdb.InsertTagParams{ID: id.String(), Name: clean})
			if err != nil {
				return err
			}
		}
		if err := s.store.WriteQ.AddTaskTag(ctx, sqlcdb.AddTaskTagParams{TaskID: taskID, TagID: tag.ID}); err != nil {
			return err
		}
	}
	return nil
}

func (s *TaskService) editDays(current sqlcdb.Task, edit TaskEdit) (string, string, error) {
	now := time.Now()
	today := days.LocalToday(now)
	if current.ParentTaskID.Valid {
		parent, err := s.store.ReadQ.GetTask(context.Background(), current.ParentTaskID.String)
		if err != nil {
			return "", "", err
		}
		start := today
		end := today
		if parent.StartsAt.Valid {
			start = parent.StartsAt.String
		}
		if parent.DueAt.Valid {
			end = parent.DueAt.String
		}
		return start, end, nil
	}
	start := today
	end := today
	if current.StartsAt.Valid && current.StartsAt.String != "" {
		start = current.StartsAt.String
	}
	if current.DueAt.Valid && current.DueAt.String != "" {
		end = current.DueAt.String
	}
	startIn := start
	endIn := end
	if edit.StartsAt != nil {
		startIn = strings.TrimSpace(*edit.StartsAt)
	}
	if edit.DueAt != nil {
		endIn = strings.TrimSpace(*edit.DueAt)
	} else if edit.StartsAt != nil {
		endIn = startIn
	}
	startDay := days.LocalDay(startIn, now)
	endDay := days.LocalDay(endIn, now)
	if startDay == "" {
		startDay = today
	}
	if endDay == "" {
		endDay = startDay
	}
	if endDay < startDay {
		return "", "", errors.New("end date is before start date")
	}
	if startDay != endDay {
		return startDay, endDay, nil
	}
	startHasTime := edit.StartsAt != nil && days.HasTime(startIn)
	endHasTime := edit.DueAt != nil && days.HasTime(endIn)
	if edit.StartsAt == nil && edit.DueAt == nil {
		startHasTime = days.HasTime(start)
		endHasTime = days.HasTime(end)
		startIn = start
		endIn = end
	}
	if !startHasTime && !endHasTime {
		return startDay, endDay, nil
	}
	startStamp, startOK := days.ParseStamp(startIn, now)
	if !startHasTime || !startOK {
		if current.StartsAt.Valid {
			startStamp, startOK = days.ParseStamp(current.StartsAt.String, now)
			startHasTime = startOK && days.HasTime(current.StartsAt.String)
		}
	}
	if !startHasTime || !startOK {
		return startDay, endDay, nil
	}
	start = days.CombineDayTime(startDay, startStamp.Hour(), startStamp.Minute(), now)
	end = start
	if endHasTime {
		if due, ok := days.ParseStamp(endIn, now); ok {
			end = days.CombineDayTime(endDay, due.Hour(), due.Minute(), now)
		}
	} else if edit.DueAt == nil && current.DueAt.Valid && days.HasTime(current.DueAt.String) {
		if due, ok := days.ParseStamp(current.DueAt.String, now); ok {
			end = days.CombineDayTime(endDay, due.Hour(), due.Minute(), now)
		}
	} else if stamp, ok := days.ParseStamp(start, now); ok {
		end = stamp.Add(time.Hour).Format(time.RFC3339)
	}
	if endStamp, ok := days.ParseStamp(end, now); ok {
		if startAt, ok := days.ParseStamp(start, now); ok && endStamp.Before(startAt) {
			return "", "", errors.New("end time is before start time")
		}
	}
	return start, end, nil
}

func (s *TaskService) copyDatesToChildren(ctx context.Context, parentID, start, end, stamp string) error {
	children, err := s.store.ReadQ.ListChildTasks(ctx, sql.NullString{String: parentID, Valid: true})
	if err != nil {
		return err
	}
	for _, child := range children {
		if err := s.store.WriteQ.UpdateTaskDates(ctx, sqlcdb.UpdateTaskDatesParams{
			StartsAt:  sql.NullString{String: start, Valid: true},
			DueAt:     sql.NullString{String: end, Valid: true},
			UpdatedAt: stamp,
			ID:        child.ID,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *TaskService) applyState(ctx context.Context, task sqlcdb.Task, stateID, doneID, today, stamp string) error {
	finished := sql.NullString{}
	if stateID == doneID {
		finished = sql.NullString{String: today, Valid: true}
		if task.FinishedAt.Valid && task.StateID.String == doneID {
			finished = task.FinishedAt
		}
	}
	_, err := s.store.WriteQ.UpdateTaskState(ctx, sqlcdb.UpdateTaskStateParams{
		StateID:    sql.NullString{String: stateID, Valid: true},
		FinishedAt: finished,
		UpdatedAt:  stamp,
		ID:         task.ID,
	})
	return err
}

func (s *TaskService) pullSubtasks(ctx context.Context) error {
	states, err := s.store.ReadQ.ListStates(ctx)
	if err != nil {
		return err
	}
	tasks, err := s.store.ReadQ.ListVisibleTasks(ctx)
	if err != nil {
		return err
	}
	byID := map[string]sqlcdb.Task{}
	for _, task := range tasks {
		byID[task.ID] = task
	}
	now := time.Now()
	stamp := now.UTC().Format(time.RFC3339)
	today := days.LocalToday(now)
	doneID := lastState(states).ID
	for _, task := range tasks {
		if !task.ParentTaskID.Valid {
			continue
		}
		parent, ok := byID[task.ParentTaskID.String]
		if !ok {
			continue
		}
		if stateIndex(states, task.StateID.String) < stateIndex(states, parent.StateID.String) {
			if err := s.applyState(ctx, task, parent.StateID.String, doneID, today, stamp); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *TaskService) wake() {
	select {
	case s.wakeCh <- struct{}{}:
	default:
	}
}

func (s *TaskService) changed(id string) {
	if err := store.WriteWidgetSnapshot(context.Background(), s.store.ReadQ, s.snapshotPath); err != nil {
		slog.Error("write widget snapshot", "err", err)
	}
	if app := application.Get(); app != nil {
		app.Event.Emit("tasks:updated", id)
	}
	go func() {
		if err := SyncCalendar(context.Background(), s.store, s.configPath); err != nil {
			slog.Error("sync calendar", "err", err)
		}
	}()
}

func Capture(ctx context.Context, st *store.Store, snapshotPath, rawInput string) (sqlcdb.Capture, error) {
	text, granularity := splitGranularity(rawInput)
	if text == "" {
		return sqlcdb.Capture{}, errors.New("task text is empty")
	}
	if utf8.RuneCountInString(text) > maxInputRunes {
		return sqlcdb.Capture{}, fmt.Errorf("task text exceeds %d characters", maxInputRunes)
	}
	id, err := uuid.NewV7()
	if err != nil {
		return sqlcdb.Capture{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	capture, err := st.WriteQ.InsertCapture(ctx, sqlcdb.InsertCaptureParams{
		ID:          id.String(),
		RawText:     text,
		Granularity: granularity,
		NextRunAt:   now,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	if err != nil {
		return sqlcdb.Capture{}, err
	}
	if err := store.WriteWidgetSnapshot(ctx, st.ReadQ, snapshotPath); err != nil {
		slog.Error("write widget snapshot", "err", err)
	}
	return capture, nil
}

func (s *TaskService) backupLoop(ctx context.Context) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.store.SnapshotDB(ctx, s.backupDir); err != nil {
				slog.Error("daily backup", "err", err)
			}
		}
	}
}

func stateByID(states []sqlcdb.TaskState, id string) (sqlcdb.TaskState, bool) {
	for _, state := range states {
		if state.ID == id {
			return state, true
		}
	}
	return sqlcdb.TaskState{}, false
}

func stateIndex(states []sqlcdb.TaskState, id string) int {
	for i, state := range states {
		if state.ID == id {
			return i
		}
	}
	return 0
}

func lastState(states []sqlcdb.TaskState) sqlcdb.TaskState {
	if len(states) == 0 {
		return sqlcdb.TaskState{}
	}
	return states[len(states)-1]
}
