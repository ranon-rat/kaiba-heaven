import { sha256Hex } from "./sha256.js";

export interface Work {
  challenge: string;
  zeros: number;
}

export interface Solution {
  nonce: string;
}

self.addEventListener("message", (event: MessageEvent<Work>) => {
  void solve(event.data).catch(() => {
    self.postMessage({ error: "Verification failed. Please try again." });
  });
});

async function solve({ challenge, zeros }: Work): Promise<void> {
  const prefix = "0".repeat(zeros);
  for (let nonce = 0; nonce <= Number.MAX_SAFE_INTEGER; nonce++) {
    const value = String(nonce);
    const hash = await sha256Hex(challenge + value);
    if (hash.startsWith(prefix)) {
      self.postMessage({ nonce: value } satisfies Solution);
      return;
    }
  }
  throw new Error("No solution found.");
}
