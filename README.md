# Caltrain Tracker

A comprehensive Caltrain tracking system with both CLI and Raycast extension interfaces.

![Screenshot](./screenshot.png)

<img width="227" height="214" alt="Screenshot 2026-02-05 at 10 19 27 AM" src="https://github.com/user-attachments/assets/1db9144b-ddfe-461d-9818-5896c1ac6d28" />

<img width="757" height="483" alt="Screenshot 2026-02-05 at 10 19 44 AM" src="https://github.com/user-attachments/assets/9eb0cb21-f88f-4038-9ddf-e085b37527af" />


## Overview

This project provides two ways to track Caltrain arrivals:

1. **CLI Tool** - Terminal interface with fuzzy finder search
2. **Raycast Extension** - Menu bar display and command palette integration

Both interfaces share the same configuration file (`~/.config/caltrain/config.json`), so your station selection syncs across both tools.

## Features

### CLI Features
- **Fuzzy finder search** - Type to search for stations by name
- **Auto-refresh** - Automatically updates train data every minute
- **Remembers your last station** - Opens to your last chosen station automatically
- Real-time train arrival data from Caltrain API
- Beautiful terminal UI built with Bubble Tea
- Shows next 5 trains arriving at your stop
- Displays train number, route type, direction, arrival time, and countdown
- Station name mapping for all 30+ Caltrain stops
- Direction selection (Northbound/Southbound)
- Manual refresh with 'r' key
- Plain text mode for non-TTY environments

### Raycast Extension Features
- **Menu bar countdown** - Persistent display showing minutes until next train
- **Auto-refresh** - Updates every minute automatically
- **Command palette view** - Full train list with arrival times
- **Station picker** - Easy station and direction selection
- **Shared config** - Syncs with CLI tool
- **Error handling** - Graceful fallbacks and error messages

## Installation

### Quick Start (CLI Only)
```bash
make cli
```

### Full Installation (CLI + Raycast Extension)
```bash
make install-all
```

Then import the Raycast extension:
1. Open Raycast Settings
2. Go to Extensions tab
3. Click '+' → 'Import Extension'
4. Select: `/Users/vincent/caltrain/raycast-extension`

### Development Mode (Raycast)
```bash
make raycast-dev
cd raycast-extension
npm run dev
```

### Individual Components

**CLI only:**
```bash
make cli
```

**Backend binary only:**
```bash
make backend
```

**Raycast extension only:**
```bash
make raycast-build
```

## Usage

### Interactive Mode with Fuzzy Finder (Recommended)
```bash
train
```

This launches an interactive fuzzy finder where you can:
1. Type to search for a station (e.g., "mountain", "palo", "san francisco")
2. Use arrow keys to navigate results
3. Press Enter to select a station
4. Choose direction (Northbound or Southbound)
5. View real-time arrivals

### Direct Mode with Stop ID
```bash
train <stop-id>
```

Example:
```bash
train 70212
```

### Plain Text Mode (for scripts/non-TTY)
```bash
train <stop-id> --plain
```

Example:
```bash
train 70212 --plain
```

## Raycast Extension Usage

### Menu Bar Command

The menu bar command shows a persistent countdown in your menu bar:

- **Display**: `🚆 9m` - Shows minutes until next train
- **Tooltip**: Hover to see full station and arrival time
- **Click**: Opens dropdown with upcoming trains
- **Auto-refresh**: Updates every minute automatically

Menu options:
- View list of upcoming trains with times and routes
- "Change Station..." - Opens station picker
- "Refresh" - Manually refresh data

### View Command

Open Raycast and type "View Caltrain Schedule" to see:

- Full list of upcoming trains
- Arrival times with countdowns
- Train route information (Local, Express, Limited)
- Trip numbers for each train

Actions:
- **Refresh** - Manually update train data
- **Change Station** - Switch to different station/direction

### Station Configuration

When you first open the Raycast extension or click "Change Station":

1. **Search for station** - Type to filter (e.g., "mountain", "palo")
2. **Select station** - Press Enter
3. **Choose direction** - Northbound (↑) or Southbound (↓)
4. **View trains** - See upcoming arrivals

Your selection is saved to `~/.config/caltrain/config.json` and shared with the CLI tool.

### Config Sync

Both the CLI and Raycast extension read/write to the same config file:
- Change station in CLI → Raycast updates on next refresh
- Change station in Raycast → CLI opens to new station
- Config location: `~/.config/caltrain/config.json`

## CLI Controls

### Station Search Screen
- Type to search stations (fuzzy matching)
- `↑/↓` or `j/k` - Navigate results
- `Enter` - Select station
- `q` or `Ctrl+C` - Quit

### Direction Selection Screen
- `↑/↓` or `j/k` - Choose direction
- `Enter` - Confirm selection
- `Esc` or `Backspace` - Go back to search
- `q` or `Ctrl+C` - Quit

### Train Arrivals Screen
- Auto-refreshes every minute
- `r` - Refresh train data immediately
- `Esc` or `Backspace` - Go back to station search
- `q` or `Ctrl+C` - Quit

