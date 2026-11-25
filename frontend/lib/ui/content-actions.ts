import type { User } from "../api/types.js";
import { button, element, errorMessage, link, notice } from "../dom.js";
import { navigate } from "../navigation.js";
import { canManageContent } from "../permissions.js";

interface Actions {
  id: number;
  ownerID: number | null;
  kind: "post" | "track";
  editURL: string;
  listURL: string;
  remove: (id: number) => Promise<{ message: string }>;
  afterDelete?: () => void;
}

export async function contentActions(viewer: User, options: Actions): Promise<HTMLElement> {
  const root = element("div", "content-actions");
  if (!(await canManageContent(viewer, options.ownerID))) {
    return root;
  }
  const edit = link(`Edit ${options.kind}`, options.editURL, "button button-secondary button-small");
  edit.dataset.editContent = options.kind;
  const status = element("p", "notice content-action-status");
  status.setAttribute("role", "status");
  status.hidden = true;
  const remove = button(`Delete ${options.kind}`, () => {
    if (!confirm(`Delete this ${options.kind}? This cannot be undone.`)) {
      return;
    }
    remove.disabled = true;
    edit.setAttribute("aria-disabled", "true");
    void options.remove(options.id).then(async () => {
      options.afterDelete?.();
      if (root.isConnected) {
        await navigate(options.listURL);
      }
    }).catch((error: unknown) => {
      notice(status, errorMessage(error), "error");
      remove.disabled = false;
      edit.removeAttribute("aria-disabled");
    });
  }, "button button-secondary button-small danger");
  remove.dataset.deleteContent = options.kind;
  edit.addEventListener("click", (event) => {
    if (remove.disabled) {
      event.preventDefault();
    }
  });
  root.append(edit, remove, status);
  return root;
}
