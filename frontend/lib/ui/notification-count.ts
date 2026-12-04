import { getToken } from "../api/base.js";
import { unreadNotifications } from "../api/notifications.js";

let version = 0;

function showCount(count: number): void {
  for (const badge of document.querySelectorAll<HTMLElement>("[data-notification-count]")) {
    badge.textContent = String(count);
    badge.hidden = count === 0;
  }
  for (const link of document.querySelectorAll<HTMLAnchorElement>("[data-notifications-link]")) {
    link.classList.toggle("has-notifications", count > 0);
    link.setAttribute("aria-label", count > 0 ? `Notifications: ${count} unread` : "Notifications");
  }
}

export async function refreshNotificationCount(): Promise<number | null> {
  const current = ++version;
  const token = getToken();
  if (!token) {
    showCount(0);
    return null;
  }
  try {
    const result = await unreadNotifications();
    if (current === version && token === getToken()) {
      showCount(result.count);
      return result.count;
    }
  } catch {
    if (current === version && token === getToken()) {
      showCount(0);
    }
  }
  return null;
}
