import { element } from "../dom.js";

type IconName = "menu" | "user" | "users" | "music" | "playlist" | "posts"
  | "tag" | "shield" | "logout" | "close" | "next-track" | "queue"
  | "play" | "arrow-left" | "arrow-right" | "arrow-up-right" | "bell" | "message";

export function icon(name: IconName, className = ""): HTMLSpanElement {
  const node = element("span", `icon icon-${name} ${className}`.trim());
  node.setAttribute("aria-hidden", "true");
  return node;
}
