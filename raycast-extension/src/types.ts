export interface TrainData {
  station_name: string;
  stop_id: string;
  direction: string;
  direction_symbol: string;
  next_train: NextTrain | null;
  upcoming_trains: NextTrain[];
  last_updated: string;
  error: string | null;
}

export interface NextTrain {
  trip_id: string;
  route: string;
  arrival_time: string;
  arrival_time_formatted: string;
  minutes_until: number;
}

export interface Station {
  name: string;
  northbound_stop_id: string;
  southbound_stop_id: string;
}
