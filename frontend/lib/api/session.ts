import { request } from "./base.js";

export function login(username: string, password: string): Promise<{ token: string }> {
  return request("/public/login", {
    method: "POST",
    body: { username, password },
    public: true,
  });
}

export function logout(): Promise<{ message: string }> {
  return request("/public/unlog", { method: "DELETE" });
}

export function requestPassword(username: string, newPassword: string): Promise<{ message: string }> {
  return request("/public/password-reset", {
    method: "POST",
    body: { username, new_password: newPassword },
    public: true,
  });
}
