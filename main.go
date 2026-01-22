package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const apiURL = "https://www.caltrain.com/files/rt/tripupdates/CT.json"

// API Response structures
type CaltrainResponse struct {
	Header struct {
		GtfsRealtimeVersion string
		Incrementality      int
		Timestamp           int64
	}
	Entities []Entity `json:"Entities"`
}

type Entity struct {
	ID         string `json:"Id"`
	TripUpdate struct {
		Trip struct {
			TripID      string `json:"TripId"`
			RouteID     string `json:"RouteId"`
			DirectionID int    `json:"DirectionId"`
		}
		StopTimeUpdate []StopTimeUpdate
		Timestamp      int64
	}
}

type StopTimeUpdate struct {
	StopID    string `json:"StopId"`
	Arrival   TimeInfo
	Departure TimeInfo
}

type TimeInfo struct {
	Time int64
}

// Train arrival info for display
type TrainArrival struct {
	TripID      string
	RouteID     string
	DirectionID int
	StopID      string
	ArrivalTime time.Time
}

// List item for station selection
type stationItem struct {
	station Station
}

func (i stationItem) FilterValue() string { return i.station.Name }
func (i stationItem) Title() string       { return i.station.Name }
func (i stationItem) Description() string {
	return fmt.Sprintf("NB: %s | SB: %s", i.station.NorthboundStopID, i.station.SouthboundStopID)
}

// App states
type appState int

const (
	stateSelectStation appState = iota
	stateSelectDirection
	stateShowTrains
)

type model struct {
	state            appState
	list             list.Model
	selectedStation  Station
	selectedStopID   string
	trains           []TrainArrival
	loading          bool
	err              error
	quitting         bool
	directionChoices []string
	selectedDir      int
	lastRefresh      time.Time
}

type trainsMsg struct {
	trains []TrainArrival
	err    error
}

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Minute, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func fetchTrains(stopID string) tea.Cmd {
	return func() tea.Msg {
		resp, err := http.Get(apiURL)
		if err != nil {
			return trainsMsg{err: err}
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return trainsMsg{err: err}
		}

		var data CaltrainResponse
		if err := json.Unmarshal(body, &data); err != nil {
			return trainsMsg{err: err}
		}

		// Filter and collect trains for this stop
		var arrivals []TrainArrival
		now := time.Now()

		for _, entity := range data.Entities {
			for _, stop := range entity.TripUpdate.StopTimeUpdate {
				if stop.StopID == stopID {
					// Use arrival time if available, otherwise use departure time (for terminus stations)
					var trainTime int64
					if stop.Arrival.Time != 0 {
						trainTime = stop.Arrival.Time
					} else if stop.Departure.Time != 0 {
						trainTime = stop.Departure.Time
					} else {
						continue // Skip if neither time is available
					}

					arrivalTime := time.Unix(trainTime, 0)
					// Only show future arrivals/departures
					if arrivalTime.After(now) {
						arrivals = append(arrivals, TrainArrival{
							TripID:      entity.TripUpdate.Trip.TripID,
							RouteID:     entity.TripUpdate.Trip.RouteID,
							DirectionID: entity.TripUpdate.Trip.DirectionID,
							StopID:      stop.StopID,
							ArrivalTime: arrivalTime,
						})
					}
				}
			}
		}

		// Sort by arrival time
		sort.Slice(arrivals, func(i, j int) bool {
			return arrivals[i].ArrivalTime.Before(arrivals[j].ArrivalTime)
		})

		// Take only first 5
		if len(arrivals) > 5 {
			arrivals = arrivals[:5]
		}

		return trainsMsg{trains: arrivals}
	}
}

func initialModel(stopID string) model {
	// Always initialize the list so we can go back to search
	stations := GetAllStations()
	items := make([]list.Item, len(stations))
	for i, station := range stations {
		items[i] = stationItem{station: station}
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Select a Caltrain Station"
	l.SetFilteringEnabled(true)
	l.Styles.Title = lipgloss.NewStyle().
		Background(lipgloss.Color("12")).
		Foreground(lipgloss.Color("0")).
		Padding(0, 1).
		Bold(true)

	if stopID != "" {
		// Direct mode with stop ID - but keep list initialized for going back
		return model{
			state:          stateShowTrains,
			selectedStopID: stopID,
			loading:        true,
			list:           l,
		}
	}

	// Search mode
	return model{
		state: stateSelectStation,
		list:  l,
	}
}

func (m model) Init() tea.Cmd {
	if m.state == stateShowTrains && m.selectedStopID != "" {
		return fetchTrains(m.selectedStopID)
	}
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle window size globally so list is always sized properly
	if msg, ok := msg.(tea.WindowSizeMsg); ok {
		h, v := lipgloss.NewStyle().Margin(1, 2).GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)
	}

	switch m.state {
	case stateSelectStation:
		return m.updateSelectStation(msg)
	case stateSelectDirection:
		return m.updateSelectDirection(msg)
	case stateShowTrains:
		return m.updateShowTrains(msg)
	}
	return m, nil
}

