import { link } from "../dom.js";

export function externalLink(href: string): HTMLAnchorElement | null {
  let url: URL;
  try {
    url = new URL(href);
  } catch {
    return null;
  }
  if (url.protocol !== "https:" && url.protocol !== "http:") {
    return null;
  }
  const anchor = link(href, url.href);
  anchor.target = "_blank";
  anchor.rel = "noopener noreferrer";
  return anchor;
}
