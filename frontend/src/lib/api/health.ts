import { ApiError, apiCall } from "./client";
import type { HealthResponse } from "./types";

/**
 * Checks the API and its database. Resolves for both "up" (200) and
 * "database down" (503); throws ApiError only when the API can't be reached.
 */
export async function getHealth(signal?: AbortSignal): Promise<HealthResponse> {
  try {
    return await apiCall<HealthResponse>("/api/v1/health", { auth: false, signal });
  } catch (err) {
    if (err instanceof ApiError && err.status === 503) {
      return { status: "error", database: "unreachable" };
    }
    throw err;
  }
}
