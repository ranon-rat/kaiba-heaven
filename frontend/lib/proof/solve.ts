import type { Work, Solution } from "./worker.js";

export function solveProof(challenge: string, zeros: number, signal?: AbortSignal): Promise<string> {
  signal?.throwIfAborted();
  if (!globalThis.crypto?.subtle) {
    return Promise.reject(new Error("Verification requires HTTPS or localhost."));
  }
  if (typeof challenge !== "string" || !challenge || !Number.isInteger(zeros) || zeros < 0 || zeros > 64) {
    return Promise.reject(new Error("The server returned an invalid verification challenge."));
  }
  return new Promise((resolve, reject) => {
    const worker = new Worker(new URL("./worker.js", import.meta.url), { type: "module" });
    const timeout = window.setTimeout(() => {
      fail(new Error("Verification took too long. Please try again."));
    }, 4 * 60 * 1000);

    function cleanup(): void {
      worker.terminate();
      window.clearTimeout(timeout);
      signal?.removeEventListener("abort", abort);
    }

    function fail(error: Error): void {
      cleanup();
      reject(error);
    }

    function abort(): void {
      fail(new DOMException("Verification cancelled.", "AbortError"));
    }

    signal?.addEventListener("abort", abort, { once: true });
    worker.onmessage = (event: MessageEvent<Solution | { error: string }>) => {
      if ("error" in event.data) {
        fail(new Error(event.data.error));
      } else {
        cleanup();
        resolve(event.data.nonce);
      }
    };
    worker.onerror = (event) => {
      event.preventDefault();
      fail(new Error("Verification failed. Please try again."));
    };
    worker.postMessage({ challenge, zeros } satisfies Work);
  });
}
