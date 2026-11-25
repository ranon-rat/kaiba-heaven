import { request } from "./base.js";
import type { PasswordRequest } from "./types.js";

export function getRequests(search: string): Promise<PasswordRequest[] | null> {
  return request("/password-resets/", { query: { search } });
}

export function approveRequest(id: number): Promise<{ message: string }> {
  return request("/password-resets/validate", { query: { id } });
}

export function rejectRequest(id: number): Promise<{ message: string }> {
  return request("/password-resets/delete", { method: "DELETE", query: { id } });
}
