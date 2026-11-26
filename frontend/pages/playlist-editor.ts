import { getPlaylist, savePlaylist } from "../lib/api/playlists.js";
import type { User } from "../lib/api/types.js";
import { find, notice, submit } from "../lib/dom.js";
import { tagValues } from "../lib/forms.js";
import { image } from "../lib/media.js";
import { navigate } from "../lib/navigation.js";
import { canManageContent } from "../lib/permissions.js";

export async function mountPlaylistEditor(viewer: User): Promise<void> {
  const value = new URLSearchParams(location.search).get("id");
  const id = value === null ? null : Number(value);
  const form = find<HTMLFormElement>("#playlist-form");
  const status = find<HTMLElement>("#playlist-form-status");
  const fields = find<HTMLFieldSetElement>("fieldset", form);
  if (id !== null) {
    if (!Number.isInteger(id) || id < 1) {
      throw new Error("Choose a playlist to edit.");
    }
    const playlist = await getPlaylist(id);
    const allowed = await canManageContent(viewer, playlist.created_by);
    if (!form.isConnected) {
      return;
    }
    if (!allowed) {
      throw new Error("You do not have permission to edit this playlist.");
    }
    find<HTMLElement>("#playlist-editor-title").textContent = "Edit playlist";
    for (const name of ["name", "description", "categories", "keywords"] as const) {
      find<HTMLInputElement | HTMLTextAreaElement>(`[name="${name}"]`, form).value = playlist[name] ?? "";
    }
    find<HTMLAnchorElement>("#playlist-cancel").href = `/playlists/individual.html?id=${id}`;
    find<HTMLButtonElement>('[type="submit"]', form).textContent = "Save changes";
    const preview = find<HTMLElement>("#playlist-current-images");
    for (const url of [playlist.thumbnail_url, playlist.background_url]) {
      if (url) {
        preview.append(image(url, "Current playlist image", "editor-thumbnail artwork"));
      }
    }
  }
  form.hidden = false;
  let saving = false;
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    if (saving) {
      return;
    }
    void submit(form, status, async () => {
      const body = new FormData(form);
      for (const [name, limit] of [["categories", 10], ["keywords", 20]] as const) {
        const tags = tagValues(form, name, limit);
        body.delete(name);
        for (const tag of tags) {
          body.append(name, tag);
        }
      }
      for (const name of ["thumbnail", "background"]) {
        const file = body.get(name);
        if (file instanceof File && file.size === 0) {
          body.delete(name);
        }
      }
      if (id !== null) {
        body.set("id", String(id));
      }
      saving = true;
      fields.disabled = true;
      notice(status, "Saving playlist…");
      try {
        const result = await savePlaylist(body, id === null);
        if (form.isConnected) {
          await navigate(`/playlists/individual.html?id=${id ?? result.id}`);
        }
      } finally {
        saving = false;
        fields.disabled = false;
      }
    });
  });
}
