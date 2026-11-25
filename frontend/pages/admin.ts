import { Role } from "../lib/api/roles.js";
import { deleteCatkey, getCatkeys } from "../lib/api/catkeys.js";
import { approveRequest, getRequests, rejectRequest } from "../lib/api/password-resets.js";
import type { User } from "../lib/api/types.js";
import { button, dateLabel, element, errorMessage, find, formValue, notice } from "../lib/dom.js";

export async function mountCatkeys(viewer: User): Promise<void> {
  const root = find<HTMLElement>("#catkey-list");
  const status = find<HTMLElement>("#catkey-status");
  const items = await getCatkeys() ?? [];
  if (!root.isConnected) {
    return;
  }
  root.replaceChildren();
  for (const key of items) {
    const row = element("div", "data-row");
    row.append(element("span", "muted mono small", `#${String(key.id).padStart(3, "0")}`));
    row.append(element("span", "data-row-title", key.content));
    row.append(element("span", `tag ${key.is_keyword ? "tag-keyword" : "tag-category"}`, key.is_keyword ? "Keyword" : "Category"));
    if (viewer.role_id === Role.Superadmin) {
      const remove = button("Delete", () => {
        if (!confirm(`Delete "${key.content}"? It will also be removed from tagged music and posts.`)) {
          return;
        }
        remove.disabled = true;
        status.hidden = true;
        void deleteCatkey(key.id).then(() => {
          row.remove();
          if (!root.children.length) {
            root.append(element("p", "empty-state", "No categories or keywords yet."));
          }
          notice(status, "Label deleted.", "success");
        }).catch((error: unknown) => {
          notice(status, errorMessage(error), "error");
          remove.disabled = false;
        });
      }, "button button-secondary button-small danger");
      remove.dataset.deleteCatkey = String(key.id);
      row.append(remove);
    }
    root.append(row);
  }
  if (!items.length) {
    root.append(element("p", "empty-state", "No categories or keywords yet."));
  }
}

export function mountRequests(viewer: User): void {
  const form = find<HTMLFormElement>("#requests-form");
  const root = find<HTMLElement>("#requests-list");
  const status = find<HTMLElement>("#requests-status");
  let version = 0;
  async function load(): Promise<void> {
    const currentVersion = ++version;
    notice(status, "Loading requests…");
    try {
      const requests = await getRequests(formValue(form, "search")) ?? [];
      if (currentVersion !== version || !root.isConnected) {
        return;
      }
      root.replaceChildren();
      status.hidden = requests.length > 0;
      if (!requests.length) {
        notice(status, "No pending password requests.");
      }
      for (const item of requests) {
        const row = element("article", "request-row");
        const info = element("div");
        info.append(element("h2", "", `@${item.username}`), element("p", "muted small", `Expires ${dateLabel(item.expires_at)}`));
        const actions = element("div", "card-actions");
        const action = (approve: boolean): void => {
          if (!confirm(`${approve ? "Approve" : "Reject"} the password request for @${item.username}?`)) {
            return;
          }
          for (const control of actions.querySelectorAll("button")) {
            control.disabled = true;
          }
          const operation = approve ? approveRequest : rejectRequest;
          void operation(item.id).then(load).catch((error: unknown) => {
            notice(status, errorMessage(error), "error");
            for (const control of actions.querySelectorAll("button")) {
              control.disabled = false;
            }
          });
        };
        const approve = button("Approve", () => {
          action(true);
        }, "button button-small");
        approve.disabled = item.user_id === viewer.id;
        if (approve.disabled) {
          approve.title = "You cannot approve your own request.";
        }
        actions.append(approve, button("Reject", () => {
          action(false);
        }, "button button-secondary button-small"));
        row.append(info, actions);
        root.append(row);
      }
    } catch (error) {
      notice(status, errorMessage(error), "error");
    }
  }
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    void load();
  });
  void load();
}
