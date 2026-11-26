import * as api from "../lib/api/playlists.js";
import type { User } from "../lib/api/types.js";
import { endpoint } from "../lib/api/base.js";
import { button, element, errorMessage, find, formValue, link, notice } from "../lib/dom.js";
import { image } from "../lib/media.js";
import { canManageContent } from "../lib/permissions.js";
import { playMusic } from "../lib/player.js";
import { author, musicCard, tags } from "../lib/ui/cards.js";
import { setupSearch } from "../lib/ui/search.js";
import { icon } from "../lib/ui/icons.js";

export function mountPlaylists(): void {
  const form = find<HTMLFormElement>("#search-form");
  setupSearch<api.Playlist>(form, async (page) => {
    const split = (name: string): string[] => {
      return formValue(form, name).split(",").map((value) => value.trim()).filter(Boolean);
    };
    const items = await api.searchPlaylists(page, {
      search: formValue(form, "search"), categories: split("categories"), keywords: split("keywords"),
      "order-by": formValue(form, "order-by"), desc: formValue(form, "desc") === "true",
    }) ?? [];
    return { items, hasMore: items.length === 18 };
  }, (playlist) => {
    const card = element("article", "post-card");
    const cover = link("", `/playlists/individual.html?id=${playlist.id}`, "cover-link");
    cover.append(image(playlist.thumbnail_url, playlist.name));
    const info = element("div", "post-card-info");
    info.append(link(playlist.name, cover.href, "card-title card-primary"), author(playlist.created_by_username, playlist.created_by));
    const open = link("Open playlist ", cover.href);
    open.append(icon("arrow-right"));
    info.append(tags(playlist.categories, playlist.keywords), open);
    card.append(cover, info);
    return card;
  });
}

export async function mountPlaylist(viewer: User): Promise<void> {
  const id = Number(new URLSearchParams(location.search).get("id"));
  if (!Number.isInteger(id) || id < 1) {
    throw new Error("Choose a playlist.");
  }
  const root = find<HTMLElement>("#playlist-detail");
  const [playlist, tracks] = await Promise.all([api.getPlaylist(id), api.playlistMusic(id)]);
  const canEdit = await canManageContent(viewer, playlist.created_by);
  if (!root.isConnected) {
    return;
  }
  const songs = tracks ?? [];
  const heading = element("div", "playlist-info");
  heading.append(element("h1", "", playlist.name), author(playlist.created_by_username, playlist.created_by));
  heading.append(element("p", "playlist-description muted", playlist.description), tags(playlist.categories, playlist.keywords));
  const actions = element("div", "card-actions");
  const play = button("Play playlist", () => {
    void playMusic(songs[0], songs, undefined, endpoint("/music/comments.html", { playlist_id: id }));
  }, "button");
  play.prepend(icon("play"));
  play.disabled = songs.length === 0;
  actions.append(play);
  if (canEdit) {
    actions.append(link("Edit playlist", `/playlists/edit.html?id=${id}`, "button button-secondary"));
  }
  if (viewer.id === playlist.created_by) {
    actions.append(link("Add music", `/playlists/tracks.html?id=${id}`, "button button-secondary"));
  }
  heading.append(actions);
  root.replaceChildren();
  if (playlist.background_url) {
    root.append(image(playlist.background_url, "Playlist background", "playlist-banner banner-image"));
  }
  root.append(heading);
  const list = find<HTMLElement>("#playlist-tracks");
  list.replaceChildren();
  const status = find<HTMLElement>("#playlist-status");
  for (const track of songs) {
    const card = musicCard(track, songs, undefined, endpoint("/music/comments.html", { id: track.id, playlist_id: id }));
    if (viewer.id === playlist.created_by) {
      const remove = button("Remove from playlist", () => {
        if (!confirm("Remove this track from the playlist? The track itself will stay in the library.")) {
          return;
        }
        remove.disabled = true;
        void api.removePlaylistMusic(id, track.id).then(() => {
          songs.splice(songs.indexOf(track), 1);
          card.remove();
          play.disabled = songs.length === 0;
          if (!songs.length) {
            list.append(element("p", "empty-state", "No tracks in this playlist yet."));
          }
          notice(status, "Track removed from playlist.", "success");
        }).catch((error: unknown) => {
          notice(status, errorMessage(error), "error");
          remove.disabled = false;
        });
      }, "text-button danger small");
      remove.dataset.removeMember = String(track.id);
      find<HTMLElement>(".music-card-info", card).append(remove);
    }
    list.append(card);
  }
  if (!songs.length) {
    list.append(element("p", "empty-state", "No tracks in this playlist yet."));
  }
}
