package main

import (
	"fmt"
	"strings"
)

// StopIDToStation maps numeric stop IDs to station names
var StopIDToStation = map[string]string{
	// San Francisco to Gilroy (ordered from north to south)
	"70011": "San Francisco",
	"70012": "San Francisco",
	"70021": "22nd Street",
	"70022": "22nd Street",
	"70031": "Bayshore",
	"70032": "Bayshore",
	"70041": "South San Francisco",
	"70042": "South San Francisco",
	"70051": "San Bruno",
	"70052": "San Bruno",
	"70061": "Millbrae",
	"70062": "Millbrae",
	"70071": "Broadway",
	"70072": "Broadway",
	"70081": "Burlingame",
	"70082": "Burlingame",
	"70091": "San Mateo",
	"70092": "San Mateo",
	"70101": "Hayward Park",
	"70102": "Hayward Park",
	"70111": "Hillsdale",
	"70112": "Hillsdale",
	"70121": "Belmont",
	"70122": "Belmont",
	"70131": "San Carlos",
	"70132": "San Carlos",
	"70141": "Redwood City",
	"70142": "Redwood City",
	"70161": "Menlo Park",
	"70162": "Menlo Park",
	"70171": "Palo Alto",
	"70172": "Palo Alto",
	"70181": "Stanford",
	"70182": "Stanford",
	"70191": "California Avenue",
	"70192": "California Avenue",
	"70211": "Mountain View",
	"70212": "Mountain View",
	"70221": "Sunnyvale",
	"70222": "Sunnyvale",
	"70231": "Lawrence",
	"70232": "Lawrence",
	"70241": "Santa Clara",
	"70242": "Santa Clara",
	"70251": "College Park",
	"70252": "College Park",
	"70261": "San Jose Diridon",
	"70262": "San Jose Diridon",
	"70271": "Tamien",
	"70272": "Tamien",
	"70281": "Capitol",
	"70282": "Capitol",
	"70291": "Blossom Hill",
	"70292": "Blossom Hill",
	"70301": "Morgan Hill",
	"70302": "Morgan Hill",
	"70311": "San Martin",
	"70312": "San Martin",
	"70321": "Gilroy",
	"70322": "Gilroy",
}

// GetStationName returns the station name for a given stop ID
// Returns the stop ID if no mapping is found
func GetStationName(stopID string) string {
	if name, ok := StopIDToStation[stopID]; ok {
		return name
	}
	return stopID
}

// Station represents a station with both platform IDs
type Station struct {
	Name              string
	NorthboundStopID  string
	SouthboundStopID  string
}

// GetAllStations returns a unique list of all stations
func GetAllStations() []Station {
	seen := make(map[string]bool)
	var stations []Station

	// Process in order of stop IDs to maintain north-to-south ordering
	for stopID := "70011"; stopID <= "70322"; stopID = nextStopID(stopID) {
		if name, ok := StopIDToStation[stopID]; ok {
			if !seen[name] {
				seen[name] = true
				// Find both northbound and southbound IDs
				var nbID, sbID string
				for id, stationName := range StopIDToStation {
					if stationName == name {
						// Odd = northbound, even = southbound
						lastDigit := id[len(id)-1]
						if lastDigit == '1' || lastDigit == '3' || lastDigit == '5' || lastDigit == '7' || lastDigit == '9' {
							nbID = id
						} else {
							sbID = id
						}
					}
				}
				stations = append(stations, Station{
					Name:              name,
					NorthboundStopID:  nbID,
					SouthboundStopID:  sbID,
				})
			}
		}
	}

	return stations
}

func nextStopID(id string) string {
	// Simple increment for demonstration
	var num int
	if _, err := fmt.Sscanf(id, "%d", &num); err == nil {
		return fmt.Sprintf("%d", num+1)
	}
	return id
}

// SearchStations returns stations matching the search query (case-insensitive)
func SearchStations(query string) []Station {
	if query == "" {
		return GetAllStations()
	}

	query = strings.ToLower(query)
	var matches []Station

	for _, station := range GetAllStations() {
		if strings.Contains(strings.ToLower(station.Name), query) {
			matches = append(matches, station)
		}
	}

	return matches
}
