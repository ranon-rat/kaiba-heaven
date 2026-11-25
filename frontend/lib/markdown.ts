declare global {
  interface Window {
    marked: {
      parse(source: string, options: { async: false; gfm: boolean }): string;
    };
  }
}

const allowedTags = new Set([
  "P", "BR", "STRONG", "EM", "DEL", "A", "UL", "OL", "LI", "BLOCKQUOTE",
  "PRE", "CODE", "H1", "H2", "H3", "H4", "H5", "H6", "HR", "TABLE",
  "THEAD", "TBODY", "TR", "TH", "TD",
]);

export function escapeText(content: string): string {
  return content.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");
}

// Build a fresh allowlisted DOM rather than inserting Marked's HTML into the page.
export function markdown(content: string): DocumentFragment {
  const html = window.marked.parse(escapeText(content), { async: false, gfm: true });
  const parsed = new DOMParser().parseFromString(html, "text/html");
  const output = document.createDocumentFragment();

  function copy(source: Node, target: Node): void {
    for (const child of source.childNodes) {
      if (child.nodeType === Node.TEXT_NODE) {
        target.appendChild(document.createTextNode(child.textContent ?? ""));
        continue;
      }
      if (!(child instanceof HTMLElement)) {
        continue;
      }
      if (!allowedTags.has(child.tagName)) {
        copy(child, target);
        continue;
      }
      const clean = document.createElement(child.tagName.toLowerCase());
      if (child.tagName === "A") {
        const href = child.getAttribute("href") ?? "";
        try {
          const url = new URL(href, location.origin);
          if (["https:", "http:", "mailto:"].includes(url.protocol)) {
            clean.setAttribute("href", url.href);
            clean.setAttribute("rel", "nofollow noopener noreferrer");
            if (url.origin !== location.origin) {
              clean.setAttribute("target", "_blank");
            }
          }
        } catch {
          // Invalid URLs remain plain link text.
        }
      }
      copy(child, clean);
      target.appendChild(clean);
    }
  }

  copy(parsed.body, output);
  return output;
}
