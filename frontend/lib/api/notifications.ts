import { request, type Query } from "./base.js";

export interface Notification {
  id: number;
  user_id: number;
  content: string;
  redirect_to: string;
  created_at: string;
  seen: boolean;
}

export function searchNotifications(query: Query, signal?: AbortSignal): Promise<Notification[] | null> {
  return request("/notifications/search", { query, signal });
}

export function unreadNotifications(): Promise<{ count: number }> {
  return request("/notifications/not-seen");
}

export function markAllSeen(signal?: AbortSignal): Promise<{ message: string }> {
  return request("/notifications/make-seen", { method: "PUT", signal });
}

export function deleteAllNotifications(signal?: AbortSignal): Promise<{ message: string }> {
  return request("/notifications/delete-all", { method: "DELETE", signal });
}

export function markNotificationsSeen(ids: number[], signal?: AbortSignal): Promise<{ message: string }> {
  return request("/notifications/seen", { method: "PUT", body: { ids }, signal });
}
