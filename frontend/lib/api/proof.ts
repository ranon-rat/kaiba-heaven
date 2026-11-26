import { request } from "./base.js";
import { solveProof } from "../proof/solve.js";

export enum ProofIntention {
  Login = 0,
  ChangePassword = 1,
  PasswordRequest = 2,
}

interface Challenge {
  jwt_challenge: string;
  challenge_string: string;
  min_zeros: number;
}

export async function createProof(intention: ProofIntention, signal?: AbortSignal): Promise<string> {
  const challenge = await request<Challenge>("/proof-of-work/", {
    query: { intention }, public: true, signal,
  });
  if (typeof challenge.jwt_challenge !== "string" || !challenge.jwt_challenge) {
    throw new Error("The server returned an invalid verification challenge.");
  }
  const nonce = await solveProof(challenge.challenge_string, challenge.min_zeros, signal);
  const token = await request<string>("/proof-of-work/", {
    method: "POST",
    body: { jwt_challenge: challenge.jwt_challenge, Nonce: nonce },
    public: true, signal, response: "text",
  });
  if (typeof token !== "string" || !token.trim()) {
    throw new Error("The server returned an invalid verification token.");
  }
  return token.trim();
}
