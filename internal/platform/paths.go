package platform

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
)

const (
	dirPerm  = 0o700
	filePerm = 0o600
	maxSock  = 103
)

type Paths struct {
	ConfigFile   string
	DataDir      string
	DBFile       string
	BackupDir    string
	LockFile     string
	KeyFile      string
	SnapshotFile string
	SocketFile   string
	TrainingDir  string
	AdapterDir   string
	ModelsDir    string
	RuntimeDir   string
}

func Resolve(appName string) (*Paths, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	var dataDir, runtimeDir, configDir string
	if runtime.GOOS == "darwin" {
		dataDir = filepath.Join(home, "Library", "Application Support", appName)
		configDir = dataDir
		runtimeDir = filepath.Join(home, "Library", "Caches", appName)
	} else {
		configHome := os.Getenv("XDG_CONFIG_HOME")
		if configHome == "" {
			configHome = filepath.Join(home, ".config")
		}
		if cfgDir != "" {
			configHome = cfgDir
		}
		configDir = filepath.Join(configHome, appName)

		dataHome := os.Getenv("XDG_DATA_HOME")
		if dataHome == "" {
			dataHome = filepath.Join(home, ".local", "share")
		}
		dataDir = filepath.Join(dataHome, appName)

		runtimeDir = os.Getenv("XDG_RUNTIME_DIR")
		if runtimeDir == "" {
			runtimeDir = filepath.Join(os.TempDir(), appName+"-"+currentUser())
		} else {
			runtimeDir = filepath.Join(runtimeDir, appName)
		}
	}

	backupDir := filepath.Join(dataDir, "backups")
	trainingDir := filepath.Join(dataDir, "training")
	adapterDir := filepath.Join(dataDir, "adapters")
	modelsDir := filepath.Join(dataDir, "models")
	runtimeHome := filepath.Join(dataDir, "runtime")
	for _, dir := range []string{configDir, dataDir, backupDir, runtimeDir, trainingDir, adapterDir, modelsDir, runtimeHome} {
		if err := os.MkdirAll(dir, dirPerm); err != nil {
			return nil, err
		}
		if err := os.Chmod(dir, dirPerm); err != nil {
			return nil, err
		}
	}

	socketFile := filepath.Join(runtimeDir, appName+".sock")
	if err := checkSocketPath(socketFile); err != nil {
		return nil, err
	}

	return &Paths{
		ConfigFile:   filepath.Join(configDir, "config.toml"),
		DataDir:      dataDir,
		DBFile:       filepath.Join(dataDir, appName+".db"),
		BackupDir:    backupDir,
		LockFile:     filepath.Join(dataDir, appName+".lock"),
		KeyFile:      filepath.Join(dataDir, "instance.key"),
		SnapshotFile: filepath.Join(dataDir, "widget-snapshot.json"),
		SocketFile:   socketFile,
		TrainingDir:  trainingDir,
		AdapterDir:   adapterDir,
		ModelsDir:    modelsDir,
		RuntimeDir:   runtimeHome,
	}, nil
}

func RepairFile(path string) error {
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return os.Chmod(path, filePerm)
}

func currentUser() string {
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	if usr, err := user.Current(); err == nil && usr.Username != "" {
		return usr.Username
	}
	return "user"
}

func checkSocketPath(path string) error {
	limit := maxSock
	if runtime.GOOS == "linux" {
		limit = 107
	}
	if len(path) > limit {
		return fmt.Errorf("unix socket path exceeds %d bytes: %s", limit, path)
	}
	return nil
}
