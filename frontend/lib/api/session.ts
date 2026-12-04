import { request } from "./base.js";
import type { KeyInfo } from "./types.js";
import { createProof, ProofIntention } from "./proof.js";

export interface LoginAnswer {
  token: string;
  key_info: KeyInfo;
}

export async function login(username: string, password: string, signal?: AbortSignal): Promise<LoginAnswer> {
  const proof = await createProof(ProofIntention.Login, signal);
  return request("/public/login", {
    method: "POST",
    body: { username, password },
    public: true,
    proof, signal,
  });
}

export function logout(): Promise<{ message: string }> {
  return request("/public/unlog", { method: "DELETE" });
}

export async function requestPassword(username: string, newPassword: string, signal?: AbortSignal): Promise<{ message: string }> {
  const proof = await createProof(ProofIntention.PasswordRequest, signal);
  return request("/public/password-reset", {
    method: "POST",
    body: { username, new_password: newPassword },
    public: true,
    proof, signal,
  });
}
