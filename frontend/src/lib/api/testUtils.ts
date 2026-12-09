import { vi } from "vitest";

/** A fetch Response with a JSON body (or an empty one when body is undefined). */
export function jsonResponse(status: number, body?: unknown) {
  return new Response(body === undefined ? null : JSON.stringify(body), {
    status,
    headers: body === undefined ? {} : { "Content-Type": "application/json" },
  });
}

/** Replaces global fetch with a mock answering with the given responses in order. */
export function mockFetch(...responses: Array<Response | Error | DOMException>) {
  const fn = vi.fn<typeof fetch>();
  for (const r of responses) {
    if (r instanceof Response) fn.mockResolvedValueOnce(r);
    else fn.mockRejectedValueOnce(r);
  }
  vi.stubGlobal("fetch", fn);
  return fn;
}

/** The parsed [url, init] of the n-th fetch call. */
export function fetchCall(fn: ReturnType<typeof mockFetch>, n = 0) {
  const [url, init = {}] = fn.mock.calls[n];
  return {
    url: String(url),
    method: init.method,
    headers: init.headers as Record<string, string>,
    body: typeof init.body === "string" ? JSON.parse(init.body) : undefined,
    form: init.body instanceof FormData ? init.body : undefined,
    credentials: init.credentials,
  };
}
