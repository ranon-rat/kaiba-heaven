import { addPlaylistMusic, getPlaylist, playlistMusic } from "../lib/api/playlists.js";
import { searchMusic } from "../lib/api/music.js";
import type { Music, User } from "../lib/api/types.js";
import { button, errorMessage, find, formValue, notice } from "../lib/dom.js";
import { musicCard } from "../lib/ui/cards.js";
import { setupSearch } from "../lib/ui/search.js";

export async function mountPlaylistTracks(viewer: User): Promise<void> {
  const id = Number(new URLSearchParams(location.search).get("id"));
  if (!Number.isInteger(id) || id < 1) {
    throw new Error("Choose a playlist.");
  }
  const form = find<HTMLFormElement>("#search-form");
  const [playlist, tracks] = await Promise.all([getPlaylist(id), playlistMusic(id)]);
  if (!form.isConnected) {
    return;
  }
  if (viewer.id !== playlist.created_by) {
    throw new Error("Only the owner can add or remove playlist tracks.");
  }
  find<HTMLElement>("#playlist-tracks-title").textContent = `Add music to ${playlist.name}`;
  find<HTMLAnchorElement>("#playlist-back").href = `/playlists/individual.html?id=${id}`;
  const status = find<HTMLElement>("#playlist-members-status");
  const members = new Set((tracks ?? []).map((track) => track.id));
  form.hidden = false;
  setupSearch<Music>(form, async (page) => {
    const items = await searchMusic({ search_title: formValue(form, "search_title"), page }) ?? [];
    return { items, hasMore: items.length === 18 };
  }, (track, queue) => {
    const card = musicCard(track, queue);
    const add = button(members.has(track.id) ? "Already added" : "Add to playlist", () => {
      add.disabled = true;
      void addPlaylistMusic(id, track.id).then(() => {
        members.add(track.id);
        add.textContent = "Already added";
        notice(status, "Track added to playlist.", "success");
      }).catch((error: unknown) => {
        notice(status, errorMessage(error), "error");
        add.disabled = false;
      });
    }, "button button-secondary button-small");
    add.dataset.addMember = String(track.id);
    add.disabled = members.has(track.id);
    find<HTMLElement>(".music-card-info", card).append(add);
    return card;
  });
}
