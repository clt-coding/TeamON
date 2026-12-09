/**
 * Low-level client for the TeamON backend. Endpoint functions (auth.ts,
 * health.ts…) build on apiCall; components should use those, not fetch.
 */

/** Base URL of the API, e.g. "https://api.teamon.games". Set VITE_API_URL in .env.local. */
export const API_URL = (import.meta.env.VITE_API_URL ?? "http://localhost:8080").replace(/\/+$/, "");

/** Turns a path the API returned (e.g. "/api/v1/avatars/…") into a full URL for <img src>. */
export function apiUrl(path: string): string {
  return /^https?:\/\//i.test(path) ? path : `${API_URL}${path}`;
}

/** Error returned by the API: {"error": message, "code": code}. */
export class ApiError extends Error {
  readonly status: number;
  /** Machine-readable code, e.g. "invalid_code", "rate_limited", "network_error". */
  readonly code: string;
  /** For code "invalid_field": the invalid request field, e.g. "riotId". */
  readonly field: string | undefined;

  constructor(status: number, code: string, message: string, field?: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.field = field;
  }
}

// --- access token ---------------------------------------------------------------
// Kept only in memory (not localStorage) so a script injected into the page
// can't read it from storage. After a reload, call refresh(): the httpOnly
// refresh cookie restores the session.

let accessToken: string | null = null;

export function getAccessToken() {
  return accessToken;
}

export function setAccessToken(token: string | null) {
  accessToken = token;
}

// Called when an access token expires. auth.ts plugs in refresh(); it is a
// hook rather than an import so client.ts doesn't depend on auth.ts.
type RefreshHandler = () => Promise<unknown>;
let refreshHandler: RefreshHandler | null = null;
let refreshInFlight: Promise<boolean> | null = null;

export function setRefreshHandler(handler: RefreshHandler | null) {
  refreshHandler = handler;
}

/** Runs the refresh handler once even if many requests expire at the same time. */
function refreshAccessToken(): Promise<boolean> {
  if (!refreshHandler) return Promise.resolve(false);
  refreshInFlight ??= refreshHandler()
    .then(() => true)
    .catch(() => {
      setAccessToken(null);
      return false;
    })
    .finally(() => {
      refreshInFlight = null;
    });
  return refreshInFlight;
}

// --- apiCall --------------------------------------------------------------------

export type HttpMethod = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";

export interface ApiCallOptions {
  method?: HttpMethod;
  /** Sent as JSON; FormData is sent as it is (multipart/form-data, e.g. a file upload). */
  body?: unknown;
  /** Send the access token (default true). Off for public endpoints like login. */
  auth?: boolean;
  signal?: AbortSignal;
}

/**
 * Calls the API and returns the parsed JSON body (undefined for 204).
 * Throws ApiError for HTTP errors and network failures.
 *
 * With auth (the default), an expired access token is refreshed once and the
 * request retried, so callers never see "invalid_token" while a session lives.
 */
export async function apiCall<T>(path: string, options: ApiCallOptions = {}): Promise<T> {
  const { auth = true } = options;
  try {
    return await send<T>(path, options);
  } catch (err) {
    const expired = err instanceof ApiError && err.status === 401 && err.code === "invalid_token";
    if (auth && expired && (await refreshAccessToken())) {
      return send<T>(path, options);
    }
    throw err;
  }
}

async function send<T>(path: string, { method = "GET", body, auth = true, signal }: ApiCallOptions): Promise<T> {
  const form = body instanceof FormData;
  const headers: Record<string, string> = { Accept: "application/json" };
  // For FormData the browser sets Content-Type itself, with the boundary.
  if (body !== undefined && !form) headers["Content-Type"] = "application/json";
  if (auth && accessToken) headers.Authorization = `Bearer ${accessToken}`;

  let res: Response;
  try {
    res = await fetch(`${API_URL}${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : form ? body : JSON.stringify(body),
      // Sends and accepts the refresh cookie across localhost ports / subdomains.
      credentials: "include",
      signal,
    });
  } catch (err) {
    if (signal?.aborted) throw err;
    throw new ApiError(0, "network_error", "can't reach the server");
  }

  const data = await readJSON(res);
  if (!res.ok) {
    const error = data as { error?: unknown; code?: unknown; field?: unknown } | undefined;
    throw new ApiError(
      res.status,
      typeof error?.code === "string" ? error.code : `http_${res.status}`,
      typeof error?.error === "string" ? error.error : res.statusText || "request failed",
      typeof error?.field === "string" ? error.field : undefined,
    );
  }
  return data as T;
}

/** Parses a JSON body; undefined when it is empty or not JSON. */
async function readJSON(res: Response): Promise<unknown> {
  const text = await res.text();
  if (!text) return undefined;
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}
