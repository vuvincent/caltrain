package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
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

// Config structure
type Config struct {
	LastStopID string `json:"last_stop_id"`
}

// JSON output structure for Raycast
type TrainData struct {
	StationName      string      `json:"station_name"`
	StopID           string      `json:"stop_id"`
	Direction        string      `json:"direction"`
	DirectionSymbol  string      `json:"direction_symbol"`
	NextTrain        *NextTrain  `json:"next_train"`
	UpcomingTrains   []NextTrain `json:"upcoming_trains"`
	LastUpdated      string      `json:"last_updated"`
	Error            *string     `json:"error"`
}

type NextTrain struct {
	TripID               string `json:"trip_id"`
	Route                string `json:"route"`
	ArrivalTime          string `json:"arrival_time"`
	ArrivalTimeFormatted string `json:"arrival_time_formatted"`
	MinutesUntil         int    `json:"minutes_until"`
}

// Station structure
type Station struct {
	Name             string `json:"name"`
	NorthboundStopID string `json:"northbound_stop_id"`
	SouthboundStopID string `json:"southbound_stop_id"`
}

// StopIDToStation maps numeric stop IDs to station names
var StopIDToStation = map[string]string{
	"70011": "San Francisco", "70012": "San Francisco",
	"70021": "22nd Street", "70022": "22nd Street",
	"70031": "Bayshore", "70032": "Bayshore",
	"70041": "South San Francisco", "70042": "South San Francisco",
	"70051": "San Bruno", "70052": "San Bruno",
	"70061": "Millbrae", "70062": "Millbrae",
	"70071": "Broadway", "70072": "Broadway",
	"70081": "Burlingame", "70082": "Burlingame",
	"70091": "San Mateo", "70092": "San Mateo",
	"70101": "Hayward Park", "70102": "Hayward Park",
	"70111": "Hillsdale", "70112": "Hillsdale",
	"70121": "Belmont", "70122": "Belmont",
	"70131": "San Carlos", "70132": "San Carlos",
	"70141": "Redwood City", "70142": "Redwood City",
	"70161": "Menlo Park", "70162": "Menlo Park",
	"70171": "Palo Alto", "70172": "Palo Alto",
	"70181": "Stanford", "70182": "Stanford",
	"70191": "California Avenue", "70192": "California Avenue",
	"70211": "Mountain View", "70212": "Mountain View",
	"70221": "Sunnyvale", "70222": "Sunnyvale",
	"70231": "Lawrence", "70232": "Lawrence",
	"70241": "Santa Clara", "70242": "Santa Clara",
	"70251": "College Park", "70252": "College Park",
	"70261": "San Jose Diridon", "70262": "San Jose Diridon",
	"70271": "Tamien", "70272": "Tamien",
	"70281": "Capitol", "70282": "Capitol",
	"70291": "Blossom Hill", "70292": "Blossom Hill",
	"70301": "Morgan Hill", "70302": "Morgan Hill",
	"70311": "San Martin", "70312": "San Martin",
	"70321": "Gilroy", "70322": "Gilroy",
}

func getStationName(stopID string) string {
	if name, ok := StopIDToStation[stopID]; ok {
		return name
	}
	return stopID
}

func getAllStations() []Station {
	seen := make(map[string]bool)
	var stations []Station

	// Process in order of stop IDs to maintain north-to-south ordering
	for stopID := "70011"; stopID <= "70322"; stopID = nextStopID(stopID) {
		if name, ok := StopIDToStation[stopID]; ok {
			if !seen[name] {
				seen[name] = true
				var nbID, sbID string
				for id, stationName := range StopIDToStation {
					if stationName == name {
						lastDigit := id[len(id)-1]
						if lastDigit == '1' || lastDigit == '3' || lastDigit == '5' || lastDigit == '7' || lastDigit == '9' {
							nbID = id
						} else {
							sbID = id
						}
					}
				}
				stations = append(stations, Station{
					Name:             name,
					NorthboundStopID: nbID,
					SouthboundStopID: sbID,
				})
			}
		}
	}

	return stations
}

func nextStopID(id string) string {
	var num int
	if _, err := fmt.Sscanf(id, "%d", &num); err == nil {
		return fmt.Sprintf("%d", num+1)
	}
	return id
}

func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	configDir := filepath.Join(homeDir, ".config", "caltrain")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", err
	}

	return filepath.Join(configDir, "config.json"), nil
}

