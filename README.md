# Death Must Die Save Editor

[На русском языке](doc/README_RU.md)

A standalone, self-hosted save editor for Death Must Die. Inspect and modify your game saves in a browser, then download a repacked `.sav` file to use in the game.

**Live demo:** [dmd.quo.ru.net](https://dmd.quo.ru.net) (may be unavailable from time to time).

## Features

- Drag and drop a `.sav` file or select it manually.
- **Raw** — inspect formatted JSON, explore nested JSON sections and search their contents.
- **Visual** — edit gold, progression, item rarity, tier and affixes; browse equipment by character.
- Save your changes in SQLite and resume editing using a session link.
- Download the modified save in the original game format.
- View aggregate usage statistics at `/status`.

The Go executable contains the Vue frontend and SQLite driver. A web browser is all you need to use the packaged application.

## Download and run

Download the archive for your operating system from [GitHub Releases](https://github.com/nquo/dmd-save-repacker/releases).

| Platform | Architecture |
|---|---|
| macOS | Apple Silicon (ARM64) or Intel (x86-64) |
| Windows | x86-64 |
| Linux (including Debian) | x86-64 |

Extract the archive, open a terminal in the extracted directory and run the executable.

**macOS / Linux**

```sh
./dmd-editor
```

**Windows (PowerShell)**

```powershell
.\dmd-editor.exe
```

Open [http://localhost:8080](http://localhost:8080) in your browser. The default port is **8080**.

To use a different port, pass the `--port` option.

```sh
./dmd-editor --port 8081
```

```powershell
.\dmd-editor.exe --port 8081
```

The editor listens on the local machine by default. Press Ctrl+C in the terminal to stop the server.

## Where are the save files?

| OS | Save file location |
|---|---|
| macOS | `~/Library/Application Support/com.Realm-Archive.Death-Must-Die/Saves/Slot_0.sav` |
| Windows | `%USERPROFILE%\AppData\LocalLow\Realm Archive\Death Must Die\Saves\Slot_0.sav` |

## How to edit a save

1. Back up your original `.sav` file.
2. Open the editor and upload your save.
3. Use the Raw tab to inspect the JSON or the Visual tab to modify game data.
4. Click **Save changes** to persist your changes, or **Download .sav** to save and download the edited file.
5. Close the game and replace the original save file with the downloaded file.

For known item properties, see the [affix code reference](doc/Affixes.md).

## Run in Docker

Clone this repository and run the following command from its root directory with Docker Compose installed.

```sh
docker compose up --build -d
```

Open [http://localhost:8080](http://localhost:8080). The Docker volume preserves the SQLite database across container restarts and recreation.

To stop the service:

```sh
docker compose down
```

### Apple Container

On a supported macOS system with [Apple Container](https://github.com/apple/container) installed, run the following commands from the repository root.

```sh
container system start
mkdir -p data
container build -t dmd-save-editor .
container run -d --name dmd-save-editor -p 8080:8080 -v "$PWD/data:/data" dmd-save-editor
```

## Configuration and data

| Setting | Default |
|---|---|
| `--port` / `PORT` | `8080` |
| `--host` / `HOST` | `127.0.0.1` (standalone), `0.0.0.0` (container) |
| `DB_PATH` | `data/sessions.db` relative to the working directory (standalone), `/data/sessions.db` (container) |
| `SESSION_TTL` | `168h` (7 days after the last saved change) |

Each session stores the original save and edited JSON locally in SQLite. Keep the session link to return to it. Anyone with that link can access the session.

Expired sessions are cleaned up automatically. The public `/status` page shows aggregate usage counts without collecting IP addresses or geographical data.

## Legacy Rust CLI

The original version of this project was a small Rust command-line utility for unpacking `.sav` files to JSON and packing them back. It remains available in the repository.

- [Rust CLI documentation](doc/README_CLI.md)
- [Rust CLI documentation in Russian](doc/README_CLI_RU.md)

## Feedback

Report bugs or suggest improvements in [GitHub Issues](https://github.com/nquo/dmd-save-repacker/issues).
