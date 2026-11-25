let navigation: AbortController | null = null;

export async function navigate(href: string, push = true): Promise<void> {
  const url = new URL(href, location.origin);
  navigation?.abort();
  navigation = new AbortController();
  const controller = navigation;
  try {
    const response = await fetch(url, { signal: controller.signal });
    if (!response.ok) {
      throw new Error("Page unavailable");
    }
    const parsed = new DOMParser().parseFromString(await response.text(), "text/html");
    const incoming = parsed.querySelector<HTMLElement>("#page");
    const current = document.querySelector<HTMLElement>("#page");
    if (!incoming || !current) {
      throw new Error("Page unavailable");
    }
    document.dispatchEvent(new Event("page:leave"));
    current.replaceWith(document.importNode(incoming, true));
    document.title = parsed.title;
    if (push) {
      history.pushState(null, "", url);
    }
    window.scrollTo(0, 0);
    document.dispatchEvent(new Event("page:ready"));
  } catch {
    if (!controller.signal.aborted) {
      location.assign(url);
    }
  }
}

export function setupNavigation(): void {
  document.addEventListener("click", (event) => {
    if (event.defaultPrevented || event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) {
      return;
    }
    const target = event.target;
    if (!(target instanceof Element)) {
      return;
    }
    const anchor = target.closest<HTMLAnchorElement>("a[href]");
    if (!anchor || anchor.target || anchor.hasAttribute("download")) {
      return;
    }
    if (anchor.getAttribute("href")?.startsWith("#")) {
      return;
    }
    const url = new URL(anchor.href);
    if (url.origin !== location.origin || !url.pathname.endsWith(".html")) {
      return;
    }
    event.preventDefault();
    void navigate(url.href);
  });
  window.addEventListener("popstate", () => {
    void navigate(location.href, false);
  });
}

export function scrollToAnchor(): void {
  if (!location.hash) {
    return;
  }
  try {
    document.getElementById(decodeURIComponent(location.hash.slice(1)))?.scrollIntoView();
  } catch {
    // Ignore malformed fragments.
  }
}