## Persistence

The CLI remembers your last selected station and automatically opens to it the next time you run the app. This makes it quick to check your regular commute station.

- Configuration is stored in `~/.config/caltrain/config.json`
- Your station is saved **only after successfully viewing train arrivals**
- If you press `Esc` to go back, the station is **not** saved (you're just browsing)
- Next time you run the app, it opens to your last committed station

## Sample Output

```
Caltrain Arrivals - Mountain View (Stop 70212)

Train    Route                Direction    Arrival Time         In
─────────────────────────────────────────────────────────────────────────
510      Express              Southbound   9:08 AM              9m
114      Local Weekday        Southbound   9:23 AM              24m
412      Limited              Southbound   9:38 AM              39m
116      Local Weekday        Southbound   9:53 AM              54m
118      Local Weekday        Southbound   10:23 AM             84m
```

## Stop IDs

The CLI now displays station names! Common stop IDs (from north to south):

| Stop ID | Station Name | Direction |
|---------|--------------|-----------|
| 70011 | San Francisco | Northbound |
| 70012 | San Francisco | Southbound |
| 70021 | 22nd Street | Northbound |
| 70022 | 22nd Street | Southbound |
| 70041 | South San Francisco | Northbound |
| 70042 | South San Francisco | Southbound |
| 70061 | Millbrae | Northbound |
| 70062 | Millbrae | Southbound |
| 70091 | San Mateo | Northbound |
| 70092 | San Mateo | Southbound |
| 70111 | Hillsdale | Northbound |
| 70112 | Hillsdale | Southbound |
| 70141 | Redwood City | Northbound |
| 70142 | Redwood City | Southbound |
| 70161 | Menlo Park | Northbound |
| 70162 | Menlo Park | Southbound |
| 70171 | Palo Alto | Northbound |
| 70172 | Palo Alto | Southbound |
| 70191 | California Avenue | Northbound |
| 70192 | California Avenue | Southbound |
| 70211 | Mountain View | Northbound |
| 70212 | Mountain View | Southbound |
| 70221 | Sunnyvale | Northbound |
| 70222 | Sunnyvale | Southbound |
| 70241 | Santa Clara | Northbound |
| 70242 | Santa Clara | Southbound |
| 70261 | San Jose Diridon | Northbound |
| 70262 | San Jose Diridon | Southbound |

Pattern: Odd numbers = Northbound platform, Even numbers = Southbound platform

## Direction

- Direction 0 = Northbound (towards San Francisco)
- Direction 1 = Southbound (towards San Jose)

## API

Data is fetched from: `https://www.caltrain.com/files/rt/tripupdates/CT.json`

## Architecture

The project consists of three main components:

### 1. CLI Tool (`main.go`)
- Interactive TUI built with Bubble Tea
- Fuzzy finder station search
- Auto-refreshing train display
- Reads/writes to shared config file

### 2. Backend Binary (`backend/main.go`)
- Standalone Go binary that outputs JSON
- Shared by Raycast extension
- Fetches real-time train data from Caltrain API
- Supports flags: `--stop-id`, `--list-stations`, `--save-station`
- Reuses core logic: config, stations, API structures

### 3. Raycast Extension (`raycast-extension/`)
- TypeScript/React extension for Raycast
- Two commands:
  - **menu-bar.tsx** - Menu bar countdown display
  - **view-trains.tsx** - Full train list view
- Calls backend binary via `execSync()`
- Auto-refreshes every minute

### Data Flow

```
┌─────────────┐
│ CLI (main.go)│────┐
└─────────────┘    │
                   ├──→ ~/.config/caltrain/config.json
┌─────────────┐    │
│  Raycast    │────┤
│  Extension  │    │
└──────┬──────┘    │
       │           │
       ↓           │
┌─────────────┐    │
│  Backend    │────┘
│  Binary     │
└──────┬──────┘
       │
       ↓
┌─────────────────────────────────┐
│  Caltrain API (CT.json)         │
│  Real-time train updates        │
└─────────────────────────────────┘
```

### Why This Design?

- **Maximum code reuse**: Backend shares 90%+ of logic with CLI
- **Simple IPC**: Go binary outputs JSON to stdout
- **Config sharing**: Both interfaces use same config file
- **Native integration**: Raycast menu bar + command palette
- **Easy maintenance**: Core logic in one place (backend)

## Project Structure

```
caltrain/
├── main.go                 # CLI tool (TUI)
├── config.go               # Config loading/saving (shared)
├── stations.go             # Station mappings (shared)
├── backend/
│   └── main.go             # JSON backend for Raycast
└── raycast-extension/
    ├── package.json        # Extension manifest
    ├── src/
    │   ├── menu-bar.tsx    # Menu bar command
    │   ├── view-trains.tsx # View command
    │   ├── api.ts          # Backend wrapper
    │   └── types.ts        # TypeScript types
    └── assets/
        ├── caltrain-backend # Go binary (bundled)
        └── icon.png         # Extension icon
```
