# Task App

Local task capture for macOS and Linux. Burned some tokens to create a todo app that I actually wanted to use/actually made my life easier. 

This is a source install. The command below compiles the app, then downloads a
pinned llama.cpp runtime and the Gemma model. It needs network access, about
4 GB of free disk, and a compiler toolchain.

```bash
git clone https://github.com/<owner>/task-app.git
cd task-app
./run install
```

`./run install` installs user-local Go and Node if needed, builds the app,
installs it, downloads the runtime and model, and opens Task App.

On macOS the app is installed to `~/Applications/Task App.app`.
On Linux the binary is installed to `~/.local/bin/task-app`.

If `~/.local/bin` is not on your PATH:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

Daily use:

```bash
open "$HOME/Applications/Task App.app"
task-app add "buy coffee beans"
```

A pinned release tarball can also be installed with `./install.sh` after
`TASK_APP_SOURCE_URL` and `TASK_APP_SOURCE_SHA256` are set.

## Platforms and local AI

- macOS Apple Silicon: Metal
- macOS Intel: the app runs; this llama.cpp release has no Intel Mac binary, so capture uses the local stub parser
- Linux NVIDIA with driver 570+: CUDA, then Vulkan, then CPU
- Linux AMD or Intel graphics: Vulkan, then CPU
- Other Linux hosts: CPU

The first install contacts go.dev, nodejs.org, GitHub, Hugging Face, and npm.

## Commands

```bash
./run install    # build, install, download runtime and model, open Task App
./run dev        # live development app
./run build      # production binary / task-app.app
./run test       # generate, vet, race tests, frontend check
./run doctor     # verify the local Wails toolchain
./run status     # report runtime and model readiness
./run uninstall  # remove the installed app
./run uninstall --purge  # also delete local data, runtime, and model
```

## Data locations

macOS:

- `~/Library/Application Support/task-app/` — database, config, backups, model, runtime
- `~/Library/Caches/task-app/task-app.sock` — CLI socket

Linux:

- `~/.config/task-app/config.toml`
- `~/.local/share/task-app/`
- `$XDG_RUNTIME_DIR/task-app/task-app.sock`

Reinstalling the app does not remove these files.

## Calendar

On macOS, Task App can write parent and standalone tasks to a calendar you
choose. Subtasks do not create calendar events. Event notes are left empty.

## Widget

The default install skips the macOS widget unless it is already installed. The app works without it.

To enable the widget:

1. Join the Apple Developer Program if needed.
2. Install Xcode Command Line Tools: `xcode-select --install`
3. Create or select a Team ID.
4. Register App IDs for `local.task-app` and `local.task-app.widget`.
5. Create the app group `<TEAMID>.group.local.task-app` and enable it on both App IDs.
6. Export the signing identity and Team ID:

```bash
export TASK_APP_SIGN_IDENTITY="Apple Development: Your Name (TEAMID)"
export TASK_APP_TEAM_ID="TEAMID"
./run install
```

7. Add the Today widget from the desktop or Notification Center.

Ad-hoc local builds are not notarized. Gatekeeper may block a copied app on
another Mac.

## Linux packages

`./run install` can install these after you confirm the sudo prompt:

```bash
# Debian/Ubuntu 24.04+
sudo apt-get install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev libvulkan1 mesa-vulkan-drivers

# Fedora
sudo dnf install gcc pkg-config gtk4-devel webkitgtk6.0-devel vulkan-loader mesa-vulkan-drivers

# Arch
sudo pacman -S base-devel gtk4 webkitgtk-6.0 vulkan-icd-loader
```

## Requirements

- macOS: Xcode Command Line Tools. Go and Node 22+ are installed by `./run` if missing.
- Linux: GTK4/WebKitGTK packages above. Go and Node 22+ are installed by `./run` if missing.

## License

MIT. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
