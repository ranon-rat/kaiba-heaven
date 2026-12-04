import { getToken } from "./api/base.js";

export function connectMessages(path: string, onEvent: (value: unknown) => void): () => void {
  const token = getToken();
  if (!token) {
    return () => undefined;
  }
  const url = new URL(path, location.origin);
  url.protocol = location.protocol === "https:" ? "wss:" : "ws:";
  url.searchParams.set("token", token);

  let socket: WebSocket | null = null;
  let retry: number | undefined;
  let closed = false;

  const open = (): void => {
    socket = new WebSocket(url);
    socket.addEventListener("message", (event) => {
      try {
        onEvent(JSON.parse(String(event.data)));
      } catch {
        // Ignore malformed frames.
      }
    });
    socket.addEventListener("close", () => {
      if (!closed) {
        retry = window.setTimeout(open, 3000);
      }
    });
    socket.addEventListener("error", () => {
      socket?.close();
    });
  };

  open();
  return () => {
    closed = true;
    if (retry !== undefined) {
      window.clearTimeout(retry);
    }
    socket?.close();
  };
}
