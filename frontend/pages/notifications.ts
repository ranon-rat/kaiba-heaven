import { deleteAllNotifications, markAllSeen, searchNotifications, type Notification } from "../lib/api/notifications.js";
import { dateLabel, element, errorMessage, find, formValue, link, notice } from "../lib/dom.js";
import { pageSignal } from "../lib/page-signal.js";
import { refreshNotificationCount } from "../lib/ui/notification-count.js";
import { setupSearch } from "../lib/ui/search.js";

function notificationRow(item: Notification): HTMLElement {
  let row: HTMLElement = element("article", "notification-row");
  try {
    const destination = new URL(item.redirect_to, location.origin);
    if (destination.origin === location.origin && destination.pathname.endsWith(".html")) {
      row = link("", destination.pathname + destination.search + destination.hash, "notification-row");
    }
  } catch {
    // Keep the message readable when its destination is unavailable.
  }
  row.dataset.notificationId = String(item.id);
  row.dataset.seen = String(item.seen);
  row.append(element("p", "notification-message", item.content));
  const meta = element("div", "notification-meta muted small");
  const time = element("time", "", dateLabel(item.created_at));
  time.dateTime = item.created_at;
  meta.append(element("span", item.seen ? "" : "red", item.seen ? "Seen" : "Unread"), time);
  row.append(meta);
  return row;
}

export function mountNotifications(): void {
  const form = find<HTMLFormElement>("#notifications-form");
  const status = find<HTMLElement>("#notifications-status");
  const seen = find<HTMLButtonElement>("#notifications-mark-seen");
  const remove = find<HTMLButtonElement>("#notifications-delete-all");
  const signal = pageSignal();
  let updating = false;

  setupSearch<Notification>(form, async (page) => {
    const filter = formValue(form, "seen");
    const items = await searchNotifications({
      search: formValue(form, "search"),
      seen: filter === "" ? undefined : filter === "true",
      page,
    }, signal) ?? [];
    return { items, hasMore: items.length === 18 };
  }, notificationRow);

  async function update(deleting: boolean): Promise<void> {
    if (updating || (deleting && !confirm("Delete all your notifications?"))) {
      return;
    }
    updating = true;
    seen.disabled = true;
    remove.disabled = true;
    status.hidden = true;
    try {
      if (deleting) {
        await deleteAllNotifications(signal);
      } else {
        await markAllSeen(signal);
      }
      if (!form.isConnected) {
        return;
      }
      form.requestSubmit();
      await refreshNotificationCount();
      notice(status, deleting ? "Notifications deleted." : "All notifications marked as seen.", "success");
    } catch (error) {
      if (form.isConnected) {
        notice(status, errorMessage(error), "error");
      }
    } finally {
      updating = false;
      seen.disabled = false;
      remove.disabled = false;
    }
  }

  seen.addEventListener("click", () => {
    void update(false);
  });
  remove.addEventListener("click", () => {
    void update(true);
  });
}
