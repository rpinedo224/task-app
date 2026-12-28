# task-app

Local task capture for macOS and Linux. One command installs and opens the app:

```bash
./run install
```

`./run install` installs Go and the pinned CLIs if needed, builds the production app, puts it in `~/Applications` on macOS, links `task-app` into `~/.local/bin`, and launches it.

After that, daily use is:

```bash
open ~/Applications/task-app.app
task-app add "buy coffee beans"
```

If `~/.local/bin` is not on your PATH:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

## Commands

```bash
./run install    # build, install, and open task-app
./run            # live development app
./run build      # production binary / task-app.app
./run test       # generate, vet, race tests, frontend check
./run doctor     # verify the local Wails toolchain
./run status     # report llama-server, GGUF, and endpoint readiness
./run llm-serve  # start llama-server with the local Gemma GGUF
```

Local ingest uses `llama-server` on `http://127.0.0.1:8080` with model alias `gemma-4-E2B-it-qat`. Opening the app starts the server from the local GGUF in the models directory, currently `gemma-4-E2B-it-qat-UD-Q4_K_XL.gguf` from `unsloth/gemma-4-E2B-it-qat-GGUF`. Until that file is present, capture stays on the deterministic stub parser.
```

## Data locations

macOS:

- `~/Library/Application Support/task-app/` — database, config, backups, widget snapshot
- `~/Library/Caches/task-app/task-app.sock` — CLI socket

Linux:

- `~/.config/task-app/config.toml`
- `~/.local/share/task-app/`
- `$XDG_RUNTIME_DIR/task-app/task-app.sock`

Reinstalling the app does not remove these files.

## Linux packages

Install these before the first `./run install`:

```bash
# Debian/Ubuntu 24.04+
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev

# Fedora
sudo dnf install gcc pkg-config gtk4-devel webkitgtk6.0-devel

# Arch
sudo pacman -S base-devel gtk4 webkitgtk-6.0
```

Older distros that only ship WebKit2GTK 4.1 can build with `-tags gtk3`.

## Requirements

- macOS: Xcode Command Line Tools, Node 22+
- Linux: Go is installed by `./run`; GTK4/WebKitGTK packages above; Node 22+
