import { errorMessage, find, formValue, notice } from "../dom.js";
import type { Query } from "../api/base.js";

export function contentQuery(form: HTMLFormElement, page: number): Query {
  const split = (name: string): string[] => {
    return formValue(form, name).split(",").map((value) => value.trim()).filter(Boolean);
  };
  return {
    search_title: formValue(form, "search_title"),
    author: formValue(form, "author"),
    categories: split("categories"),
    keywords: split("keywords"),
    order_by: formValue(form, "order_by"),
    asc: formValue(form, "asc") === "true",
    page,
  };
}

export function setupSearch<T>(
  form: HTMLFormElement,
  load: (page: number) => Promise<{
    items: T[];
    hasMore: boolean;
    render?: (item: T, items: T[]) => HTMLElement;
  }>,
  render: (item: T, items: T[]) => HTMLElement,
): void {
  const container = find<HTMLElement>("[data-results]");
  const status = find<HTMLElement>("[data-results-status]");
  const count = find<HTMLElement>("[data-results-count]");
  const previous = find<HTMLButtonElement>("[data-previous]");
  const next = find<HTMLButtonElement>("[data-next]");
  const label = find<HTMLElement>("[data-page-label]");
  let page = 1;
  let version = 0;

  async function refresh(): Promise<void> {
    const requestVersion = ++version;
    previous.disabled = true;
    next.disabled = true;
    notice(status, "Loading…");
    container.setAttribute("aria-busy", "true");
    try {
      const result = await load(page);
      if (requestVersion !== version || !container.isConnected) {
        return;
      }
      container.replaceChildren(...result.items.map((item) => (result.render ?? render)(item, result.items)));
      count.textContent = `${result.items.length} result${result.items.length === 1 ? "" : "s"}`;
      status.hidden = result.items.length > 0;
      if (!result.items.length) {
        notice(status, "Nothing found. Try a different search.");
      }
      previous.disabled = page === 1;
      next.disabled = !result.hasMore;
      label.textContent = `Page ${page}`;
    } catch (error) {
      if (requestVersion === version && container.isConnected) {
        container.replaceChildren();
        count.textContent = "";
        notice(status, errorMessage(error), "error");
        previous.disabled = page === 1;
      }
    } finally {
      container.removeAttribute("aria-busy");
    }
  }

  form.addEventListener("submit", (event) => {
    event.preventDefault();
    page = 1;
    void refresh();
  });
  previous.addEventListener("click", () => {
    page -= 1;
    void refresh();
  });
  next.addEventListener("click", () => {
    page += 1;
    void refresh();
  });
  void refresh();
}
