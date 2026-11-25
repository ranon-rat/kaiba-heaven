import { mediaURL } from "./api/base.js";

export function image(source: string | null, alt: string, className = "artwork"): HTMLElement {
  const frame = document.createElement("div");
  frame.className = className;
  frame.setAttribute("role", "img");
  frame.setAttribute("aria-label", alt);
  frame.dataset.fallback = alt.trim().charAt(0).toUpperCase() || "K";
  if (!source) {
    return frame;
  }
  const img = document.createElement("img");
  img.alt = alt;
  img.loading = "lazy";
  const controller = new AbortController();
  let objectURL: string | undefined;
  void mediaURL(source, controller.signal).then((url) => {
    if (!frame.isConnected) {
      if (url.startsWith("blob:")) {
        URL.revokeObjectURL(url);
      }
      return;
    }
    objectURL = url;
    img.src = url;
    frame.append(img);
  }).catch(() => {
    frame.dataset.unavailable = "true";
  });
  document.addEventListener("page:leave", () => {
    controller.abort();
    if (objectURL?.startsWith("blob:")) {
      URL.revokeObjectURL(objectURL);
    }
  }, { once: true });
  return frame;
}
