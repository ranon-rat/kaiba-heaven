import { deleteAllNotifications, markAllSeen, markNotificationsSeen, searchNotifications, type Notification } from "../lib/api/notifications.js";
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
  let savingViewed = false;
  const pending = new Set<number>();
  const pages = new Map<number, Notification[]>();
  let searchVersion = 0;
  form.addEventListener("submit", () => {
    pages.clear();
    searchVersion += 1;
  });
  const viewing = new Map<HTMLElement, number>();
  let batchTimer: number | undefined;

  const observer = new IntersectionObserver((entries) => {
    for (const entry of entries) {
      const row = entry.target as HTMLElement;
      const timer = viewing.get(row);
      if (!entry.isIntersecting || entry.intersectionRatio < .6 || document.hidden || row.dataset.seen === "true") {
        if (timer !== undefined) window.clearTimeout(timer);
        viewing.delete(row);
      } else if (timer === undefined) {
        viewing.set(row, window.setTimeout(() => {
          viewing.delete(row);
          if (!row.isConnected || document.hidden || signal.aborted) return;
          pending.add(Number(row.dataset.notificationId));
          observer.unobserve(row);
          scheduleViewed();
        }, 600));
      }
    }
  }, { threshold: [.6] });

  function scheduleViewed(): void {
    if (batchTimer === undefined && pending.size && !signal.aborted) {
      batchTimer = window.setTimeout(() => {
        batchTimer = undefined;
        void saveViewed();
      }, 150);
    }
  }

  async function saveViewed(): Promise<void> {
    if (updating || savingViewed || document.hidden || !pending.size || signal.aborted) return;
    const ids = [...pending].slice(0, 100);
    savingViewed = true;
    let saved = false;
    try {
      await markNotificationsSeen(ids, signal);
      if (signal.aborted) return;
      saved = true;
      for (const id of ids) {
        pending.delete(id);
        for (const items of pages.values()) {
          const item = items.find((item) => item.id === id);
          if (item) item.seen = true;
        }
        const row = document.querySelector<HTMLElement>(`[data-notification-id="${id}"]`);
        if (row) {
          row.dataset.seen = "true";
          const label = find<HTMLElement>(".notification-meta span", row);
          label.textContent = "Seen";
          label.classList.remove("red");
        }
      }
      // Keep the rows in place: removing them shifts unread pagination and
      // can skip notifications that have never reached the viewport.
      const remaining = await refreshNotificationCount();
      if (!signal.aborted) notice(status, remaining === 0 ? "All notifications marked as seen." : "Viewed notifications marked as seen.", "success");
    } catch (error) {
      if (!signal.aborted) notice(status, errorMessage(error), "error");
    } finally {
      savingViewed = false;
      if (saved) scheduleViewed();
    }
  }

  function visibilityChanged(): void {
    if (document.hidden) {
      for (const timer of viewing.values()) window.clearTimeout(timer);
      viewing.clear();
    } else {
      // Recheck visible rows after returning to the tab.
      observer.disconnect();
      for (const row of document.querySelectorAll<HTMLElement>('.notification-row[data-seen="false"]')) observer.observe(row);
      scheduleViewed();
    }
  }
  document.addEventListener("visibilitychange", visibilityChanged);
  signal.addEventListener("abort", () => {
    observer.disconnect();
    for (const timer of viewing.values()) window.clearTimeout(timer);
    if (batchTimer !== undefined) window.clearTimeout(batchTimer);
    document.removeEventListener("visibilitychange", visibilityChanged);
  }, { once: true });

  setupSearch<Notification>(form, async (page) => {
    const loadVersion = searchVersion;
    let items = pages.get(page);
    const filter = formValue(form, "seen");
    if (!items) {
      // Acknowledged rows leave the unread filter. Cache earlier pages and
      // continue after the last loaded ID so pagination cannot skip rows.
      const previous = pages.get(page - 1);
      items = await searchNotifications({
        search: formValue(form, "search"),
        seen: filter === "" ? undefined : filter === "true",
        page: filter === "false" ? 1 : page,
        "after-id": filter === "false" && previous?.length ? previous[previous.length - 1]!.id : undefined,
      }, signal) ?? [];
      if (!signal.aborted && loadVersion === searchVersion) pages.set(page, items);
    }
    return { items, hasMore: items.length === 18 };
  }, (item) => {
    const row = notificationRow(item);
    if (!item.seen) observer.observe(row);
    return row;
  });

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
      pending.clear();
      form.requestSubmit();
      await refreshNotificationCount();
      notice(status, deleting ? "Notifications deleted." : "All notifications marked as seen.", "success");
    } catch (error) {
      if (form.isConnected) {
        notice(status, errorMessage(error), "error");
      }
    } finally {
      updating = false;
      scheduleViewed();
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