func loadConfig() (*Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return &Config{}, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return &Config{}, nil
	}

	return &config, nil
}

func saveConfig(config *Config) error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}

func fetchTrains(stopID string) ([]TrainArrival, error) {
	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data CaltrainResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	var arrivals []TrainArrival
	now := time.Now()

	for _, entity := range data.Entities {
		for _, stop := range entity.TripUpdate.StopTimeUpdate {
			if stop.StopID == stopID {
				var trainTime int64
				if stop.Arrival.Time != 0 {
					trainTime = stop.Arrival.Time
				} else if stop.Departure.Time != 0 {
					trainTime = stop.Departure.Time
				} else {
					continue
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

	return arrivals, nil
}

func getDirection(stopID string) (string, string) {
	// Odd stop IDs are northbound, even are southbound
	lastDigit := stopID[len(stopID)-1]
	if lastDigit == '1' || lastDigit == '3' || lastDigit == '5' || lastDigit == '7' || lastDigit == '9' {
		return "Northbound", "↑"
	}
	return "Southbound", "↓"
}

func main() {
	stopIDFlag := flag.String("stop-id", "", "Stop ID to fetch trains for")
	listStations := flag.Bool("list-stations", false, "List all stations as JSON")
	saveStation := flag.String("save-station", "", "Save station to config")
	flag.Parse()

	// Handle list stations
	if *listStations {
		stations := getAllStations()
		output, _ := json.MarshalIndent(stations, "", "  ")
		fmt.Println(string(output))
		return
	}

	// Handle save station
	if *saveStation != "" {
		config := &Config{LastStopID: *saveStation}
		if err := saveConfig(config); err != nil {
			errMsg := fmt.Sprintf("Error saving config: %v", err)
			output, _ := json.Marshal(TrainData{Error: &errMsg})
			fmt.Println(string(output))
			os.Exit(1)
		}
		fmt.Println(`{"success": true}`)
		return
	}

	// Determine stop ID
	stopID := *stopIDFlag
	if stopID == "" {
		config, err := loadConfig()
		if err != nil {
			errMsg := fmt.Sprintf("Error loading config: %v", err)
			output, _ := json.Marshal(TrainData{Error: &errMsg})
			fmt.Println(string(output))
			os.Exit(1)
		}
		stopID = config.LastStopID
	}

	if stopID == "" {
		errMsg := "No station configured. Please set a station first."
		output, _ := json.Marshal(TrainData{Error: &errMsg})
		fmt.Println(string(output))
		os.Exit(1)
	}

	// Fetch trains
	arrivals, err := fetchTrains(stopID)
	if err != nil {
		errMsg := fmt.Sprintf("Error fetching trains: %v", err)
		output, _ := json.Marshal(TrainData{Error: &errMsg})
		fmt.Println(string(output))
		os.Exit(1)
	}

	// Build response
	stationName := getStationName(stopID)
	direction, directionSymbol := getDirection(stopID)

	trainData := TrainData{
		StationName:     stationName,
		StopID:          stopID,
		Direction:       direction,
		DirectionSymbol: directionSymbol,
		LastUpdated:     time.Now().Format(time.RFC3339),
		UpcomingTrains:  []NextTrain{},
	}

	// Convert arrivals to NextTrain format
	for i, arrival := range arrivals {
		minutesUntil := int(time.Until(arrival.ArrivalTime).Minutes())
		if minutesUntil < 0 {
			minutesUntil = 0
		}

		// Clean up route name
		route := strings.TrimSpace(arrival.RouteID)
		if route == "" {
			route = "Local"
		}

		nextTrain := NextTrain{
			TripID:               arrival.TripID,
			Route:                route,
			ArrivalTime:          arrival.ArrivalTime.Format(time.RFC3339),
			ArrivalTimeFormatted: arrival.ArrivalTime.Format("3:04 PM"),
			MinutesUntil:         minutesUntil,
		}

		trainData.UpcomingTrains = append(trainData.UpcomingTrains, nextTrain)

		// Set first train as next train
		if i == 0 {
			trainData.NextTrain = &nextTrain
		}

		// Limit to 5 trains
		if i >= 4 {
			break
		}
	}

	// Output JSON
	output, _ := json.MarshalIndent(trainData, "", "  ")
	fmt.Println(string(output))
}