func (m model) updateSelectStation(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "enter":
			if item, ok := m.list.SelectedItem().(stationItem); ok {
				m.selectedStation = item.station
				m.state = stateSelectDirection
				m.selectedDir = 0
				return m, nil
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) updateSelectDirection(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			m.selectedDir = 0
		case "down", "j":
			m.selectedDir = 1
		case "enter":
			if m.selectedDir == 0 {
				m.selectedStopID = m.selectedStation.NorthboundStopID
			} else {
				m.selectedStopID = m.selectedStation.SouthboundStopID
			}
			m.state = stateShowTrains
			m.loading = true
			return m, fetchTrains(m.selectedStopID)
		case "backspace", "esc":
			m.state = stateSelectStation
			return m, nil
		}
	}
	return m, nil
}

func (m model) updateShowTrains(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "r":
			m.loading = true
			return m, fetchTrains(m.selectedStopID)
		case "backspace", "esc":
			// Clear saved station since user is backing out
			saveConfig(&Config{LastStopID: ""})
			m.state = stateSelectStation
			m.loading = false
			m.trains = nil
			return m, nil
		}

	case trainsMsg:
		m.loading = false
		m.err = msg.err
		m.trains = msg.trains
		m.lastRefresh = time.Now()
		// Save station after successfully viewing trains
		if msg.err == nil {
			saveConfig(&Config{LastStopID: m.selectedStopID})
		}
		return m, tickCmd()

	case tickMsg:
		// Auto-refresh every minute
		return m, fetchTrains(m.selectedStopID)
	}

	return m, nil
}

func (m model) View() string {
	if m.quitting {
		return ""
	}

	switch m.state {
	case stateSelectStation:
		return m.viewSelectStation()
	case stateSelectDirection:
		return m.viewSelectDirection()
	case stateShowTrains:
		return m.viewShowTrains()
	}
	return ""
}

func (m model) viewSelectStation() string {
	return "\n" + m.list.View()
}

func (m model) viewSelectDirection() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("12")).
		MarginBottom(1).
		MarginTop(1).
		MarginLeft(2)

	itemStyle := lipgloss.NewStyle().
		MarginLeft(4)

	selectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("10")).
		Bold(true).
		MarginLeft(2)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")).
		MarginTop(1).
		MarginLeft(2)

	var s string
	s += titleStyle.Render(fmt.Sprintf("Select Direction for %s", m.selectedStation.Name)) + "\n\n"

	// Northbound option
	if m.selectedDir == 0 {
		s += selectedStyle.Render(fmt.Sprintf("→ Northbound (Stop %s)", m.selectedStation.NorthboundStopID)) + "\n"
	} else {
		s += itemStyle.Render(fmt.Sprintf("  Northbound (Stop %s)", m.selectedStation.NorthboundStopID)) + "\n"
	}

	// Southbound option
	if m.selectedDir == 1 {
		s += selectedStyle.Render(fmt.Sprintf("→ Southbound (Stop %s)", m.selectedStation.SouthboundStopID)) + "\n"
	} else {
		s += itemStyle.Render(fmt.Sprintf("  Southbound (Stop %s)", m.selectedStation.SouthboundStopID)) + "\n"
	}

	s += "\n" + helpStyle.Render("↑/↓: Navigate • Enter: Select • Esc: Back • q: Quit")

	return s
}

func (m model) viewShowTrains() string {
	// Styles
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("12")).
		MarginBottom(1).
		MarginTop(1).
		MarginLeft(2)

	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("11")).
		MarginLeft(2)

	trainStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("10"))

	directionStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("13"))

	timeStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("14"))

	errorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("9")).
		Bold(true).
		MarginLeft(2)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")).
		MarginTop(1).
		MarginLeft(2)

	contentStyle := lipgloss.NewStyle().
		MarginLeft(2)

	var s string

	stationName := GetStationName(m.selectedStopID)
	s += titleStyle.Render(fmt.Sprintf("🚂 Caltrain Arrivals - %s (Stop %s)", stationName, m.selectedStopID)) + "\n\n"

	if m.loading {
		s += contentStyle.Render("Loading train data...") + "\n"
		return s
	}

	if m.err != nil {
		s += errorStyle.Render(fmt.Sprintf("Error: %v", m.err)) + "\n"
		return s
	}

	if len(m.trains) == 0 {
		s += contentStyle.Render("No upcoming trains found for this stop.") + "\n"
	} else {
		// Header
		s += headerStyle.Render(fmt.Sprintf("%-8s %-20s %-12s %-20s %s",
			"Train",
			"Route",
			"Direction",
			"Arrival Time",
			"In")) + "\n"

		s += contentStyle.Render("─────────────────────────────────────────────────────────────────────────") + "\n"

		// Train list
		for _, train := range m.trains {
			direction := "Northbound"
			if train.DirectionID == 1 {
				direction = "Southbound"
			}

			timeUntil := time.Until(train.ArrivalTime)
			minutes := int(timeUntil.Minutes())
			timeUntilStr := fmt.Sprintf("%dm", minutes)
			if minutes < 1 {
				timeUntilStr = "< 1m"
			}

			line := fmt.Sprintf("%s %s %s %s %s",
				trainStyle.Render(fmt.Sprintf("%-8s", train.TripID)),
				fmt.Sprintf("%-20s", train.RouteID),
				directionStyle.Render(fmt.Sprintf("%-12s", direction)),
				timeStyle.Render(fmt.Sprintf("%-20s", train.ArrivalTime.Format("3:04 PM"))),
				timeStyle.Render(timeUntilStr))

			s += contentStyle.Render(line) + "\n"
		}
	}

	// Show last refresh time and help
	var refreshInfo string
	if !m.lastRefresh.IsZero() {
		timeSince := time.Since(m.lastRefresh)
		if timeSince < time.Minute {
			refreshInfo = fmt.Sprintf("Last updated: %ds ago • Auto-refreshes every minute", int(timeSince.Seconds()))
		} else {
			refreshInfo = fmt.Sprintf("Last updated: %s • Auto-refreshes every minute", m.lastRefresh.Format("3:04 PM"))
		}
	}

	if refreshInfo != "" {
		s += "\n" + helpStyle.Render(refreshInfo)
	}
	s += "\n" + helpStyle.Render("Press 'r' to refresh now • Esc to go back • 'q' to quit")

	return s
}

