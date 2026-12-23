# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

### Full build
```shell
make clean dependencies build
```

### Development (hot-reload)
```shell
# Terminal 1 — backend (serves API on :8080, proxied by Vite)
SUBSD_SUBSONIC_HOST=<url> SUBSD_SUBSONIC_USER=<user> SUBSD_SUBSONIC_PASS=<pass> make dev-server

# Terminal 2 — frontend dev server
make dev-web
```

### Build targets
```shell
make build                 # web UI + Go binary → bin/subsd-<os>-<arch>
make build-web             # React → web/dist/ (embedded into binary)
make dependencies          # go mod download + pnpm install --frozen-lockfile
```

### Tests
```shell
make test                  # go test -race -shuffle on -v ./... + vitest run
make test-coverage         # both suites with coverage, Go report in coverage/

# single Go test
go test -run TestFoo ./internal/server/
```

### Lint / format
```shell
make checkstyle            # golangci-lint + eslint + stylelint + i18n check
make checkstyle-fix        # auto-fix all of the above + prettier + i18n-sync
make checkstyle-server     # golangci-lint run (builds web/dist/ first, the binary embeds it)
make checkstyle-web        # pnpm run checkstyle
```

### Proto regeneration
```shell
nix-shell -p protobuf protoc-gen-go protoc-gen-go-grpc --run \
  "protoc --go_out=. --go-grpc_out=. proto/satellite.proto"
# then copy generated files from the nested import path back to internal/satellitepb/
```

## Architecture

### Overview
subsd is a music player daemon for Subsonic-compatible servers (Navidrome, etc.). Audio never reaches the browser — it plays on the machine running subsd or on registered satellite processes connected via gRPC. The web UI is a pure remote control.

### Backend (`cmd/subsd/`, `internal/`)

**Entry point:** `cmd/subsd/main.go` — wires all subsystems together using `urfave/cli/v3`. All flag names are `flag*` constants; all env var names are `env*` constants. The remote CLI (`subsd remote`) lives in `cmd/subsd/remote.go`.

**Key packages:**
- `internal/server/` — chi HTTP router, WebSocket hub, all `/api/v1/` handlers, cover-art proxy, library TTL cache. `SubsonicClient` and `PlayerController` are interfaces, enabling test fakes.
- `internal/player/` — owns the playback queue and routes commands to the active `PlaybackBackend`. Two backends: local `mpvBackend` (talks to mpv over IPC) and `satelliteBackend` (forwards via gRPC). Backend is swapped via `Player.SetBackend()` when the active satellite changes.
- `internal/mpv/` — low-level mpv IPC client (Unix socket, JSON protocol).
- `internal/subsonic/` — Subsonic API client.
- `internal/satellite/` — `Satellite` interface, `Registry` (tracks connected satellites, fires `OnActiveDisconnect`), `InProcess` (local passthrough), `RemoteHandler` (gRPC stream handler for remote satellites).
- `internal/satellitepb/` — generated protobuf/gRPC code from `proto/satellite.proto`.
- `internal/cache/` — generic TTL cache used for library metadata and cover art.
- `internal/persistence/` — state file for queue/position persistence across restarts.
- `internal/server/satellitecontroller.go` — `SatelliteController` bridges the satellite registry and the player backend; `SyncBackend()` is called whenever the active satellite changes.

**Operating modes** (`server.Mode`): `full` (API + embedded frontend), `daemon` (API only), `frontend` (static files only), `satellite` (no HTTP server, dials daemon as remote playback device).

**API versioning:** All endpoints are under `/api/v1/`. WebSocket at `/ws`. Cover art at `/api/v1/coverart/{id}?size=N`.

**WebSocket:** Player state is broadcast to all connected clients on every change. Messages are `{"v":1, ...player.State}`. The frontend reconnects automatically.

### Frontend (`frontend/src/`)

**Tech stack:** React 19 + TypeScript, Vite, Tailwind CSS v4, lucide-react icons, sonner toasts, react-i18next, @dnd-kit (queue reordering), @base-ui/react (dialog/slider primitives), vitest + @testing-library/react.

**Key files:**
- `App.tsx` — root component; owns layout switching (desktop 4-column vs. mobile 6-tab)
- `hooks/usePlayer.ts` — player state + controls; makes API calls and receives WS updates
- `hooks/useLibrary.ts` — all browse state (artists, albums, songs, playlists, selections)
- `hooks/useWebSocket.ts` — WebSocket connection management
- `api.ts` — `apiFetch()` wrapper (adds credentials, fires `subsd:authfailure` event on 401)
- `config.ts` — resolves API base URL (supports separate daemon URL in frontend-only mode)
- `types.ts` — shared TypeScript types
- `locales/en.json` — all i18n strings (single language; run `pnpm run i18n-sync` after editing)

**UI layout:**
- Desktop: 4 permanent columns — Artists | Albums | Tracks | Queue. Playlists toggle inside Queue panel header.
- Mobile: 6 tabs — Artists | Albums | Tracks | Queue | Search | Playlists. Search is a Dialog on desktop (keyboard shortcut `/`).

**Component pattern:** `Panel`, `PanelHeader`, `PanelList`, `PanelSearch`, `EmptyState`, `SkeletonList` are all in `Panel.tsx` and form the standard panel structure used throughout the UI.

### Satellite disconnect behavior
When the active satellite disconnects, `activeName` is cleared (no auto-fallback to local). `Registry.OnActiveDisconnect` fires synchronously so `SyncBackend` runs before `Unregister` returns. The frontend receives a `satellite_disconnected` WS event and shows a toast; prev/play/next are disabled until a new active satellite is set.

### Releases
Releases are automatic, from the version in the files `.versync.yaml` lists. CI fails unless that version matches the commits since the last tag, so a `feat` needs `versync bump minor` and a breaking change `versync bump major` in the same MR. See the README.
