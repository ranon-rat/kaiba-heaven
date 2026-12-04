import type { Music, Post, User } from "../api/types.js";
import { dateLabel, element, link, button } from "../dom.js";
import { image } from "../media.js";
import type { LoadMoreMusic } from "../music-queue.js";
import { playMusic } from "../player.js";
import { roleLabel } from "../permissions.js";
import { icon } from "./icons.js";

export function tags(categories: string | null, keywords: string | null): HTMLElement {
  const row = element("div", "tags");
  for (const [items, kind] of [[categories, "category"], [keywords, "keyword"]]) {
    for (const value of items?.split(",").map((item) => item.trim()).filter(Boolean) ?? []) {
      row.append(element("span", `tag tag-${kind}`, value));
    }
  }
  return row;
}

export function author(name: string | null, id: number | null): HTMLElement {
  if (id) {
    return link(name ?? "Member", `/users/profile.html?id=${id}`, "author");
  }
  return element("span", "author", "Deleted member");
}

export function musicCard(
  track: Music,
  queue: Music[],
  loadMore?: LoadMoreMusic,
  detailURL = `/music/comments.html?id=${track.id}`,
): HTMLElement {
  const card = element("article", "music-card");
  const cover = link("", detailURL, "cover-link");
  cover.append(image(track.thumbnail_url, track.title));
  const info = element("div", "music-card-info");
  info.append(link(track.title || "Untitled", cover.href, "card-title card-primary"));
  info.append(element("p", "muted small", track.subtitle));
  info.append(author(track.created_by_username, track.created_by));
  info.append(tags(track.categories, track.keywords));
  const actions = element("div", "card-actions");
  const play = button("Play track", () => {
    void playMusic(track, queue, loadMore, detailURL);
  }, "button button-small");
  if (!track.music_url) {
    play.disabled = true;
    play.title = "The API did not return an audio URL for this track.";
  }
  actions.append(play, link("Discussion", cover.href, "text-link small"));
  info.append(actions);
  card.append(cover, info);
  return card;
}

export function postCard(post: Post): HTMLElement {
  const card = element("article", "post-card");
  const cover = link("", `/posts/individual.html?id=${post.id}`, "cover-link");
  cover.append(image(post.thumbnail_url, post.title));
  const info = element("div", "post-card-info");
  info.append(element("span", "eyebrow", dateLabel(post.created_at) || "POST"));
  info.append(link(post.title || "Untitled", cover.href, "card-title card-primary"));
  info.append(author(post.created_by_username, post.created_by));
  info.append(tags(post.categories, post.keywords));
  const read = link("Read post ", cover.href, "text-link small");
  read.append(icon("arrow-right"));
  info.append(read);
  card.append(cover, info);
  return card;
}

export function userCard(user: User, viewer: User): HTMLElement {
  const card = element("article", "user-card");
  const cover = link("", `/users/profile.html?id=${user.id}`, "user-card-banner");
  cover.append(image(user.profile_banner_url, "", "banner-image"));
  const info = element("div", "user-card-info");
  const profile = image(user.profile_picture_url, user.username, "avatar avatar-large");
  info.append(profile, element("span", "tag", roleLabel(user.role_id)));
  info.append(link(user.name, cover.href, "card-title card-primary"));
  info.append(element("p", "muted small", `@${user.username}`));
  if (user.disable) {
    info.append(element("span", "tag tag-category", "Disabled"));
  }
  if (user.id !== viewer.id && !user.disable) {
    const actions = element("div", "card-actions");
    const message = link("Message", `/dms/index.html?user-id=${user.id}`, "button button-small button-secondary");
    message.prepend(icon("message"));
    message.setAttribute("aria-label", `Message @${user.username}`);
    actions.append(message);
    info.append(actions);
  }
  card.append(cover, info);
  return card;
}
