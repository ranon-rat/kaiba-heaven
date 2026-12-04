export const tokenKey = "kaiba.token";

type QueryValue = string | number | boolean | string[] | undefined;
export type Query = Record<string, QueryValue>;

interface Options {
  method?: "GET" | "POST" | "PUT" | "DELETE";
  body?: unknown;
  query?: Query;
  public?: boolean;
  signal?: AbortSignal;
  proof?: string;
  response?: "text";
}

export function getToken(): string | null {
  return localStorage.getItem(tokenKey);
}

export function setToken(token: string): void {
  localStorage.setItem(tokenKey, token);
}

export function clearToken(): void {
  localStorage.removeItem(tokenKey);
}

export function endpoint(path: string, query: Query = {}): string {
  const url = new URL(path, location.origin);
  for (const [key, value] of Object.entries(query)) {
    if (value === undefined || value === "") {
      continue;
    }
    if (Array.isArray(value)) {
      for (const item of value) {
        url.searchParams.append(key, item);
      }
    } else {
      url.searchParams.set(key, String(value));
    }
  }
  return url.pathname + url.search;
}

function messageFrom(value: unknown): string | null {
  if (typeof value !== "object" || value === null || !("message" in value)) {
    return null;
  }
  return typeof value.message === "string" ? value.message : null;
}

export async function request<T>(path: string, options: Options = {}): Promise<T> {
  const headers = new Headers({ Accept: "application/json" });
  if (options.proof) {
    headers.set("X-Proof-Of-Work", `Bearer ${options.proof}`);
  }
  const token = getToken();
  if (!options.public && token) {
    headers.set("Authorization", `Bearer ${token}`);
  }
  let body: BodyInit | undefined;
  if (options.body instanceof FormData) {
    body = options.body;
  } else if (options.body !== undefined) {
    headers.set("Content-Type", "application/json");
    body = JSON.stringify(options.body);
  }
  const response = await fetch(endpoint(path, options.query), {
    method: options.method ?? "GET",
    headers,
    body,
    signal: options.signal,
    cache: "no-store",
  });
  const contentType = response.headers.get("Content-Type") ?? "";
  let result: unknown;
  if (contentType.includes("application/json")) {
    result = await response.json();
  } else if (options.response === "text" && response.ok && contentType.includes("text/plain")) {
    result = await response.text();
  } else {
    throw new Error("The API returned an unexpected response. Please try again.");
  }
  if (!response.ok) {
    if (response.status === 401 && !options.public && token && token === getToken()) document.dispatchEvent(new Event("auth:expired"));
    throw Object.assign(new Error(messageFrom(result) ?? `Request failed (${response.status}).`), { status: response.status });
  }
  return result as T;
}

// Fetch the bytes once; callers can retain the Blob without sharing revocable URLs.
export async function mediaBlob(path: string, signal?: AbortSignal): Promise<Blob> {
  const url = new URL(path, location.origin);
  if (!["http:", "https:"].includes(url.protocol)) throw new Error("Unsupported media URL.");
  const headers = new Headers();
  if (url.origin === location.origin && (url.pathname.startsWith("/uploads/") || url.pathname.startsWith("/music/"))) {
    const token = getToken();
    if (token) headers.set("Authorization", `Bearer ${token}`);
  }
  const response = await fetch(url, { headers, signal, cache: "no-store" });
  if (!response.ok) throw new Error("This media file could not be loaded.");
  return response.blob();
}

// Protected files need the same Authorization header as JSON requests.
export async function mediaURL(path: string, signal?: AbortSignal): Promise<string> {
  const url = new URL(path, location.origin);
  if (!["http:", "https:"].includes(url.protocol)) throw new Error("Unsupported media URL.");
  if (url.origin !== location.origin || (!url.pathname.startsWith("/uploads/") && !url.pathname.startsWith("/music/"))) return url.href;
  return URL.createObjectURL(await mediaBlob(path, signal));
}
