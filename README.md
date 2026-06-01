# 🚀 Flutter Scaffolder (fs-tool)

CLI tool to scaffold Flutter projects with enterprise architecture, 27+ production‑ready components, and on‑the‑fly feature injection.

## ✨ Features

- **One‑command scaffolding** — `fs my_project` creates a full Flutter project with clean architecture
- **27 enterprise components** — apply any service, widget, or interceptor on‑the‑fly to any project
- **Auto‑dependency install** — `dart pub add` runs automatically for each component
- **Multi‑flavor support** — dev / staging / production build variants
- **Interactive file browser** — navigate and open files from the terminal
- **L10n ready** — ARB‑based localization with `flutter gen-l10n` integration
- **Professional CLI** — ANSI‑colored menus, bordered layouts, and 2‑column component picker

## 🚀 Quick Start

```bash
# New project
fs my_app

# Existing project
cd my_app && fs .
```

## 📦 Install

### Option 1 — InnoSetup (recommended)
1. Install [InnoSetup](https://jrsoftware.org/isdl.php)
2. Compile `setup.iss` → `fs-tool-setup.exe`
3. Run the installer — PATH is configured automatically

### Option 2 — PowerShell (portable)
```powershell
.\install.ps1
```

### Option 3 — Manual
1. Download `fs.exe`
2. Add its folder to your `PATH` environment variable

## 🎯 Usage

```
  ┌── Main Menu ───────────────────────────┐
  │ ○  1.  Run project                     │
  │ ○  2.  Add a feature (scaffold)        │
  │ ○  3.  Add enterprise component        │
  │ ○  4.  Browse files                    │
  │ ●  5.  Exit                            │
  └─────────────────────────────────────────┘
```

### Enterprise Components

| # | Component | Dependencies |
|---|-----------|-------------|
| 1 | Error Handling (AppError + RetryInterceptor) | — |
| 2 | Dark Mode (ThemeProvider + SharedPrefs) | — |
| 3 | Permissions Framework (manager + provider + UI) | `permission_handler` |
| 4 | Secret Storage | `flutter_secure_storage` |
| 5 | Platform Service | `open_filex` |
| 6 | Image Cache | `cached_network_image` |
| 7 | App Update Manager | `package_info_plus`, `url_launcher` |
| 8 | Share Service | `share_plus` |
| 9 | Connectivity Monitor | `connectivity_plus` |
| 10 | Biometric Auth | `local_auth` |
| 11 | In-App Review | `in_app_review` |
| 12 | Local Notifications | `flutter_local_notifications` |
| 13 | File Picker | `file_picker` |
| 14 | API Cache Service | — |
| 15 | Deep Link Service | `app_links` |
| 16 | Auth Service + Token Interceptor | needs Secret Storage |
| 17 | Network Logger Interceptor | — |
| 18 | Haptic Feedback | — |
| 19 | Paginated List (infinite scroll) | — |
| 20 | Pull-to-Refresh Widget | — |
| 21 | State Widgets (Empty/Error/Loading) | — |
| 22 | Debouncer Utility | — |
| 23 | Form Validator Mixin | — |
| 24 | Splash Screen | — |
| 25 | Localization (L10n) | ARB‑based |
| 26 | Responsive Layout | — |

## 🏗 Architecture

After scaffolding, your project follows Clean Architecture:

```
lib/
├── app/              # App shell, router, theme
│   ├── app.dart
│   ├── app_router.dart
│   └── theme/
├── core/             # Shared infrastructure
│   ├── config/
│   ├── network/      # Dio client, interceptors
│   ├── services/     # Logger, platform services
│   ├── storage/      # Local storage, secret storage
│   ├── utils/        # Validators, debouncer
│   └── widgets/      # State widgets, responsive layout
├── features/         # Feature modules (generated)
│   └── <feature>/
│       ├── model.dart
│       ├── provider.dart
│       ├── repository.dart
│       └── screen.dart
└── main.dart
```

## 🛠 Build

```bash
go build -ldflags="-s -w" -o fs.exe .
```

## 📄 License

MIT
