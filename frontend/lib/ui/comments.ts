import { Role } from "../api/roles.js";
import type { Comment, User } from "../api/types.js";
import { getUser } from "../api/users.js";
import { button, dateLabel, element, errorMessage, find, formValue, link, notice, submit } from "../dom.js";
import { markdown } from "../markdown.js";

interface CommentAPI {
  list: (id: number) => Promise<Comment[] | null>;
  add: (id: number, content: string) => Promise<{ message: string }>;
  remove: (id: number) => Promise<{ message: string }>;
}

export async function setupComments(id: number, viewer: User, api: CommentAPI): Promise<void> {
  const root = find<HTMLElement>("#comments-list");
  const status = find<HTMLElement>("#comments-status");
  const form = find<HTMLFormElement>("#comment-form");

  async function load(): Promise<void> {
    notice(status, "Loading replies…");
    try {
      const comments = await api.list(id) ?? [];
      if (!root.isConnected) {
        return;
      }
      root.replaceChildren();
      notice(status, "No replies yet. Start the conversation.");
      status.hidden = comments.length > 0;
      for (const comment of comments) {
        const row = element("article", "comment");
        const header = element("div", "comment-meta");
        header.append(element("span", "comment-number", `#${comment.id}`));
        if (comment.user_id) {
          header.append(link(comment.username ?? "Member", `/users/profile.html?id=${comment.user_id}`, "author"));
        } else {
          header.append(element("span", "author", "Deleted member"));
        }
        header.append(element("span", "muted small", dateLabel(comment.created_at)));
        const body = element("div", "markdown comment-body");
        body.append(markdown(comment.content));
        row.append(header, body);
        root.append(row);
        let allowed = viewer.role_id === Role.Superadmin || viewer.id === comment.user_id;
        if (viewer.role_id === Role.Admin && !allowed) {
          if (comment.user_id === null) {
            allowed = true;
          } else {
            try {
              allowed = (await getUser(comment.user_id)).role_id === Role.Normal;
            } catch {
              allowed = false;
            }
          }
        }
        if (allowed) {
          const remove = button("Delete reply", () => {
            if (!confirm("Delete this reply?")) {
              return;
            }
            remove.disabled = true;
            void api.remove(comment.id).then(load).catch((error: unknown) => {
              notice(status, errorMessage(error), "error");
              remove.disabled = false;
            });
          }, "text-button danger small");
          header.append(remove);
        }
      }
    } catch (error) {
      notice(status, errorMessage(error), "error");
    }
  }

  form.addEventListener("submit", (event) => {
    event.preventDefault();
    void submit(form, status, async () => {
      await api.add(id, formValue(form, "content"));
      form.reset();
      await load();
    });
  });
  await load();
}
