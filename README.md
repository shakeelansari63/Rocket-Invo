# Rocket Invo

A modern, cross-platform **desktop invoicing & billing application** for small businesses. Built with **Wails v3**, **Go**, **React**, **TypeScript**, and **Ant Design**.

## Features

- **Dashboard** — Quick overview with stats (total products, services, invoices, low stock alerts) and recent activity
- **Inventory Management** — Add/edit/delete products with support for sellable and rentable items, search by name/SKU/category, low stock tracking
- **Services Management** — Add/edit/delete services with hourly/daily rates or a fixed completion price, search by name/description/category
- **Customer Management** — Full CRUD for customers with name, phone, email, and address
- **Invoicing** — Create invoices with mixed product and service line items, auto-generated invoice numbers, tax & discount calculation, rental/duration period support (hourly/daily/monthly for products, hourly/daily for services), mark as paid
- **Reports** — Sales summary (total invoices, paid vs unpaid) and inventory summary (total units, inventory value)
- **Settings** — Business profile (name, address, phone, email), tax rate, currency symbol, invoice prefix

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Desktop Shell | Wails v3 (native webview) |
| Backend | Go |
| Frontend | React 19 + TypeScript |
| UI Library | Ant Design 5 |
| Build Tool | Vite 6 |
| Database | SQLite (pure-Go `modernc.org/sqlite`) |
| Charts | Recharts |
| Task Runner | go-task (`Taskfile.yaml`) |

## Project Structure

```
rocket-invo/
├── main.go                    # Wails application setup and window
├── services.go                # Bound Go services exposed to the frontend
├── icon.png                   # Runtime app/window icon source
├── internal/
│   ├── models/                # Shared types with JSON tags
│   └── database/              # SQLite connection, migrations and repositories
│       ├── database.go
│       ├── migrations.go
│       ├── product_repo.go
│       ├── service_repo.go
│       ├── customer_repo.go
│       ├── invoice_repo.go
│       ├── settings_repo.go
│       └── database_test.go
├── frontend/                  # React + Vite renderer
│   ├── index.html
│   ├── package.json
│   ├── package-lock.json
│   ├── tsconfig.json
│   ├── vite.config.ts
│   ├── public/icon.png        # In-app logo / favicon
│   ├── dist/                  # Built assets (gitignored; .gitkeep tracked)
│   ├── bindings/              # Generated Wails TypeScript bindings (gitignored)
│   └── src/
│       ├── main.tsx
│       ├── api.ts             # Adapter from Wails bindings to window.api
│       ├── App.tsx
│       ├── types.ts
│       └── components/
│           ├── Dashboard.tsx
│           ├── Inventory.tsx
│           ├── Services.tsx
│           ├── Customers.tsx
│           ├── Invoices.tsx
│           ├── Reports.tsx
│           └── Settings.tsx
├── build/                     # Wails metadata and packaging icon source
│   ├── appicon.png            # Kept in sync with icon.png
│   └── config.yml
├── Taskfile.yaml              # go-task build orchestration
└── .github/workflows/release.yml # Tag-triggered cross-platform release build
```

## Getting Started

### Prerequisites

- Go 1.27+
- Node.js 20+ and npm
- [Wails v3 CLI](https://v3.wails.io/getting-started/installation/)
- [go-task](https://taskfile.dev/installation/)
- Native webview development dependencies for your platform
  - Linux: GTK4 and WebKitGTK 6.0 (`libgtk-4-dev`, `libwebkitgtk-6.0-dev` on Debian/Ubuntu)

### Development

```bash
# Install frontend dependencies
task install

# Build the frontend bundle (installs dependencies and generates bindings)
task frontend

# Run in development mode (Go hot reload + Vite hot reload)
task dev

# Regenerate TypeScript bindings after changing Go service methods
task generate:bindings

# Run Go tests and static analysis
task test
task vet
```

### Production Build

```bash
# Build the native binary into bin/
task build

# Build and create the platform package into bin/
task package

# Remove compiled binaries and generated packaging assets
task clean
```

On Linux, the binary is written to `bin/rocket-invo` and the package to `bin/rocket-invo-linux-<arch>.AppImage`. Platform icons and packaging assets (`build/windows`, `build/darwin`, `build/linux`, `build/ios`) are generated from `build/appicon.png` and `build/config.yml` by the tasks and are gitignored. Only `build/appicon.png` and `build/config.yml` are committed.

The app icon is kept in three matching places: root `icon.png` (embedded at runtime), `build/appicon.png` (packaging), and `frontend/public/icon.png` (in-app logo/favicon). Keep them in sync when changing the icon.

## Database

The app uses **SQLite** through the pure-Go `modernc.org/sqlite` driver. The database file is stored at:

- **Linux**: `~/.config/rocket-invo/data.db`
- **macOS**: `~/Library/Application Support/rocket-invo/data.db`
- **Windows**: `%APPDATA%/rocket-invo/data.db`

Schema migrations and default settings are applied automatically on startup. The schema is compatible with databases created by earlier versions of Rocket Invo.

## Releases

Pushing a version tag (for example `v1.0.0`) triggers `.github/workflows/release.yml`, which builds and attaches:

- Linux AppImage (`rocket-invo-linux-amd64.AppImage`)
- Windows executable (`rocket-invo-windows-amd64.exe`)
- macOS Intel app archive (`rocket-invo-macos-amd64.app.zip`)
- macOS Apple Silicon app archive (`rocket-invo-macos-arm64.app.zip`)

Each asset is published with a `.sha256` checksum. The app version is read from `build/config.yml` (`version: v1.0.0`); `task tag` creates and pushes the matching Git tag.

## License

MIT
