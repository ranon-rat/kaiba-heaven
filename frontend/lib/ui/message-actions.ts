import * as api from "../api/messages.js";
import type { Message } from "../api/messages.js";
import { button, element, errorMessage, formValue, notice, submit } from "../dom.js";

interface MessageActionsOptions {
  canEdit?: boolean;
  read(): Promise<string>;
  encode(content: string): Promise<string>;
  changed(message: Message): void;
  removed(id: number): void;
}

export function messageActions(message: Message, options: MessageActionsOptions): {
  root: HTMLElement;
  removeFile(id: number, name: string): Promise<void>;
} {
  const root = element("div", "message-actions");
  const toolbar = element("div", "message-action-buttons");
  const status = element("p", "notice message-action-status");
  status.hidden = true;
  status.setAttribute("role", "status");
  let busy = false;
  const form = element("form", "message-edit-form");
  form.hidden = true;
  const label = element("label");
  label.append(element("span", "field-label", "Edit message"));
  const textarea = element("textarea");
  textarea.name = "content";
  textarea.rows = 4;
  label.append(textarea);
  const footer = element("div", "message-edit-actions");
  const save = element("button", "button button-small", "Save changes");
  save.type = "submit";
  const cancel = button("Cancel", () => {
    if (busy) return;
    form.hidden = true;
    toolbar.hidden = false;
    status.hidden = true;
    edit.focus();
  }, "button button-small button-secondary");
  footer.append(cancel, save);
  form.append(label, footer);

  function setBusy(value: boolean): void {
    busy = value;
    for (const control of [edit, remove, save, cancel]) control.disabled = value;
    textarea.readOnly = value;
  }
  const edit = button("Edit", () => {
    if (busy || options.canEdit === false) return;
    setBusy(true);
    status.hidden = true;
    void options.read().then((content) => {
      if (!root.isConnected) return;
      textarea.value = content;
      toolbar.hidden = true;
      form.hidden = false;
      textarea.focus();
      textarea.setSelectionRange(content.length, content.length);
    }).catch((error: unknown) => notice(status, errorMessage(error), "error"))
      .finally(() => setBusy(false));
  }, "text-button message-edit-button");
  const remove = button("Delete", () => {
    if (busy || !confirm("Delete this message and all its attachments?")) return;
    setBusy(true);
    status.hidden = true;
    void api.deleteMessage(message.id).then(() => {
      if (root.isConnected) options.removed(message.id);
    }).catch((error: unknown) => notice(status, errorMessage(error), "error"))
      .finally(() => setBusy(false));
  }, "text-button danger message-delete-button");
  if (options.canEdit !== false) toolbar.append(edit);
  toolbar.append(remove);
  form.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && !busy) { event.preventDefault(); cancel.click(); }
  });
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    if (busy || options.canEdit === false) return;
    void submit(form, status, async () => {
      const content = formValue(form, "content");
      if (!content && !message.files_ids) throw new Error("Write a message or keep at least one attachment.");
      setBusy(true);
      try {
        const encoded = content ? await options.encode(content) : "";
        const saved = await api.editMessage(message.id, encoded);
        if (root.isConnected) options.changed(saved.message_data);
      } finally { setBusy(false); }
    });
  });
  root.append(toolbar);
  if (options.canEdit !== false) root.append(form);
  root.append(status);
  return {
    root,
    async removeFile(id, name) {
      if (busy || options.canEdit === false || !confirm(`Remove ${name}?`)) return;
      setBusy(true);
      status.hidden = true;
      try {
        const saved = await api.deleteFileUpload(id);
        if (root.isConnected) options.changed(saved.message_data);
      } catch (error) {
        notice(status, errorMessage(error), "error");
      } finally { setBusy(false); }
    },
  };
}