func main() {
	plainMode := false
	stopID := ""

	// Parse arguments
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		if arg == "--plain" {
			plainMode = true
		} else if stopID == "" {
			stopID = arg
		}
	}

	if plainMode {
		if stopID == "" {
			fmt.Println("Usage: caltrain <stop-id> --plain")
			fmt.Println("Example: caltrain 70212 --plain")
			os.Exit(1)
		}

		// Plain text mode for non-TTY environments
		resp, err := http.Get(apiURL)
		if err != nil {
			fmt.Printf("Error fetching data: %v\n", err)
			os.Exit(1)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Printf("Error reading response: %v\n", err)
			os.Exit(1)
		}

		var data CaltrainResponse
		if err := json.Unmarshal(body, &data); err != nil {
			fmt.Printf("Error parsing JSON: %v\n", err)
			os.Exit(1)
		}

		var arrivals []TrainArrival
		now := time.Now()

		for _, entity := range data.Entities {
			for _, stop := range entity.TripUpdate.StopTimeUpdate {
				if stop.StopID == stopID {
					// Use arrival time if available, otherwise use departure time (for terminus stations)
					var trainTime int64
					if stop.Arrival.Time != 0 {
						trainTime = stop.Arrival.Time
					} else if stop.Departure.Time != 0 {
						trainTime = stop.Departure.Time
					} else {
						continue // Skip if neither time is available
					}

					arrivalTime := time.Unix(trainTime, 0)
					if arrivalTime.After(now) {
						arrivals = append(arrivals, TrainArrival{
							TripID:      entity.TripUpdate.Trip.TripID,
							RouteID:     entity.TripUpdate.Trip.RouteID,
							DirectionID: entity.TripUpdate.Trip.DirectionID,
							StopID:      stop.StopID,
							ArrivalTime: arrivalTime,
						})
					}
				}
			}
		}

		sort.Slice(arrivals, func(i, j int) bool {
			return arrivals[i].ArrivalTime.Before(arrivals[j].ArrivalTime)
		})

		if len(arrivals) > 5 {
			arrivals = arrivals[:5]
		}

		stationName := GetStationName(stopID)
		fmt.Printf("Caltrain Arrivals - %s (Stop %s)\n\n", stationName, stopID)
		if len(arrivals) == 0 {
			fmt.Println("No upcoming trains found.")
			return
		}

		fmt.Printf("%-8s %-20s %-12s %-20s %s\n", "Train", "Route", "Direction", "Arrival Time", "In")
		fmt.Println("─────────────────────────────────────────────────────────────────────────")

		for _, train := range arrivals {
			direction := "Northbound"
			if train.DirectionID == 1 {
				direction = "Southbound"
			}

			timeUntil := time.Until(train.ArrivalTime)
			minutes := int(timeUntil.Minutes())
			timeUntilStr := fmt.Sprintf("%dm", minutes)
			if minutes < 1 {
				timeUntilStr = "< 1m"
			}

			fmt.Printf("%-8s %-20s %-12s %-20s %s\n",
				train.TripID,
				train.RouteID,
				direction,
				train.ArrivalTime.Format("3:04 PM"),
				timeUntilStr)
		}
		return
	}

	// TUI mode - load last station if no stop ID provided
	if stopID == "" {
		config, err := loadConfig()
		if err == nil && config.LastStopID != "" {
			stopID = config.LastStopID
		}
	}

	p := tea.NewProgram(initialModel(stopID), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
