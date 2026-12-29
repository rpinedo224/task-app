package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"task-app/internal/config"
	"task-app/internal/ipc"
	"task-app/internal/llm"
	"task-app/internal/platform"
	appruntime "task-app/internal/runtime"
	"task-app/internal/service"
	"task-app/internal/store"
	"task-app/internal/train"
)

func runCLI(args []string) int {
	if len(args) == 0 {
		return -1
	}
	switch args[0] {
	case "add":
		text := strings.TrimSpace(strings.Join(args[1:], " "))
		if text == "" {
			fmt.Fprintln(os.Stderr, "usage: task-app add <text>")
			return 1
		}
		if err := cliAdd(text); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "export-training":
		if err := cliExport(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "eval":
		if err := cliEval(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "train":
		if err := cliTrain(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "setup-runtime":
		if err := cliSetupRuntime(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "help", "-h", "--help":
		printUsage()
		return 0
	default:
		printUsage()
		return 1
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "usage:\n  task-app\n  task-app add <text>\n  task-app setup-runtime\n")
}

func cliSetupRuntime() error {
	paths, err := platform.Resolve(appName)
	if err != nil {
		return err
	}
	cfg, err := config.Load(paths.ConfigFile)
	if err != nil {
		return err
	}
	manager := &appruntime.Manager{
		DataDir:    paths.DataDir,
		RuntimeDir: paths.RuntimeDir,
		ModelsDir:  paths.ModelsDir,
		LogPath:    filepath.Join(paths.DataDir, "llama-server.log"),
		Config:     cfg.LLM,
		Emit: func(progress appruntime.Progress) {
			if progress.Message != "" {
				fmt.Fprintf(os.Stderr, "task-app: %s\n", progress.Message)
			}
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	return manager.Install(ctx)
}

func cliAdd(text string) error {
	paths, err := platform.Resolve(appName)
	if err != nil {
		return err
	}
	if resp, err := callWithRetry(paths.SocketFile, text); err == nil {
		if !resp.OK {
			return fmt.Errorf("%s", resp.Error)
		}
		return nil
	}
	if ipc.Alive(paths.SocketFile) {
		return fmt.Errorf("task-app is running but did not accept the task")
	}
	return captureDirect(paths, text)
}

func callWithRetry(socketPath, text string) (ipc.Response, error) {
	var last error
	for i := 0; i < 20; i++ {
		resp, err := ipc.Call(socketPath, ipc.Request{Op: "add", Text: text})
		if err == nil {
			return resp, nil
		}
		last = err
		time.Sleep(100 * time.Millisecond)
	}
	return ipc.Response{}, last
}

func captureDirect(paths *platform.Paths, text string) error {
	lock, err := store.LockTimeout(paths.LockFile, 2*time.Second)
	if err != nil {
		return err
	}
	defer lock.Unlock()

	st, err := store.Open(paths.DBFile)
	if err != nil {
		return err
	}
	defer st.Close()

	_, err = service.Capture(context.Background(), st, paths.SnapshotFile, text)
	if err != nil {
		return err
	}
	scriptDir := filepath.Join(paths.DataDir, "train")
	return train.Maybe(context.Background(), st, paths.DataDir, paths.TrainingDir, paths.AdapterDir, scriptDir, nil)
}

func openStore() (*platform.Paths, *store.Store, error) {
	paths, err := platform.Resolve(appName)
	if err != nil {
		return nil, nil, err
	}
	st, err := store.Open(paths.DBFile)
	if err != nil {
		return nil, nil, err
	}
	return paths, st, nil
}

func cliExport() error {
	paths, st, err := openStore()
	if err != nil {
		return err
	}
	defer st.Close()
	train, valid, err := llm.ExportTraining(context.Background(), st, paths.TrainingDir, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("wrote %d train and %d valid rows to %s\n", train, valid, paths.TrainingDir)
	return nil
}

func cliEval() error {
	paths, st, err := openStore()
	if err != nil {
		return err
	}
	st.Close()
	cfg, err := config.Load(paths.ConfigFile)
	if err != nil {
		return err
	}
	parser := llm.ParserFromConfig(cfg.LLM)
	report, err := llm.EvalFile(context.Background(), parser, filepath.Join(paths.TrainingDir, "valid.jsonl"))
	if err != nil {
		return err
	}
	fmt.Printf("verifier_pass_rate=%.3f count_match_rate=%.3f total=%d\n", report.VerifierPassRate, report.CountMatchRate, report.Total)
	return nil
}

func cliTrain() error {
	if err := cliExport(); err != nil {
		return err
	}
	paths, err := platform.Resolve(appName)
	if err != nil {
		return err
	}
	script := filepath.Join(paths.DataDir, "train", "train.sh")
	if _, err := os.Stat(script); err != nil {
		script = filepath.Join("tools", "train", "train.sh")
	}
	cmd := exec.Command(script)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
