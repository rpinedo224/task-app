package llm

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"task-app/internal/days"
	"task-app/internal/store"
	"task-app/internal/store/sqlcdb"
)

const (
	parseTimeout = 150 * time.Second
	maxRetries   = 5
	tickEvery    = 15 * time.Second
)

type Worker struct {
	store        *store.Store
	engine       *Engine
	wakeCh       <-chan struct{}
	snapshotPath string
	notify       func(taskID string)
}

func NewWorker(st *store.Store, parser Parser, wakeCh <-chan struct{}, snapshotPath string, notify func(string)) *Worker {
	return &Worker{
		store:        st,
		engine:       NewEngine(parser),
		wakeCh:       wakeCh,
		snapshotPath: snapshotPath,
		notify:       notify,
	}
}

func (w *Worker) Run(ctx context.Context) {
	if err := w.reclaim(ctx); err != nil {
		slog.Error("reclaim stale captures", "err", err)
	}
	w.drain(ctx)

	ticker := time.NewTicker(tickEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-w.wakeCh:
			w.drain(ctx)
		case <-ticker.C:
			w.drain(ctx)
		}
	}
}

func (w *Worker) drain(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		if !w.processOne(ctx) {
			return
		}
	}
}

func (w *Worker) processOne(ctx context.Context) bool {
	now := time.Now().UTC().Format(time.RFC3339)
	capture, err := w.store.WriteQ.ClaimNextPendingCapture(ctx, sqlcdb.ClaimNextPendingCaptureParams{
		UpdatedAt: now,
		NextRunAt: now,
	})
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			slog.Error("claim pending capture", "err", err)
		}
		return false
	}

	parseCtx, cancel := context.WithTimeout(ctx, parseTimeout)
	parsed, err := w.engine.ParseCapture(parseCtx, ParseRequest{
		Raw:               capture.RawText,
		Granularity:       capture.Granularity,
		AllowedCategories: []string{"Inbox"},
	})
	cancel()
	finished := time.Now().UTC().Format(time.RFC3339)
	if err != nil {
		parsed.Fallback = err.Error()
		w.logParse(capture, parsed, finished)
		w.fail(ctx, capture, err, finished)
		return true
	}
	if err := w.commit(ctx, capture, parsed, finished); err != nil {
		slog.Error("commit capture", "id", capture.ID, "err", err)
		w.fail(ctx, capture, err, finished)
		return true
	}
	w.logParse(capture, parsed, finished)
	w.afterWrite(ctx, capture.ID)
	return true
}

func (w *Worker) logParse(capture sqlcdb.Capture, parsed ParseResult, finished string) {
	path := filepath.Join(filepath.Dir(w.snapshotPath), "parse-log.jsonl")
	row := map[string]any{
		"at":          finished,
		"capture_id":  capture.ID,
		"raw":         capture.RawText,
		"granularity": capture.Granularity,
		"fallback":    parsed.Fallback,
		"model_json":  parsed.ModelJSON,
		"tasks":       parsed.Tasks,
	}
	data, err := json.Marshal(row)
	if err != nil {
		slog.Error("encode parse log", "err", err)
		return
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		slog.Error("open parse log", "err", err)
		return
	}
	defer file.Close()
	if _, err := file.Write(append(data, '\n')); err != nil {
		slog.Error("write parse log", "err", err)
	}
	slog.Info("parsed capture", "id", capture.ID, "tasks", len(parsed.Tasks), "fallback", parsed.Fallback)
}

func (w *Worker) commit(ctx context.Context, capture sqlcdb.Capture, parsed ParseResult, now string) error {
	return w.store.WithWriteTx(ctx, func(q *sqlcdb.Queries) error {
		for i, item := range parsed.Tasks {
			parent, err := insertExtracted(ctx, q, capture, item, sql.NullString{}, int64(i), now)
			if err != nil {
				return err
			}
			for j, child := range item.Subtasks {
				if _, err := insertExtracted(ctx, q, capture, child, sql.NullString{String: parent.ID, Valid: true}, int64(j), now); err != nil {
					return err
				}
			}
		}
		return q.CompleteCapture(ctx, sqlcdb.CompleteCaptureParams{
			AiError:         sql.NullString{String: parsed.Fallback, Valid: parsed.Fallback != ""},
			ModelOutputJson: sql.NullString{String: parsed.RawJSON, Valid: parsed.RawJSON != ""},
			UpdatedAt:       now,
			ID:              capture.ID,
		})
	})
}

