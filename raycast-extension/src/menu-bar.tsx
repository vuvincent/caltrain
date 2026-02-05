import { MenuBarExtra, Icon, launchCommand, LaunchType } from "@raycast/api";
import { useCachedPromise } from "@raycast/utils";
import { fetchTrainData } from "./api";

async function openViewTrainsCommand() {
  await launchCommand({ name: "view-trains", type: LaunchType.UserInitiated });
}

export default function Command() {
  const { data, isLoading, error, revalidate } = useCachedPromise(
    async () => {
      try {
        return await fetchTrainData();
      } catch (err) {
        // Return null if there's an error (like no config)
        return null;
      }
    },
    [],
    {
      initialData: null,
    }
  );

  // Display in menu bar
  const menuBarTitle = data?.next_train ? `${data.next_train.minutes_until}m` : "—";

  const tooltip = data
    ? `${data.station_name} ${data.direction_symbol} - Next: ${data.next_train?.arrival_time_formatted || "No trains"}`
    : "Caltrain - Not configured";

  return (
    <MenuBarExtra icon="🚆" title={menuBarTitle} tooltip={tooltip} isLoading={isLoading}>
      {error ? (
        <>
          <MenuBarExtra.Item title="Error loading trains" />
          <MenuBarExtra.Item title={error.message} />
          <MenuBarExtra.Section>
            <MenuBarExtra.Item title="Retry" icon={Icon.ArrowClockwise} onAction={revalidate} />
          </MenuBarExtra.Section>
        </>
      ) : data ? (
        <>
          <MenuBarExtra.Item title={`${data.station_name} ${data.direction_symbol}`} />
          <MenuBarExtra.Section title="Upcoming Trains">
            {data.upcoming_trains && data.upcoming_trains.length > 0 ? (
              data.upcoming_trains.map((train, i) => (
                <MenuBarExtra.Item
                  key={i}
                  title={`${train.arrival_time_formatted} (${train.minutes_until}m)`}
                  subtitle={train.route}
                />
              ))
            ) : (
              <MenuBarExtra.Item title="No trains scheduled" />
            )}
          </MenuBarExtra.Section>
          <MenuBarExtra.Section>
            <MenuBarExtra.Item title="Refresh" icon={Icon.ArrowClockwise} onAction={revalidate} />
            <MenuBarExtra.Item
              title="Change Station..."
              icon={Icon.Gear}
              onAction={openViewTrainsCommand}
            />
          </MenuBarExtra.Section>
        </>
      ) : (
        <>
          <MenuBarExtra.Item title="Station Not Configured" />
          <MenuBarExtra.Section>
            <MenuBarExtra.Item
              title="Configure Station..."
              icon={Icon.Gear}
              onAction={openViewTrainsCommand}
            />
          </MenuBarExtra.Section>
        </>
      )}
    </MenuBarExtra>
  );
}
