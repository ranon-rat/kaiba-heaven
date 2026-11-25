import { getPost, savePost } from "../lib/api/posts.js";
import type { User } from "../lib/api/types.js";
import { find, formValue, notice, submit } from "../lib/dom.js";
import { tagValues } from "../lib/forms.js";
import { markdown } from "../lib/markdown.js";
import { image } from "../lib/media.js";
import { navigate } from "../lib/navigation.js";
import { canManageContent } from "../lib/permissions.js";

export async function mountPostEditor(viewer: User): Promise<void> {
  const params = new URLSearchParams(location.search);
  const idValue = params.get("id");
  const id = idValue === null ? null : Number(idValue);
  const form = find<HTMLFormElement>("#post-form");
  const status = find<HTMLElement>("#post-form-status");
  const fields = find<HTMLFieldSetElement>("fieldset", form);
  const cancel = find<HTMLAnchorElement>("#post-cancel");
  let saving = false;
  if (id !== null) {
    if (!Number.isInteger(id) || id < 1) {
      throw new Error("Choose a post to edit.");
    }
    const post = await getPost(id);
    const allowed = await canManageContent(viewer, post.created_by);
    if (!form.isConnected) {
      return;
    }
    if (!allowed) {
      throw new Error("You do not have permission to edit this post.");
    }
    find<HTMLElement>("#post-editor-title").textContent = "Edit post";
    find<HTMLInputElement>('[name="title"]', form).value = post.title;
    find<HTMLTextAreaElement>('[name="content"]', form).value = post.content;
    find<HTMLInputElement>('[name="categories"]', form).value = post.categories ?? "";
    find<HTMLInputElement>('[name="keywords"]', form).value = post.keywords ?? "";
    cancel.href = `/posts/individual.html?id=${id}`;
    if (post.thumbnail_url) {
      const currentImage = find<HTMLElement>("#post-current-thumbnail");
      currentImage.append(image(post.thumbnail_url, post.title, "editor-thumbnail artwork"));
      currentImage.hidden = false;
    }
    find<HTMLButtonElement>('button[type="submit"]', form).textContent = "Save changes";
  }
  form.hidden = false;
  const preview = find<HTMLElement>("#post-preview");
  const previewSection = find<HTMLDetailsElement>("#post-preview-section");
  const content = find<HTMLTextAreaElement>('[name="content"]', form);
  function refreshPreview(): void {
    if (previewSection.open) {
      preview.replaceChildren(markdown(content.value));
    }
  }
  previewSection.addEventListener("toggle", refreshPreview);
  content.addEventListener("input", refreshPreview);
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    if (saving) {
      return;
    }
    void submit(form, status, async () => {
      const categories = tagValues(form, "categories", 10);
      const keywords = tagValues(form, "keywords", 20);
      const thumbnail = find<HTMLInputElement>('[name="thumbnail"]', form).files?.[0];
      if (thumbnail && thumbnail.size > 20 * 1024 * 1024) {
        throw new Error("Choose a thumbnail smaller than 20 MiB.");
      }
      const body = new FormData();
      body.set("title", formValue(form, "title"));
      body.set("content", content.value);
      for (const category of categories) {
        body.append("categories", category);
      }
      for (const keyword of keywords) {
        body.append("keywords", keyword);
      }
      if (thumbnail) {
        body.set("thumbnail", thumbnail);
      }
      if (id !== null) {
        body.set("id", String(id));
      }
      saving = true;
      fields.disabled = true;
      form.setAttribute("aria-busy", "true");
      notice(status, "Saving post…");
      try {
        const result = await savePost(body, id === null);
        if (form.isConnected) {
          await navigate(`/posts/individual.html?id=${id ?? result.id}`);
        }
      } finally {
        saving = false;
        fields.disabled = false;
        form.removeAttribute("aria-busy");
      }
    });
  });
}
