import { request, type Query } from "./base.js";
import type { User } from "./types.js";

export function me(): Promise<User> {
  return request("/users/me");
}

export function getUser(id: number): Promise<User> {
  return request("/users/individual", { query: { id } });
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

export function changePassword(userID: number, newPassword: string): Promise<{ message: string }> {
  return request("/users/password-change", {
    method: "PUT",
    body: { user_id: userID, new_password: newPassword },
  });
}
