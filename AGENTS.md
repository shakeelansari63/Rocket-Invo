# Rocket Invo — Project Guide

## Overview

Rocket Invo is a cross-platform desktop invoicing application for small businesses. It uses **Wails v3** (`v3.0.0-beta.34`) for the native desktop shell, **Go** for the backend/database, and **React + TypeScript + Ant Design** for the UI, with SQLite (`modernc.org/sqlite`) for persistence.

## Architecture

### Application Layers

Wails v3 compiles the Go backend and embeds the frontend bundle into a single native desktop binary. The frontend is rendered in the platform webview.

- **Go Backend** (`main.go`, `services.go`, `internal/`): SQLite database, migrations, repositories, and bound services. Exposed to the frontend through Wails-generated TypeScript bindings.
- **Frontend** (`frontend/src/`): React/TypeScript UI rendered by Vite in the native webview. Calls Go services through generated bindings in `frontend/bindings/`.

### Data Flow

```
Frontend (React)
  ↓ window.api.* (frontend/src/api.ts adapter)
Wails generated bindings (frontend/bindings/rocket-invo)
  ↓ Wails IPC
Bound Go Service (services.go)
  ↓
Repository Layer → SQLite (modernc.org/sqlite)
```

### Wails Startup

`main.go`:
1. Resolves and opens the SQLite database (`database.DefaultPath()` / `database.Open()`), running migrations and seed settings.
2. Creates the Wails application with `application.New(application.Options{...})`.
3. Registers bound services with `application.NewService(...)`.
4. Embeds the built frontend (`//go:embed all:frontend/dist`) and runtime icon (`//go:embed icon.png`).
5. Creates the main `WebviewWindow` and calls `app.Run()`, closing the DB when the app exits normally.

### Key Directories

| Directory | Purpose |
|-----------|---------|
| `main.go` | Wails application setup, window options, embedded assets and runtime icon |
| `services.go` | Bound Go services (`DashboardService`, `CustomerService`, etc.) |
| `icon.png` | Runtime app/window icon source (kept in sync with `build/appicon.png` and `frontend/public/icon.png`) |
| `internal/models/` | Go structs with JSON tags shared with generated TS models |
| `internal/database/` | SQLite connection, migrations, repositories and tests |
| `frontend/src/` | React application and components |
| `frontend/src/api.ts` | Adapter wiring generated Wails bindings to `window.api` |
| `frontend/bindings/` | Generated Wails bindings (gitignored, do not edit by hand) |
| `frontend/dist/.gitkeep` | Placeholder so `//go:embed all:frontend/dist` works before a frontend build |
| `frontend/public/icon.png` | In-app logo / favicon |
| `build/config.yml` | Wails app metadata, version and dev-mode orchestration |
| `build/appicon.png` | Packaging icon source used to generate platform icons |
| `Taskfile.yaml` | go-task task orchestration |
| `.github/workflows/release.yml` | Tag-triggered cross-platform release build |

## Database Schema

Tables: `schema_version`, `products`, `services`, `customers`, `invoices`, `invoice_items`, `settings`

Products support two types:
- **sellable** — has price/cost, deducts stock on invoice
- **rentable** — has hourly/daily/monthly rates, no stock deduction

Services support two billing types:
- **time_based** — has hourly/daily rates, charged by the selected duration
- **completion** — has a fixed completion price, charged per completion

Invoice items support mixed products and services (`item_type` is `product` or `service`), with nullable `product_id` and `service_id` references. Item names are snapshotted onto the invoice item so historical invoices survive product/service changes or deletion.

Invoices have three statuses: `unpaid`, `paid`, `cancelled`

SQLite connection uses `database/sql` + `modernc.org/sqlite` (pure Go). A single connection is used, writes persist automatically, and foreign-key enforcement is intentionally left off to preserve behaviour with historical invoices.

## Bound Go Services

All methods are exported on service structs and exposed as Promises through generated Wails bindings. Query methods return `(value, error)`; mutation methods (`Update`, `Delete`, `Set`, `UpdateStatus`) return `error`. Any new service must be registered in `main.go` under `application.Options.Services`, then bindings regenerated with `task generate:bindings`.

### DashboardService
- `GetDashboardStats()` → `{ totalProducts, totalServices, totalInvoices, lowStockCount, recentInvoices, lowStockProducts }`
- `GetReport()` → `{ salesSummary, inventorySummary }`

### CustomerService
- `GetAll()`, `GetByID(id)`, `Create(data)`, `Update(data)`, `Delete(id)`

### ProductService
- `GetAll()`, `GetByID(id)`, `Create(data)`, `Update(data)`, `Delete(id)`, `Search(query)`, `GetLowStock()`

