import { searchPlaylists } from "../lib/api/playlists.js";
import { element, find, notice } from "../lib/dom.js";

export async function setupPlaylistFilter(form: HTMLFormElement): Promise<void> {
  const select = find<HTMLSelectElement>('[name="playlist_id"]', form);
  const status = find<HTMLElement>("#playlist-status");
  const selected = new URLSearchParams(location.search).get("playlist_id");
  const filters = [...form.querySelectorAll<HTMLInputElement | HTMLSelectElement>("input, select")].filter((input) => input !== select);
  function updateMode(): void {
    for (const input of filters) {
      input.disabled = select.value !== "";
    }
  }
  select.addEventListener("change", () => {
    updateMode();
    form.requestSubmit();
  });
  try {
    let page = 1;
    let more = true;
    while (more && select.isConnected) {
      const playlists = await searchPlaylists(page) ?? [];
      for (const playlist of playlists) {
        const option = element("option", "", playlist.name);
        option.value = String(playlist.id);
        select.append(option);
      }
      more = playlists.length === 18;
      page += 1;
    }
    if (selected && [...select.options].some((option) => option.value === selected)) {
      select.value = selected;
    }
  } catch {
    notice(status, "Playlists could not be loaded. Search is still available.", "error");
  }
  updateMode();
}
