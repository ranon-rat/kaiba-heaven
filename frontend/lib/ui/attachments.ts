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

export function attachments(urls: string, types: string): HTMLElement {
  const root = element("div", "message-attachments");
  const urlList = urls.split(",").map((value) => value.trim()).filter(Boolean);
  const typeList = types.split(",").map((value) => Number(value.trim()));
  urlList.forEach((url, index) => {
    const type = typeList[index] ?? 1;
    if (type === 2) {
      root.append(image(url, "Image attachment", "message-image"));
      return;
    }
    if (type === 3) {
      const video = element("video", "message-video");
      video.controls = true;
      video.preload = "metadata";
      loadMedia(url, video);
      root.append(video);
      return;
    }
    if (type === 4) {
      const audio = element("audio", "message-audio");
      audio.controls = true;
      audio.preload = "metadata";
      loadMedia(url, audio);
      root.append(audio);
      return;
    }
    root.append(download(url, filename(url)));
  });
  return root;
}
