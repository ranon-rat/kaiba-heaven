import { getToken, mediaBlob, mediaURL } from "./api/base.js";

interface BufferedImage { promise: Promise<Blob>; size: number }
const avatarBuffer = new Map<string, BufferedImage>();
let avatarBytes = 0;
let avatarToken = getToken();
let avatarController = new AbortController();

function checkAvatarSession(): void {
  const token = getToken();
  if (token === avatarToken) return;
  avatarController.abort();
  avatarController = new AbortController();
  avatarBuffer.clear();
  avatarBytes = 0;
  avatarToken = token;
}

document.addEventListener("page:leave", checkAvatarSession);
window.addEventListener("storage", checkAvatarSession);

function bufferedAvatar(source: string): Promise<Blob> {
  checkAvatarSession();
  const url = new URL(source, location.origin).href;
  const existing = avatarBuffer.get(url);
  if (existing) {
    avatarBuffer.delete(url);
    avatarBuffer.set(url, existing);
    return existing.promise;
  }
  const entry: BufferedImage = {
    size: 0,
    promise: mediaBlob(url, avatarController.signal).then((blob) => {
      if (avatarBuffer.get(url) === entry) {
        entry.size = blob.size;
        avatarBytes += blob.size;
        // Bound memory while retaining frequently used profile pictures.
        while (avatarBuffer.size > 64 || avatarBytes > 24 * 1024 * 1024) {
          const key = avatarBuffer.keys().next().value;
          if (key === undefined) break;
          avatarBytes -= avatarBuffer.get(key)!.size;
          avatarBuffer.delete(key);
        }
      }
      return blob;
    }).catch((error: unknown) => {
      if (avatarBuffer.get(url) === entry) avatarBuffer.delete(url);
      throw error;
    }),
  };
  avatarBuffer.set(url, entry);
  return entry.promise;
}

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
  let buffered = false;
  try {
    buffered = new URL(source, location.origin).origin === location.origin && className.split(" ").includes("avatar");
  } catch { /* mediaURL will reject invalid sources and preserve the fallback. */ }
  const resource = buffered
    ? bufferedAvatar(source).then((blob) => URL.createObjectURL(blob))
    : mediaURL(source, controller.signal);
  void resource.then((url) => {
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
