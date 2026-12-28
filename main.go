package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"task-app/internal/config"
	"task-app/internal/ipc"
	"task-app/internal/llm"
	"task-app/internal/platform"
	"task-app/internal/service"
	"task-app/internal/store"
	"task-app/internal/train"
)

const (
	appName             = "task-app"
	displayName         = "Task App"
	mainWindowWidth     = 880
	mainWindowHeight    = 680
	mainWindowMinWidth  = 760
	mainWindowMinHeight = 480
	panelWidth          = 320
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/tray-icon.png
var trayIcon []byte

//go:embed tools/train/train.sh tools/train/requirements.txt
var trainFS embed.FS

func init() {
	application.RegisterEvent[string]("tasks:updated")
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))
}

func main() {
	if code := runCLI(os.Args[1:]); code >= 0 {
		os.Exit(code)
	}
	if err := runGUI(); err != nil {
		log.Fatal(err)
	}
}

func runGUI() error {
	paths, err := platform.Resolve(appName)
	if err != nil {
		return err
	}
	cfg, err := config.Load(paths.ConfigFile)
	if err != nil {
		return err
	}
	if err := llm.ValidateLoopbackEndpoint(cfg.LLM.Endpoint, cfg.LLM.AllowRemote); err != nil {
		return err
	}

	lock, err := store.LockTimeout(paths.LockFile, 3*time.Second)
	if err != nil {
		return fmt.Errorf("another task-app instance is using the database: %w", err)
	}
	defer lock.Unlock()

	st, err := store.Open(paths.DBFile)
	if err != nil {
		return err
	}

	key, err := platform.LoadOrCreateKey(paths.KeyFile)
	if err != nil {
		_ = st.Close()
		return err
	}

	parser := llm.ParserFromConfig(cfg.LLM)
	if cfg.LLM.Enabled {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), llm.WarmupTimeout+llm.ChatTimeout)
			defer cancel()
			if err := llm.EnsureReady(ctx, cfg.LLM, paths.ModelsDir, filepath.Join(paths.DataDir, "llama-server.log")); err != nil {
				slog.Error("llm startup", "err", err)
			}
		}()
	}
	scriptDir := filepath.Join(paths.DataDir, "train")
	if err := extractTrainScripts(scriptDir); err != nil {
		_ = st.Close()
		return err
	}
	if err := store.WriteWidgetSnapshot(context.Background(), st.ReadQ, paths.SnapshotFile); err != nil {
		slog.Error("write widget snapshot", "err", err)
	}
	svc := service.NewTaskService(st, parser, paths.SnapshotFile, paths.BackupDir, paths.ConfigFile, func() {
		go func() {
			if err := train.Maybe(context.Background(), st, paths.DataDir, paths.TrainingDir, paths.AdapterDir, scriptDir, runTrainScript); err != nil {
				slog.Error("auto train", "err", err)
			}
		}()
	})

	var mainWindow *application.WebviewWindow

	app := application.New(application.Options{
		Name:        displayName,
		Description: "Local task capture",
		Services: []application.Service{
			application.NewService(svc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:      "local.task-app",
			EncryptionKey: key,
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				handleLaunchArgs(data.Args, mainWindow)
			},
		},
	})

	mainWindow = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            displayName,
		Width:            mainWindowWidth,
		Height:           mainWindowHeight,
		MinWidth:         mainWindowMinWidth,
		MinHeight:        mainWindowMinHeight,
		URL:              "/",
		BackgroundColour: application.NewRGB(10, 10, 10),
	})
	hideOnClose(mainWindow)

	app.Event.OnApplicationEvent(events.Common.ApplicationLaunchedWithUrl, func(_ *application.ApplicationEvent) {
		showMain(mainWindow)
	})
	app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(_ *application.ApplicationEvent) {
		showMain(mainWindow)
	})

	tray := app.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetTemplateIcon(trayIcon)
	tray.SetTooltip(displayName)
	menu := app.NewMenu()
	menu.Add("Show").OnClick(func(_ *application.Context) { showMain(mainWindow) })
	menu.Add("Quit").OnClick(func(_ *application.Context) { app.Quit() })
	tray.SetMenu(menu)
	tray.OnClick(func() { showMain(mainWindow) })

	server, err := ipc.Listen(paths.SocketFile, func(req ipc.Request) ipc.Response {
		if req.Op != "add" {
			return ipc.Response{OK: false, Error: "unknown op"}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		capture, err := svc.Capture(ctx, req.Text)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		application.InvokeAsync(func() {
			showMain(mainWindow)
		})
		return ipc.Response{OK: true, ID: capture.ID}
	})
	if err != nil {
		_ = st.Close()
		return err
	}

	app.OnShutdown(func() {
		_ = server.Close()
		tray.Destroy()
	})

	slog.Info("task-app started", "db", paths.DBFile)
	if err := app.Run(); err != nil {
		_ = server.Close()
		return err
	}
	return nil
}

func hideOnClose(window *application.WebviewWindow) {
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		window.Hide()
		e.Cancel()
	})
}

func showWindow(window *application.WebviewWindow) {
	if window == nil {
		return
	}
	window.Show()
	window.Focus()
}

func showMain(mainWindow *application.WebviewWindow) {
	showWindow(mainWindow)
}

func handleLaunchArgs(_ []string, mainWindow *application.WebviewWindow) {
	showMain(mainWindow)
}

func extractTrainScripts(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for _, name := range []string{"train.sh", "requirements.txt"} {
		data, err := trainFS.ReadFile("tools/train/" + name)
		if err != nil {
			return err
		}
		path := filepath.Join(dir, name)
		mode := os.FileMode(0o600)
		if name == "train.sh" {
			mode = 0o700
		}
		if err := os.WriteFile(path, data, mode); err != nil {
			return err
		}
	}
	return nil
}

func runTrainScript(_, _, scriptDir string) error {
	cmd := exec.Command(filepath.Join(scriptDir, "train.sh"))
	cmd.Dir = scriptDir
	return cmd.Run()
}

