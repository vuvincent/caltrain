# Caltrain CLI

A modern TUI (Terminal User Interface) for viewing Caltrain arrival times.

## Features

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

## Installation

```bash
go build -o caltrain
```

## Usage

### Interactive Mode with Fuzzy Finder (Recommended)
```bash
./caltrain
```

This launches an interactive fuzzy finder where you can:
1. Type to search for a station (e.g., "mountain", "palo", "san francisco")
2. Use arrow keys to navigate results
3. Press Enter to select a station
4. Choose direction (Northbound or Southbound)
5. View real-time arrivals

### Direct Mode with Stop ID
```bash
./caltrain <stop-id>
```

Example:
```bash
./caltrain 70212
```

### Plain Text Mode (for scripts/non-TTY)
```bash
./caltrain <stop-id> --plain
```

Example:
```bash
./caltrain 70212 --plain
```

## Controls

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
