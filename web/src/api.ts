export class APIError extends Error {
  code: string;
  status: number;
  details: unknown;
  traceId?: string;
  constructor(
    status: number,
    payload: {
      code?: string;
      message?: string;
      details?: unknown;
      traceId?: string;
    },
  ) {
    super(payload.message || "요청 처리에 실패했습니다.");
    this.name = "APIError";
    this.status = status;
    this.code = payload.code || "UNKNOWN_ERROR";
    this.details = payload.details;
    this.traceId = payload.traceId;
  }
}

export async function api<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const headers = new Headers(options.headers);
  if (options.body && !(options.body instanceof FormData))
    headers.set("Content-Type", "application/json");
  if (options.method && !["GET", "HEAD"].includes(options.method.toUpperCase()))
    headers.set("X-SSAK-Request", "1");
  const response = await fetch(path, {
    ...options,
    headers,
    credentials: "same-origin",
  });
  if (response.status === 401) {
    window.dispatchEvent(new Event("ssak:unauthorized"));
  }
  if (!response.ok) {
    let payload: {
      error?: {
        code?: string;
        message?: string;
        details?: unknown;
        traceId?: string;
      };
    } = {};
    try {
      payload = await response.json();
    } catch {
      /* empty error */
    }
    throw new APIError(response.status, payload.error || {});
  }
  if (response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}

export const jsonBody = (value: unknown) => JSON.stringify(value);