### ServiceService
- `GetAll()`, `GetByID(id)`, `Create(data)`, `Update(data)`, `Delete(id)`, `Search(query)`

### InvoiceService
- `GetAll()`, `GetByID(id)`, `Create(data)`, `UpdateStatus(id, status)`, `Delete(id)`

### SettingsService
- `GetAll()`, `Set(key, value)`

## Conventions

- **Go backend**
  - Keep database access in `internal/database/` repositories; services in `services.go` stay thin and Wails-free domain logic stays testable.
  - Always return errors from bound methods; do not silently ignore them or panic.
  - Validate/sanitize frontend input in service/repository methods.
  - Use `internal/models` structs with JSON tags matching the frontend contract (snake_case for entities, camelCase for aggregate stats).
  - SQLite writes persist immediately; there is no manual save step like the old sql.js version.
- **Wails bindings**
  - Never edit files in `frontend/bindings/` manually. Regenerate with `task generate:bindings` or `wails3 generate bindings -ts -i -clean=true`.
  - `frontend/bindings/` is gitignored; regenerate before building the frontend (`task frontend` does this automatically) and in CI.
  - Keep binding inputs/outputs in exported `internal/models` types with JSON tags.
  - Frontend components use `window.api`; adjust `frontend/src/api.ts` when service methods change.
- **Frontend**
  - TypeScript only with explicit types; avoid `any`.
  - Components use functional React with hooks.
  - Import generated bindings from `frontend/bindings/rocket-invo`; `frontend/src/api.ts` normalizes nullable Go slices/maps and exposes `window.api`.
  - `frontend/dist` build output is gitignored; only `frontend/dist/.gitkeep` is tracked so Go embedding and `go test` work on a clean checkout.
- **Task runner**
  - Use `Taskfile.yaml` targets; do not add a Makefile.
  - All tasks live in the root `Taskfile.yaml`; `task frontend` depends on `install` and `generate:bindings`, and `task build` depends on `frontend`, `icons`, and `metadata`.
  - Generated platform packaging assets under `build/windows/`, `build/darwin/`, `build/linux/`, and `build/ios/` are produced by `task icons` / `task metadata` (or `wails3 update build-assets`) and are gitignored. Only `build/appicon.png` and `build/config.yml` are committed.
  - `task dev` runs `wails3 dev` with Vite HMR on port `9245`; dev-mode commands are defined directly in `build/config.yml`.
- **Icons and build assets**
  - `icon.png` is embedded at runtime as the Wails app/window icon.
  - `build/appicon.png` is used by packaging tasks to generate platform icons (`build/darwin/icons.icns`, `build/windows/icon.ico`), which are gitignored.
  - `frontend/public/icon.png` is served in the UI and used in `App.tsx`.
  - Keep `icon.png`, `build/appicon.png`, and `frontend/public/icon.png` in sync when changing the icon.
  - Build metadata lives in `build/config.yml` (`version: v1.0.0` is read by tasks and the release workflow).
  - Regenerate platform assets after changing build config or icons with `task icons` and `task metadata` (or the equivalent `wails3 generate icons` / `wails3 update build-assets` commands).
- **Release workflow**
  - `.github/workflows/release.yml` runs on `v*` tags and builds Linux AppImage, Windows `.exe`, macOS Intel, and macOS Apple Silicon app archives as final GitHub Release assets with `.sha256` checksums.
  - Do not add intermediate workflow artifacts or `upload-artifact`/`download-artifact`; upload final release deliverables directly.

## Prerequisites

- Go 1.26+
- [Wails v3 CLI](https://v3.wails.io/getting-started/installation/) `v3.0.0-beta.34`
- Node.js 20+ and npm
- [go-task](https://taskfile.dev/installation/)
- Linux: GTK4 + WebKitGTK 6.0 dev packages (`libgtk-4-dev`, `libwebkitgtk-6.0-dev` on Debian/Ubuntu)

## Build & Run

```bash
task install             # Install frontend dependencies
task frontend            # Build frontend (installs deps and regenerates bindings)
task dev                 # Wails dev mode with Vite HMR
task build               # Native build into bin/rocket-invo
task package             # Platform package into bin/
task run                 # Run the built binary
task generate:bindings   # Regenerate TypeScript bindings
task test                # Run Go tests
task vet                 # Run Go static analysis
task clean               # Remove binaries and generated packaging assets
go test ./...            # Run Go tests directly
```

Frontend-only checks can be run from `frontend/` with `npm run typecheck` and `npm run build` after bindings have been generated (`task generate:bindings`).
