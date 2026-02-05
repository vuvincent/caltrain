import { execSync } from "child_process";
import { environment } from "@raycast/api";
import path from "path";
import { TrainData, Station } from "./types";

const BACKEND_PATH = path.join(environment.assetsPath, "caltrain-backend");

export async function fetchTrainData(stopId?: string | null): Promise<TrainData> {
  try {
    const args = stopId ? `--stop-id ${stopId}` : "";
    const output = execSync(`"${BACKEND_PATH}" ${args}`, {
      encoding: "utf-8",
      maxBuffer: 10 * 1024 * 1024, // 10MB buffer
    });
    const data = JSON.parse(output) as TrainData;

    // If there's an error in the response, throw it
    if (data.error) {
      throw new Error(data.error);
    }

    return data;
  } catch (error) {
    // Check if it's a JSON parse error or execution error
    if (error instanceof SyntaxError) {
      throw new Error("Failed to parse train data");
    }

    // If the error already has a message, use it
    if (error instanceof Error) {
      throw error;
    }

    throw new Error("Failed to fetch train data");
  }
}

export async function listStations(): Promise<Station[]> {
  try {
    const output = execSync(`"${BACKEND_PATH}" --list-stations`, {
      encoding: "utf-8",
      maxBuffer: 10 * 1024 * 1024,
    });
    return JSON.parse(output) as Station[];
  } catch (error) {
    console.error("Error listing stations:", error);
    throw new Error("Failed to list stations");
  }
}

export async function saveStation(stopId: string): Promise<void> {
  try {
    execSync(`"${BACKEND_PATH}" --save-station ${stopId}`, {
      encoding: "utf-8",
    });
  } catch (error) {
    console.error("Error saving station:", error);
    throw new Error("Failed to save station");
  }
}
