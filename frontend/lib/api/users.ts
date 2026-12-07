import { request, type Query } from "./base.js";
import type { KeyInfo, User } from "./types.js";
import { createProof, ProofIntention } from "./proof.js";

export function me(): Promise<User> {
  return request("/users/me");
}

export function getUser(id: number): Promise<User> {
  return request("/users/individual", { query: { id } });
}

export function getKeyInfo(): Promise<KeyInfo> {
  return request("/users/key-info");
}

export function saveKeyInfo(body: { public_key: string; encrypted_private_key: string }): Promise<{ message: string }> {
  return request("/users/key-info", { method: "PUT", body });
}

export function searchUsers(query: Query): Promise<{ users: User[] | null; hasMore: boolean }> {
  return request("/users/search", { query });
}

export function saveUser(body: FormData, isNew: boolean): Promise<{ id?: number }> {
  return request(isNew ? "/users/new-user" : "/users/individual", {
    method: isNew ? "POST" : "PUT",
    body,
  });
}

export function disableUser(id: number, disable: boolean): Promise<{ message: string }> {
  return request("/users/disable", { method: "POST", body: { id, disable } });
}

// For your own account pass currentPassword and the private-key backup
// re-encrypted with the new password; without the backup the server removes
// the keypair. Changing someone else's password always removes theirs.
export async function changePassword(
  userID: number,
  newPassword: string,
  signal?: AbortSignal,
  own?: { currentPassword: string; encryptedPrivateKey: string | null },
): Promise<{ message: string }> {
  const proof = await createProof(ProofIntention.ChangePassword, signal);
  return request("/users/password-change", {
    method: "PUT",
    body: {
      user_id: userID,
      new_password: newPassword,
      current_password: own?.currentPassword,
      encrypted_private_key: own?.encryptedPrivateKey ?? undefined,
    },
    proof, signal,
  });
}
