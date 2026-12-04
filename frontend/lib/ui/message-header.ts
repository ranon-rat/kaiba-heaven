import type { Message } from "../api/messages.js";
import { element, link } from "../dom.js";
import { image } from "../media.js";

/** Sender identity comes with the message, including live updates. */
export function messageHeader(message: Message): HTMLElement {
  const meta = element("div", "message-meta");
  const name = message.from_name?.trim() || message.from_username || "Member";
  const author = link("", `/users/profile.html?id=${message.from_id}`, "message-author");
  author.setAttribute("aria-label", `View ${name}'s profile`);
  const identity = element("span", "message-author-info");
  identity.append(element("strong", "message-author-name", name));
  if (message.from_username) {
    identity.append(element("span", "message-author-handle", `@${message.from_username}`));
  }
  author.append(image(message.from_profile_picture ?? null, name, "avatar message-avatar"), identity);
  const date = new Date(message.created_at);
  const time = element("time", "", date.toLocaleString());
  time.dateTime = message.created_at;
  meta.append(author, time);
  return meta;
}