func insertExtracted(ctx context.Context, q *sqlcdb.Queries, capture sqlcdb.Capture, item ParsedTask, parent sql.NullString, order int64, now string) (sqlcdb.Task, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return sqlcdb.Task{}, err
	}
	nowTime := time.Now()
	start := llmStamp(item.StartsAt, item.DueAt, item.TimePhrase, item.SourceQuote, item.Title, nowTime)
	due := start
	if item.DueAt != nil && *item.DueAt != "" {
		due = *item.DueAt
	}
	if parent.Valid {
		parentTask, err := q.GetTask(ctx, parent.String)
		if err != nil {
			return sqlcdb.Task{}, err
		}
		if parentTask.StartsAt.Valid && parentTask.StartsAt.String != "" {
			start = parentTask.StartsAt.String
		}
		if parentTask.DueAt.Valid && parentTask.DueAt.String != "" {
			due = parentTask.DueAt.String
		}
	}
	first, err := q.GetFirstState(ctx)
	if err != nil {
		return sqlcdb.Task{}, err
	}
	return q.InsertExtractedTask(ctx, sqlcdb.InsertExtractedTaskParams{
		ID:           id.String(),
		CaptureID:    sql.NullString{String: capture.ID, Valid: true},
		ParentTaskID: parent,
		SortOrder:    order,
		RawInput:     capture.RawText,
		Title:        item.Title,
		Category:     item.Category,
		Priority:     item.Priority,
		DueAt:        sql.NullString{String: due, Valid: true},
		SourceQuote:  item.SourceQuote,
		TimePhrase:   item.TimePhrase,
		StateID:      sql.NullString{String: first.ID, Valid: true},
		Description:  capture.RawText,
		StartsAt:     sql.NullString{String: start, Valid: true},
		NextRunAt:    now,
		CreatedAt:    now,
		UpdatedAt:    now,
	})
}

func (w *Worker) fail(ctx context.Context, capture sqlcdb.Capture, cause error, now string) {
	status := "pending"
	next := time.Now().UTC().Add(backoff(capture.RetryCount)).Format(time.RFC3339)
	if capture.RetryCount+1 >= maxRetries {
		status = "failed"
		next = now
	}
	if err := w.store.WriteQ.FailCapture(ctx, sqlcdb.FailCaptureParams{
		AiStatus:  status,
		AiError:   sql.NullString{String: cause.Error(), Valid: true},
		NextRunAt: next,
		UpdatedAt: now,
		ID:        capture.ID,
	}); err != nil {
		slog.Error("fail capture", "id", capture.ID, "err", err)
		return
	}
	w.afterWrite(ctx, capture.ID)
}

func (w *Worker) reclaim(ctx context.Context) error {
	now := time.Now().UTC()
	stale := now.Add(-parseTimeout).Format(time.RFC3339)
	return w.store.WriteQ.ReclaimStaleCaptures(ctx, sqlcdb.ReclaimStaleCapturesParams{
		UpdatedAt:   now.Format(time.RFC3339),
		UpdatedAt_2: stale,
	})
}

func (w *Worker) afterWrite(ctx context.Context, id string) {
	if err := store.WriteWidgetSnapshot(ctx, w.store.ReadQ, w.snapshotPath); err != nil {
		slog.Error("write widget snapshot", "err", err)
	}
	if w.notify != nil {
		w.notify(id)
	}
}

func llmStamp(starts, due *string, phrase, quote, title string, now time.Time) string {
	if starts != nil && *starts != "" {
		return *starts
	}
	if due != nil && *due != "" {
		return *due
	}
	source := phrase
	if strings.TrimSpace(source) == "" {
		source = quote
	}
	if strings.TrimSpace(source) == "" {
		source = title
	}
	span := ResolveTextDays(source, now, true)
	if span.Start == span.End {
		if clock, ok := ResolveClockSpan(source); ok {
			return days.CombineDayTime(span.Start, clock.StartHour, clock.StartMin, now)
		}
	}
	return span.Start
}

func backoff(retry int64) time.Duration {
	d := time.Second << retry
	if d > time.Minute {
		return time.Minute
	}
	if d < time.Second {
		return time.Second
	}
	return d
}
