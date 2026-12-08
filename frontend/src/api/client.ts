export class APIError extends Error {
  public readonly response: Response;

  constructor(response: Response) {
    super(`${response.status} (${response.statusText})`);
    this.name = "APIError";
    this.response = response;
  }

  get status(): number {
    return this.response.status;
  }

  get statusText(): string {
    return this.response.statusText;
  }

  get url(): string {
    return this.response.url;
  }
}

export class NetworkError extends Error {
  constructor(
    message = "Network request failed",
    options?: { cause?: unknown },
  ) {
    super(message, options);
    this.name = "NetworkError";
  }
}

export async function request(
  input: RequestInfo | URL,
  init?: RequestInit,
): Promise<Response> {
  let res: Response;

  try {
    res = await fetch(input, init);
  } catch (cause) {
    throw new NetworkError("Network request failed", { cause });
  }

  if (!res.ok) {
    throw new APIError(res);
  }

  return res;
}

export type JSendResponse<T> = {
  status: "success";
  data: T;
};

export async function requestJSON<T>(
  path: string,
  init: RequestInit = {},
): Promise<T> {
  const headers = new Headers(init?.headers);
  if (!headers.has("Accept")) {
    headers.set("Accept", "application/json");
  }

  if (init?.body !== undefined && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const res = await request(path, { ...init, headers });
  if (res.status === 204 || res.headers.get("Content-Length") === "0") {
    return undefined as T;
  }

  return ((await res.json()) as JSendResponse<T>).data;
}
