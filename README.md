# PlanPatrol

> A lightweight Windows system tray utility for managing power plans.

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)
![Platform](https://img.shields.io/badge/Platform-Windows-blue)
![License](https://img.shields.io/badge/License-MIT-green)

PlanPatrol lives in your system tray and gives you quick access to switch between Windows power plans (Balanced, High Performance, Power Saver, etc.) with a single click.

## Features

- **System Tray Icon** — sits quietly in your notification area
- **Power Plan Switching** — click any plan to activate it immediately
- **Active Plan Indicator** — checkbox marks the currently active plan
- **About Dialog** — version info at a glance
- **Lightweight** — written in Go, minimal resource usage

## Screenshots

*(Insert screenshot here)*

## Installation

### Prerequisites

- [Go](https://go.dev/dl/) 1.21 or later
- [TDM-GCC](https://jmeubank.github.io/tdm-gcc/) or [MinGW-w64](https://www.mingw-w64.org/) (required by the systray library)

### Build from source

```powershell
# Clone the repository
git clone https://github.com/yourusername/planpatrol.git
cd planpatrol

# Run the build script (defaults to win64)
.\build.ps1

# Specify architecture
.\build.ps1 -Arch win32
```

The compiled binary will be placed in the `dist\` folder with version and architecture in its name (e.g. `PlanPatrol-v1.0.0-win64.exe`).

### Icons

- `icones/app_icon.ico` — application icon, embedded in the `.exe` via Windows resource
- `icones/main_icon.ico` — additional icon (not currently used in code)

## Usage

1. Run `PlanPatrol-v1.0.0-win64.exe` (you may need to run as Administrator to switch power plans).
2. An icon will appear in your system tray.
3. Right-click the icon to see available power plans.
4. Click any plan to activate it — the checked item shows your current plan.
5. Choose **Quit** to exit the application.

## Project Structure

```
PlanPatrol/
├── main.go            # Application entry point
├── go.mod             # Go module definition
├── go.sum             # Go module checksums
├── version.txt        # Current version number
├── build.ps1          # Build script (PowerShell)
├── resource.rc        # Windows resource script (icon)
├── LICENSE            # MIT License
├── README.md          # This file
├── icones/
│   ├── app_icon.ico   # Application icon (Icons8)
│   └── main_icon.ico  # Additional icon
└── dist/              # Build output directory
```

## Contributing

Contributions are welcome! Feel free to open an issue or submit a pull request.

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with [getlantern/systray](https://github.com/getlantern/systray)
- Inspired by the need for quick power plan switching on Windows
- Name inspired by the endless patrol of power management
- App icon by [Icons8](https://icons8.com)
