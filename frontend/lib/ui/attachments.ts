import { mediaURL } from "../api/base.js";
import { element } from "../dom.js";
import { image } from "../media.js";

function filename(url: string): string {
  try {
    return decodeURIComponent(new URL(url, location.origin).pathname.split("/").pop() ?? "attachment");
  } catch {
    return "attachment";
  }
}

function loadMedia(url: string, node: HTMLVideoElement | HTMLAudioElement): void {
  const controller = new AbortController();
  let objectURL: string | undefined;
  void mediaURL(url, controller.signal).then((href) => {
    if (!node.isConnected) {
      if (href.startsWith("blob:")) {
        URL.revokeObjectURL(href);
      }
      return;
    }
    objectURL = href;
    node.src = href;
  }).catch(() => {
    node.dataset.unavailable = "true";
  });
  document.addEventListener("page:leave", () => {
    controller.abort();
    if (objectURL?.startsWith("blob:")) {
      URL.revokeObjectURL(objectURL);
    }
  }, { once: true });
}

function download(url: string, label: string): HTMLAnchorElement {
  const node = element("a", "message-file", label);
  node.setAttribute("download", filename(url));
  const controller = new AbortController();
  let objectURL: string | undefined;
  void mediaURL(url, controller.signal).then((href) => {
    if (!node.isConnected) {
      if (href.startsWith("blob:")) {
        URL.revokeObjectURL(href);
      }
      return;
    }
    objectURL = href;
    node.href = href;
  }).catch(() => {
    node.removeAttribute("href");
    node.textContent = "Attachment unavailable";
  });
  document.addEventListener("page:leave", () => {
    controller.abort();
    if (objectURL?.startsWith("blob:")) {
      URL.revokeObjectURL(objectURL);
    }
  }, { once: true });
  return node;
}

export interface AttachmentActions {
  ids: string;
  remove(id: number, name: string): Promise<void>;
}

export function attachments(urls: string, types: string, actions?: AttachmentActions): HTMLElement {
  const root = element("div", "message-attachments");
  const urlList = urls.split(",").map((value) => value.trim()).filter(Boolean);
  const typeList = types.split(",").map((value) => Number(value.trim()));
  const ids = actions?.ids.split(",").map((value) => Number(value.trim())) ?? [];
  urlList.forEach((url, index) => {
    const type = typeList[index] ?? 1;
    const item = element("div", "message-attachment");
    const name = filename(url);
    if (type === 2) {
      item.append(image(url, "Image attachment", "message-image"));
    } else if (type === 3 || type === 4) {
      const media = type === 3 ? element("video", "message-video") : element("audio", "message-audio");
      media.controls = true;
      media.preload = "metadata";
      loadMedia(url, media);
      item.append(media);
    } else {
      item.append(download(url, name));
    }
    const id = ids[index];
    if (actions && id && Number.isInteger(id)) {
      const remove = element("button", "text-button danger message-remove-file", "Remove file");
      remove.type = "button";
      remove.setAttribute("aria-label", `Remove ${name}`);
      remove.addEventListener("click", () => {
        remove.disabled = true;
        void actions.remove(id, name).finally(() => { remove.disabled = false; });
      });
      item.dataset.fileId = String(id);
      item.append(remove);
    }
    root.append(item);
  });
  return root;
}

/** Release authenticated media when one message is replaced or removed. */
export function releaseMessageMedia(root: HTMLElement): void {
  for (const media of root.querySelectorAll<HTMLVideoElement | HTMLAudioElement>("video, audio")) {
    media.pause();
    if (media.src.startsWith("blob:")) URL.revokeObjectURL(media.src);
    media.removeAttribute("src");
    media.load();
  }
  for (const node of root.querySelectorAll<HTMLImageElement | HTMLAnchorElement>("img[src], a[href]")) {
    const url = node instanceof HTMLAnchorElement ? node.href : node.src;
    if (url.startsWith("blob:")) URL.revokeObjectURL(url);
  }
}
