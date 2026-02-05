import { useState, useEffect } from "react";
import { List, ActionPanel, Action, Icon, showToast, Toast } from "@raycast/api";
import { useCachedPromise } from "@raycast/utils";
import { fetchTrainData, listStations, saveStation } from "./api";
import { Station } from "./types";

export default function Command() {
  const [showStationPicker, setShowStationPicker] = useState(false);
  const [selectedStop, setSelectedStop] = useState<string | null>(null);

  const {
    data: trainData,
    isLoading: isLoadingTrains,
    revalidate,
    error: trainError,
  } = useCachedPromise(
    async (stopId: string | null) => {
      if (showStationPicker) return null;
      try {
        return await fetchTrainData(stopId);
      } catch (err) {
        // If there's an error fetching (like no config), show station picker
        if (err instanceof Error && err.message.includes("No station configured")) {
          setShowStationPicker(true);
        }
        throw err;
      }
    },
    [selectedStop],
    {
      initialData: null,
      execute: !showStationPicker,
    }
  );

  // Check if we need to show station picker on mount
  useEffect(() => {
    if (trainError && trainError.message.includes("No station configured")) {
      setShowStationPicker(true);
    }
  }, [trainError]);

  const handleStationSelect = async (stopId: string) => {
    try {
      await saveStation(stopId);
      await showToast(Toast.Style.Success, "Station saved");
      setSelectedStop(stopId);
      setShowStationPicker(false);
      revalidate();
    } catch (error) {
      await showToast(Toast.Style.Failure, "Failed to save station");
    }
  };

  const handleChangeStation = () => {
    setShowStationPicker(true);
  };

  if (showStationPicker) {
    return <StationPicker onSelect={handleStationSelect} />;
  }

  return (
    <List isLoading={isLoadingTrains}>
      {trainError ? (
        <List.EmptyView
          icon={Icon.ExclamationMark}
          title="Error loading trains"
          description={trainError.message}
          actions={
            <ActionPanel>
              <Action title="Retry" onAction={revalidate} icon={Icon.ArrowClockwise} />
              <Action title="Change Station" onAction={handleChangeStation} icon={Icon.Gear} />
            </ActionPanel>
          }
        />
      ) : trainData ? (
        <List.Section title={`${trainData.station_name} ${trainData.direction_symbol}`}>
          {trainData.upcoming_trains && trainData.upcoming_trains.length > 0 ? (
            trainData.upcoming_trains.map((train, i) => (
              <List.Item
                key={i}
                title={`${train.arrival_time_formatted}`}
                subtitle={train.route}
                accessories={[{ text: `${train.minutes_until} min` }, { text: `#${train.trip_id}` }]}
                actions={
                  <ActionPanel>
                    <Action title="Refresh" onAction={revalidate} icon={Icon.ArrowClockwise} />
                    <Action title="Change Station" onAction={handleChangeStation} icon={Icon.Gear} />
                  </ActionPanel>
                }
              />
            ))
          ) : (
            <List.EmptyView
              icon="🚆"
              title="No trains scheduled"
              description="There are no upcoming trains for this station at this time"
              actions={
                <ActionPanel>
                  <Action title="Refresh" onAction={revalidate} icon={Icon.ArrowClockwise} />
                  <Action title="Change Station" onAction={handleChangeStation} icon={Icon.Gear} />
                </ActionPanel>
              }
            />
          )}
        </List.Section>
      ) : (
        <List.EmptyView
          icon="🚆"
          title="Loading..."
          actions={
            <ActionPanel>
              <Action title="Change Station" onAction={handleChangeStation} icon={Icon.Gear} />
            </ActionPanel>
          }
        />
      )}
    </List>
  );
}

function StationPicker({ onSelect }: { onSelect: (stopId: string) => void }) {
  const [searchText, setSearchText] = useState("");
  const [selectedDirection, setSelectedDirection] = useState<"northbound" | "southbound" | null>(null);
  const [selectedStation, setSelectedStation] = useState<Station | null>(null);

  const { data: stations, isLoading } = useCachedPromise(async () => {
    return await listStations();
  });

  const filteredStations =
    stations?.filter((station) => station.name.toLowerCase().includes(searchText.toLowerCase())) || [];

  if (selectedStation) {
    // Show direction picker
    return (
      <List
        searchBarPlaceholder="Select direction..."
        onSearchTextChange={() => {}}
        navigationTitle={`Direction for ${selectedStation.name}`}
      >
        <List.Item
          title="Northbound ↑"
          subtitle={`Stop ID: ${selectedStation.northbound_stop_id}`}
          actions={
            <ActionPanel>
              <Action
                title="Select Northbound"
                onAction={() => onSelect(selectedStation.northbound_stop_id)}
                icon={Icon.ArrowUp}
              />
              <Action
                title="Back"
                onAction={() => setSelectedStation(null)}
                icon={Icon.ArrowLeft}
                shortcut={{ modifiers: ["cmd"], key: "backspace" }}
              />
            </ActionPanel>
          }
        />
        <List.Item
          title="Southbound ↓"
          subtitle={`Stop ID: ${selectedStation.southbound_stop_id}`}
          actions={
            <ActionPanel>
              <Action
                title="Select Southbound"
                onAction={() => onSelect(selectedStation.southbound_stop_id)}
                icon={Icon.ArrowDown}
              />
              <Action
                title="Back"
                onAction={() => setSelectedStation(null)}
                icon={Icon.ArrowLeft}
                shortcut={{ modifiers: ["cmd"], key: "backspace" }}
              />
            </ActionPanel>
          }
        />
      </List>
    );
  }

  return (
    <List
      isLoading={isLoading}
      searchBarPlaceholder="Search for a station..."
      onSearchTextChange={setSearchText}
      navigationTitle="Select a Caltrain Station"
    >
      {filteredStations.map((station) => (
        <List.Item
          key={station.name}
          title={station.name}
          subtitle={`NB: ${station.northbound_stop_id} | SB: ${station.southbound_stop_id}`}
          actions={
            <ActionPanel>
              <Action
                title="Select Station"
                onAction={() => setSelectedStation(station)}
                icon={Icon.ChevronRight}
              />
            </ActionPanel>
          }
        />
      ))}
    </List>
  );
}
