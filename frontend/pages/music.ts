import * as api from "../lib/api/music.js";
import { endpoint, type Query } from "../lib/api/base.js";
import { playlistMusic } from "../lib/api/playlists.js";
import { searchContinuation } from "../lib/music-queue.js";
import { setupPlaylistFilter } from "./music-playlists.js";
import { getCatkeys } from "../lib/api/catkeys.js";
import type { Music, User } from "../lib/api/types.js";
import { button, element, errorMessage, find, formValue, notice } from "../lib/dom.js";
import { markdown } from "../lib/markdown.js";
import { image } from "../lib/media.js";
import { removeFromPlayer, playMusic } from "../lib/player.js";
import { author, musicCard, tags } from "../lib/ui/cards.js";
import { contentActions } from "../lib/ui/content-actions.js";
import { externalLink } from "../lib/ui/external-link.js";
import { setupComments } from "../lib/ui/comments.js";
import { contentQuery, setupSearch } from "../lib/ui/search.js";
import { mountMusicPublisher } from "./music-publish.js";

export async function mountMusicSearch(): Promise<void> {
  mountMusicPublisher();
  const form = find<HTMLFormElement>("#search-form");
  const params = new URLSearchParams(location.search);
  find<HTMLInputElement>('[name="author"]', form).value = params.get("author") ?? "";
  const label = find<HTMLElement>("#keyword-suggestions");
  void getCatkeys().then((items) => {
    if (!label.isConnected) {
      return;
    }
    for (const item of (items ?? []).filter((key) => key.is_keyword).slice(0, 8)) {
      const tag = button(item.content, () => {
        const input = find<HTMLInputElement>('[name="keywords"]', form);
        const keywords = formValue(form, "keywords").split(",").map((value) => value.trim()).filter(Boolean);
        if (!keywords.includes(item.content)) {
          keywords.push(item.content);
        }
        input.value = keywords.join(", ");
        form.requestSubmit();
      }, "tag tag-button");
      label.append(tag);
    }
  }).catch(() => {
    label.hidden = true;
  });
  await setupPlaylistFilter(form);
  if (!form.isConnected) {
    return;
  }
  setupSearch<Music>(form, async (page) => {
    const playlistID = Number(formValue(form, "playlist_id"));
    if (playlistID > 0) {
      const queue = await playlistMusic(playlistID) ?? [];
      const items = queue.slice((page - 1) * 18, page * 18);
      return {
        items, hasMore: page * 18 < queue.length,
        render: (track: Music) => musicCard(track, queue, undefined,
          endpoint("/music/comments.html", { id: track.id, playlist_id: playlistID })),
      };
    }
    const query = contentQuery(form, page);
    const items = await api.searchMusic(query) ?? [];
    const continuation = searchContinuation(query, page, items.length);
    return {
      items, hasMore: items.length === 18,
      render: (track: Music, queue: Music[]) => musicCard(track, queue, continuation,
        endpoint("/music/comments.html", { ...query, id: track.id })),
    };
  }, musicCard);
}

export async function mountMusicDetail(viewer: User): Promise<void> {
  const id = Number(new URLSearchParams(location.search).get("id"));
  if (!Number.isInteger(id) || id < 1) {
    throw new Error("Choose a track from the music library.");
  }
  const root = find<HTMLElement>("#music-detail");
  const track = await api.getMusic(id);
  if (!root.isConnected) {
    return;
  }
  const info = element("div", "track-info");
  info.append(element("h1", "", track.title || "Untitled"));
  info.append(element("p", "muted", track.subtitle));
  info.append(author(track.created_by_username, track.created_by));
  info.append(tags(track.categories, track.keywords));
  const original = externalLink(track.original_url);
  if (original) {
    const source = element("p", "track-source small");
    source.append(element("span", "field-label", "Original URL"), original);
    info.append(source);
  }
  const play = button("Play track", () => {
    play.disabled = true;
    void playDetailQueue(track).catch((error: unknown) => {
      notice(find<HTMLElement>("#page-status"), errorMessage(error), "error");
    }).finally(() => {
      play.disabled = !track.music_url;
    });
  }, "button");
  play.disabled = !track.music_url;
  info.append(play);
  root.replaceChildren(image(track.thumbnail_url, track.title, "track-cover artwork"), info);
  const description = find<HTMLElement>("#music-description");
  description.replaceChildren(markdown(track.description));
  const actions = await contentActions(viewer, {
    id, ownerID: track.created_by, kind: "track",
    editURL: `/music/edit.html?id=${id}`, listURL: "/music/index.html",
    remove: api.deleteMusic,
    afterDelete: () => {
      removeFromPlayer(id);
    },
  });
  if (!root.isConnected) {
    return;
  }
  info.append(actions);
  await setupComments(id, viewer, { list: api.getComments, add: api.addComment, remove: api.deleteComment });
}

async function playDetailQueue(track: Music): Promise<void> {
  const params = new URLSearchParams(location.search);
  const playlistID = Number(params.get("playlist_id"));
  if (playlistID > 0) {
    const queue = await playlistMusic(playlistID) ?? [];
    await playMusic(track, queue, undefined, location.href);
    return;
  }
  if (!params.has("page")) {
    await playMusic(track);
    return;
  }
  const page = Math.max(1, Number(params.get("page")) || 1);
  const query: Query = { page };
  for (const key of ["search_title", "author", "order_by", "asc"]) {
    query[key] = params.get(key) ?? undefined;
  }
  query.categories = params.getAll("categories");
  query.keywords = params.getAll("keywords");
  const queue = await api.searchMusic(query) ?? [];
  if (!queue.some((item) => item.id === track.id)) {
    queue.unshift(track);
  }
  await playMusic(track, queue, searchContinuation(query, page, queue.length), location.href);
}
