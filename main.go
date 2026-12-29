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
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"task-app/internal/config"
	"task-app/internal/ipc"
	"task-app/internal/llm"
	"task-app/internal/platform"
	appruntime "task-app/internal/runtime"
	"task-app/internal/service"
	"task-app/internal/store"
	"task-app/internal/train"
)

const (
	appName             = "task-app"
	displayName         = "Task App"
	mainWindowWidth     = 954
	mainWindowHeight    = 535
	mainWindowMinWidth  = 760
	mainWindowMinHeight = 480
	panelWidth          = 320
	captureWindowWidth  = 460
	captureWindowHeight = 156
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/tray-icon.png
var trayIcon []byte

//go:embed tools/train/train.sh tools/train/requirements.txt
var trainFS embed.FS

func init() {
	application.RegisterEvent[string]("tasks:updated")
	application.RegisterEvent[appruntime.Progress]("runtime:progress")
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

	parser := llm.NewSwitchParser(llm.StubParser{})
	if !cfg.LLM.Enabled {
		parser.Set(llm.StubParser{})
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
	svc.AttachRuntime(&appruntime.Manager{
		DataDir:    paths.DataDir,
		RuntimeDir: paths.RuntimeDir,
		ModelsDir:  paths.ModelsDir,
		LogPath:    filepath.Join(paths.DataDir, "llama-server.log"),
		Config:     cfg.LLM,
		Parser:     parser,
		Emit: func(progress appruntime.Progress) {
			if app := application.Get(); app != nil {
				app.Event.Emit("runtime:progress", progress)
			}
		},
	})
	var mainWindow *application.WebviewWindow
	var captureWindow *application.WebviewWindow
	var captureMu sync.Mutex
	var captureOnly atomic.Bool
	var captureReady atomic.Bool
	var capturePending atomic.Bool
	var uiReady atomic.Bool
	var startOnce sync.Once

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
				showApp(mainWindow, &captureWindow, &captureMu, &captureOnly)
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
		Hidden:           true,
		BackgroundColour: application.NewRGB(10, 10, 10),
	})
	hideOnClose(mainWindow)
	mainWindow.Hide()

	ensureCapture := func() *application.WebviewWindow {
		captureMu.Lock()
		defer captureMu.Unlock()
		if captureWindow != nil {
			return captureWindow
		}
		window := app.Window.NewWithOptions(application.WebviewWindowOptions{
			Name:             "capture",
			Title:            "Quick capture",
			Width:            captureWindowWidth,
			Height:           captureWindowHeight,
			MinWidth:         captureWindowWidth,
			MinHeight:        captureWindowHeight,
			MaxWidth:         captureWindowWidth,
			MaxHeight:        168,
			URL:              "/#/capture",
			Hidden:           true,
			AlwaysOnTop:      true,
			DisableResize:    true,
			BackgroundColour: application.NewRGB(10, 10, 10),
			Mac: application.MacWindow{
				TitleBar: application.MacTitleBar{
					AppearsTransparent: true,
					HideTitle:          true,
					FullSizeContent:    true,
				},
			},
		})
		window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			window.Hide()
			e.Cancel()
		})
		window.RegisterHook(events.Common.WindowShow, func(_ *application.WindowEvent) {
			if !captureOnly.Load() {
				window.Hide()
				return
			}
			window.Focus()
			window.ExecJS(`document.querySelector("textarea")?.focus()`)
		})
		window.OnWindowEvent(events.Common.WindowRuntimeReady, func(_ *application.WindowEvent) {
			captureReady.Store(true)
			if capturePending.Swap(false) && captureOnly.Load() {
				showWindow(window)
			}
		})
		captureWindow = window
		return captureWindow
	}
	svc.SetShowMain(func() {
		application.InvokeAsync(func() {
			showApp(mainWindow, &captureWindow, &captureMu, &captureOnly)
		})
	})

	app.Event.OnApplicationEvent(events.Common.ApplicationLaunchedWithUrl, func(event *application.ApplicationEvent) {
		url := ""
		if event != nil && event.Context() != nil {
			url = event.Context().URL()
		}
		if !isCaptureURL(url) {
			return
		}
		if !uiReady.Load() {
			showCaptureOnly(mainWindow, ensureCapture, &captureOnly, &captureReady, &capturePending)
			return
		}
		showApp(mainWindow, &captureWindow, &captureMu, &captureOnly)
	})
	startWhenReady := func() {
		startOnce.Do(func() {
			go func() {
				time.Sleep(800 * time.Millisecond)
				application.InvokeAsync(func() {
					if captureOnly.Load() {
						showCaptureOnly(mainWindow, ensureCapture, &captureOnly, &captureReady, &capturePending)
					} else {
						showApp(mainWindow, &captureWindow, &captureMu, &captureOnly)
					}
					uiReady.Store(true)
				})
			}()
		})
	}
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(_ *application.ApplicationEvent) {
		ensureCapture()
		startWhenReady()
	})
	app.Event.OnApplicationEvent(events.Mac.ApplicationDidFinishLaunching, func(_ *application.ApplicationEvent) {
		ensureCapture()
		startWhenReady()
	})
	app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(_ *application.ApplicationEvent) {
		if captureOnly.Load() {
			showCaptureOnly(mainWindow, ensureCapture, &captureOnly, &captureReady, &capturePending)
		} else {
			showApp(mainWindow, &captureWindow, &captureMu, &captureOnly)
		}
		application.InvokeAsync(func() {
			if captureOnly.Load() {
				if mainWindow != nil {
					mainWindow.Hide()
				}
				return
			}
			closeCapture(&captureWindow, &captureMu)
		})
	})

	tray := app.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetTemplateIcon(trayIcon)
	tray.SetTooltip(displayName)
	menu := app.NewMenu()
	menu.Add("Show").OnClick(func(_ *application.Context) {
		showApp(mainWindow, &captureWindow, &captureMu, &captureOnly)
	})
	menu.Add("Quit").OnClick(func(_ *application.Context) { app.Quit() })
	tray.SetMenu(menu)
	tray.OnClick(func() {
		showApp(mainWindow, &captureWindow, &captureMu, &captureOnly)
	})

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
			showApp(mainWindow, &captureWindow, &captureMu, &captureOnly)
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

func showApp(mainWindow *application.WebviewWindow, captureWindow **application.WebviewWindow, captureMu *sync.Mutex, captureOnly *atomic.Bool) {
	captureOnly.Store(false)
	closeCapture(captureWindow, captureMu)
	showWindow(mainWindow)
}

func showCaptureOnly(mainWindow *application.WebviewWindow, ensureCapture func() *application.WebviewWindow, captureOnly *atomic.Bool, captureReady *atomic.Bool, capturePending *atomic.Bool) {
	captureOnly.Store(true)
	if mainWindow != nil {
		mainWindow.Hide()
	}
	window := ensureCapture()
	if captureReady.Load() {
		showWindow(window)
		return
	}
	capturePending.Store(true)
	go func() {
		time.Sleep(450 * time.Millisecond)
		application.InvokeAsync(func() {
			if capturePending.Swap(false) && captureOnly.Load() {
				captureReady.Store(true)
				showWindow(window)
			}
		})
	}()
}

func closeCapture(captureWindow **application.WebviewWindow, captureMu *sync.Mutex) {
	captureMu.Lock()
	window := *captureWindow
	captureMu.Unlock()
	if window != nil {
		window.Hide()
	}
}

func isCaptureURL(raw string) bool {
	return strings.Contains(strings.ToLower(raw), "taskapp://capture")
}

func widgetOpensCapture(coldStart bool) bool {
	return coldStart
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
