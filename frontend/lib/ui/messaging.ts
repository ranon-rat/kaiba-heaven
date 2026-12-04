import { element, find } from "../dom.js";

/** Shared composer, per-conversation drafts and mobile list navigation. */
export function setupMessaging(prefix: "channel" | "dm"): { open(id: number): void; clear(id: number): void } {
  const workspace = find<HTMLElement>(`#${prefix}-workspace`);
  const form = find<HTMLFormElement>(`#${prefix}-form`);
  const input = find<HTMLInputElement>('[name="file"]', form);
  const textarea = find<HTMLTextAreaElement>("textarea", form);
  const filesRoot = find<HTMLElement>(".composer-files", form);
  const drafts = new Map<number, { text: string; files: File[] }>();
  let activeID: number | null = null;
  let files: File[] = [];

  function resize(): void {
    textarea.style.height = "auto";
    textarea.style.height = `${Math.min(textarea.scrollHeight, 144)}px`;
  }

  function renderFiles(): void {
    const transfer = new DataTransfer();
    for (const file of files) transfer.items.add(file);
    input.files = transfer.files;
    filesRoot.hidden = files.length === 0;
    filesRoot.replaceChildren(...files.map((file, index) => {
      const chip = element("span", "composer-file");
      const label = element("span", "", file.name);
      label.title = file.name;
      const remove = element("button", "", "×");
      remove.type = "button";
      remove.setAttribute("aria-label", `Remove ${file.name}`);
      remove.addEventListener("click", () => {
        files.splice(index, 1);
        renderFiles();
      });
      chip.append(label, remove);
      return chip;
    }));
  }

  find<HTMLButtonElement>(".attach-button", form).addEventListener("click", () => input.click());
  input.addEventListener("change", () => {
    files.push(...Array.from(input.files ?? []));
    renderFiles();
  });
  textarea.addEventListener("input", resize);
  textarea.addEventListener("keydown", (event) => {
    if (event.key !== "Enter" || event.shiftKey || event.isComposing || event.keyCode === 229) return;
    event.preventDefault();
    const send = find<HTMLButtonElement>('button[type="submit"]', form);
    if (event.repeat || send.disabled || (!textarea.value.trim() && !input.files?.length)) return;
    form.requestSubmit(send);
  });
  let composerWidth = 0;
  const observer = new ResizeObserver(([entry]) => {
    if (entry && entry.contentRect.width > 0 && entry.contentRect.width !== composerWidth) {
      composerWidth = entry.contentRect.width;
      resize();
    }
  });
  observer.observe(form);
  document.addEventListener("page:leave", () => observer.disconnect(), { once: true });
  form.addEventListener("reset", () => {
    files = [];
    filesRoot.replaceChildren();
    filesRoot.hidden = true;
    textarea.style.height = "auto";
  });
  workspace.addEventListener("click", (event) => {
    if (!(event.target instanceof Element) || !event.target.closest(".message-back")) return;
    workspace.dataset.view = "list";
    workspace.querySelector<HTMLButtonElement>('.conversation-row[data-active="true"]')?.focus();
  });
  return {
    clear(id) {
      drafts.delete(id);
      if (activeID === id) form.reset();
    },
    open(id) {
      if (activeID !== id) {
        if (activeID !== null) drafts.set(activeID, { text: textarea.value, files: [...files] });
        const draft = drafts.get(id);
        textarea.value = draft?.text ?? "";
        files = [...draft?.files ?? []];
        renderFiles();
        activeID = id;
        find<HTMLElement>(`#${prefix}-status`).hidden = true;
      }
      workspace.dataset.view = "chat";
      requestAnimationFrame(resize);
      if (matchMedia("(max-width: 700px)").matches) {
        find<HTMLButtonElement>(".message-back", workspace).focus({ preventScroll: true });
      }
    },
  };
}

export function messageBack(label: string): HTMLButtonElement {
  const back = element("button", "icon-button message-back");
  back.type = "button";
  back.setAttribute("aria-label", `Back to ${label}`);
  back.title = `Back to ${label}`;
  const icon = element("span", "icon icon-arrow-left");
  icon.setAttribute("aria-hidden", "true");
  back.append(icon);
  return back;
}
