export function element<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  className = "",
  text = "",
): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  node.className = className;
  node.textContent = text;
  return node;
}

export function find<T extends Element>(selector: string, root: ParentNode = document): T {
  const node = root.querySelector<T>(selector);
  if (!node) {
    throw new Error(`Missing element: ${selector}`);
  }
  return node;
}

export function link(label: string, href: string, className = "text-link"): HTMLAnchorElement {
  const node = element("a", className, label);
  node.href = href;
  return node;
}

export function button(label: string, action: () => void, className = "button button-secondary"): HTMLButtonElement {
  const node = element("button", className, label);
  node.type = "button";
  node.addEventListener("click", action);
  return node;
}

export function formValue(form: HTMLFormElement, name: string): string {
  return String(new FormData(form).get(name) ?? "").trim();
}

export function dateLabel(value: string | null): string {
  if (!value || value.startsWith("0001")) {
    return "";
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "";
  }
  return date.toLocaleDateString("en", { month: "short", day: "numeric", year: "numeric" });
}

export function notice(target: HTMLElement, message: string, kind = "info"): void {
  target.hidden = false;
  target.dataset.kind = kind;
  target.textContent = message;
}

export function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : "Something went wrong. Please try again.";
}

export async function submit(
  form: HTMLFormElement,
  status: HTMLElement,
  action: () => Promise<void>,
): Promise<void> {
  const submitter = form.querySelector<HTMLButtonElement>('button[type="submit"]');
  if (submitter?.disabled) {
    return;
  }
  status.hidden = true;
  if (submitter) {
    submitter.disabled = true;
  }
  try {
    await action();
  } catch (error) {
    notice(status, errorMessage(error), "error");
  } finally {
    if (submitter) {
      submitter.disabled = false;
    }
  }
}
