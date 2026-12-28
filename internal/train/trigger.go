package train

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"task-app/internal/llm"
	"task-app/internal/store"
)

const (
	firstCaptureThreshold = 300
	taskRetrainEvery      = 150
)

type State struct {
	TrainedCaptures int64 `json:"trained_captures"`
	TrainedTasks    int64 `json:"trained_tasks"`
}

type Runner func(trainingDir, adapterDir, scriptDir string) error

var runMu sync.Mutex

func Due(captures, tasks int64, state State) bool {
	if captures < firstCaptureThreshold {
		return false
	}
	if state.TrainedCaptures == 0 {
		return true
	}
	return tasks >= state.TrainedTasks+taskRetrainEvery
}

func Supported() bool {
	return runtime.GOOS == "darwin" && runtime.GOARCH == "arm64"
}

func Maybe(ctx context.Context, st *store.Store, dataDir, trainingDir, adapterDir, scriptDir string, run Runner) error {
	if !Supported() {
		return nil
	}
	if !runMu.TryLock() {
		return nil
	}
	defer runMu.Unlock()

	captures, err := st.ReadQ.CountCaptures(ctx)
	if err != nil {
		return err
	}
	tasks, err := st.ReadQ.CountTasks(ctx)
	if err != nil {
		return err
	}
	state, err := LoadState(filepath.Join(dataDir, "train-state.json"))
	if err != nil {
		return err
	}
	if !Due(captures, tasks, state) {
		return nil
	}
	trainRows, validRows, err := llm.ExportTraining(ctx, st, trainingDir, time.Now())
	if err != nil {
		return err
	}
	if trainRows+validRows == 0 || run == nil {
		return nil
	}
	if err := run(trainingDir, adapterDir, scriptDir); err != nil {
		return err
	}
	return SaveState(filepath.Join(dataDir, "train-state.json"), State{
		TrainedCaptures: captures,
		TrainedTasks:    tasks,
	})
}

func LoadState(path string) (State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return State{}, nil
		}
		return State{}, err
	}
	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return State{}, err
	}
	return state, nil
}

func SaveState(path string, state State) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}
