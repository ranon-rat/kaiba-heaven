import * as api from "../lib/api/posts.js";
import type { Post, User } from "../lib/api/types.js";
import { element, find } from "../lib/dom.js";
import { markdown } from "../lib/markdown.js";
import { image } from "../lib/media.js";
import { author, postCard, tags } from "../lib/ui/cards.js";
import { contentActions } from "../lib/ui/content-actions.js";
import { setupComments } from "../lib/ui/comments.js";
import { contentQuery, setupSearch } from "../lib/ui/search.js";

export function mountPosts(): void {
  const form = find<HTMLFormElement>("#search-form");
  find<HTMLInputElement>('[name="author"]', form).value = new URLSearchParams(location.search).get("author") ?? "";
  setupSearch<Post>(form, async (page) => {
    const items = await api.searchPosts(contentQuery(form, page)) ?? [];
    return { items, hasMore: items.length === 18 };
  }, postCard);
}

export async function mountPost(viewer: User): Promise<void> {
  const id = Number(new URLSearchParams(location.search).get("id"));
  if (!Number.isInteger(id) || id < 1) {
    throw new Error("Choose a post from the archive.");
  }
  const root = find<HTMLElement>("#post-detail");
  const post = await api.getPost(id);
  if (!root.isConnected) {
    return;
  }
  const heading = element("div", "post-heading");
  heading.append(element("h1", "", post.title || "Untitled"));
  heading.append(author(post.created_by_username, post.created_by), tags(post.categories, post.keywords));
  const content = element("div", "markdown post-content");
  content.append(markdown(post.content));
  root.replaceChildren(heading);
  if (post.thumbnail_url) {
    const background = image(post.thumbnail_url, "", "post-background");
    background.setAttribute("aria-hidden", "true");
    root.prepend(background);
  }
  root.append(content);
  const actions = await contentActions(viewer, {
    id, ownerID: post.created_by, kind: "post",
    editURL: `/posts/edit.html?id=${id}`, listURL: "/posts/index.html",
    remove: api.deletePost,
  });
  if (!root.isConnected) {
    return;
  }
  heading.append(actions);
  await setupComments(id, viewer, { list: api.getComments, add: api.addComment, remove: api.deleteComment });
}
