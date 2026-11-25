import { publishMusic } from "../lib/api/music.js";
import { find, formValue, notice, submit } from "../lib/dom.js";
import { navigate } from "../lib/navigation.js";

import { tagValues } from "../lib/forms.js";

export function mountMusicPublisher(): void {
  const toggle = find<HTMLButtonElement>("#publish-music-toggle");
  const panel = find<HTMLElement>("#publish-music-panel");
  const form = find<HTMLFormElement>("#publish-music-form");
  const status = find<HTMLElement>("#publish-music-status");
  const cancel = find<HTMLButtonElement>("#publish-music-cancel");
  const fields = find<HTMLFieldSetElement>("fieldset", form);
  let publishing = false;

  function setOpen(open: boolean): void {
    panel.hidden = !open;
    toggle.setAttribute("aria-expanded", String(open));
    if (open) {
      find<HTMLInputElement>('[name="original_url"]', form).focus();
    } else {
      toggle.focus();
    }
  }

  toggle.addEventListener("click", () => {
    if (!publishing) {
      setOpen(panel.hidden);
    }
  });
  cancel.addEventListener("click", () => {
    setOpen(false);
  });
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    if (publishing) {
      return;
    }
    void submit(form, status, async () => {
      const url = new URL(formValue(form, "original_url"));
      if (url.protocol !== "https:" && url.protocol !== "http:") {
        throw new Error("Use an HTTP or HTTPS music link.");
      }
      const body = {
        original_url: url.href,
        title: formValue(form, "title"),
        subtitle: formValue(form, "subtitle"),
        description: formValue(form, "description"),
        categories: tagValues(form, "categories", 10),
        keywords: tagValues(form, "keywords", 20),
      };
      publishing = true;
      fields.disabled = true;
      cancel.disabled = true;
      toggle.disabled = true;
      form.setAttribute("aria-busy", "true");
      notice(status, "Publishing… This may take a moment while the track downloads.");
      try {
        const result = await publishMusic(body);
        if (form.isConnected) {
          await navigate(`/music/comments.html?id=${result.id}`);
        }
      } finally {
        publishing = false;
        fields.disabled = false;
        cancel.disabled = false;
        toggle.disabled = false;
        form.removeAttribute("aria-busy");
      }
    });
  });
}
