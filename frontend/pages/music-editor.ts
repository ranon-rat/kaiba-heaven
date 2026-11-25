import { getMusic, updateMusic } from "../lib/api/music.js";
import type { User } from "../lib/api/types.js";
import { find, formValue, notice, submit } from "../lib/dom.js";
import { tagValues } from "../lib/forms.js";
import { navigate } from "../lib/navigation.js";
import { canManageContent } from "../lib/permissions.js";

export async function mountMusicEditor(viewer: User): Promise<void> {
  const id = Number(new URLSearchParams(location.search).get("id"));
  if (!Number.isInteger(id) || id < 1) {
    throw new Error("Choose a track to edit.");
  }
  const form = find<HTMLFormElement>("#music-edit-form");
  const status = find<HTMLElement>("#music-edit-status");
  const fields = find<HTMLFieldSetElement>("fieldset", form);
  const track = await getMusic(id);
  const allowed = await canManageContent(viewer, track.created_by);
  if (!form.isConnected) {
    return;
  }
  if (!allowed) {
    throw new Error("You do not have permission to edit this track.");
  }
  find<HTMLInputElement>('[name="original_url"]', form).value = track.original_url;
  find<HTMLInputElement>('[name="original_url"]', form).readOnly = true;
  find<HTMLInputElement>('[name="title"]', form).value = track.title;
  find<HTMLInputElement>('[name="subtitle"]', form).value = track.subtitle;
  find<HTMLTextAreaElement>('[name="description"]', form).value = track.description;
  find<HTMLInputElement>('[name="categories"]', form).value = track.categories ?? "";
  find<HTMLInputElement>('[name="keywords"]', form).value = track.keywords ?? "";
  find<HTMLAnchorElement>("#music-edit-cancel").href = `/music/comments.html?id=${id}`;
  form.hidden = false;
  let saving = false;
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    if (saving) {
      return;
    }
    void submit(form, status, async () => {
      const body = {
        original_url: track.original_url,
        title: formValue(form, "title"),
        subtitle: formValue(form, "subtitle"),
        description: find<HTMLTextAreaElement>('[name="description"]', form).value,
        categories: tagValues(form, "categories", 10),
        keywords: tagValues(form, "keywords", 20),
      };
      saving = true;
      fields.disabled = true;
      form.setAttribute("aria-busy", "true");
      notice(status, "Saving track…");
      try {
        await updateMusic(id, body);
        if (form.isConnected) {
          await navigate(`/music/comments.html?id=${id}`);
        }
      } finally {
        saving = false;
        fields.disabled = false;
        form.removeAttribute("aria-busy");
      }
    });
  });
}
