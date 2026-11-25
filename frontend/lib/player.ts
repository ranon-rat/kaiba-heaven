import type { LoadMoreMusic } from "./music-queue.js";
import type { Music } from "./api/types.js";
import { mediaURL } from "./api/base.js";
import { closeQueue, setupQueueView, updateQueue } from "./ui/player-queue.js";
import { errorMessage, find, notice } from "./dom.js";

let current: Music | null = null;
let loadMore: LoadMoreMusic | undefined;
let queueVersion = 0;
let advancing = false;
let loading = false;
let discussionQuery = "";
let queue: Music[] = [];
let sourceTracks: Music[] | null = null;
let currentURL: string | null = null;
let loadController: AbortController | null = null;

export async function playMusic(
  track: Music,
  tracks?: Music[],
  continuation?: LoadMoreMusic,
  detailsURL?: string,
): Promise<void> {
  const audio = find<HTMLAudioElement>("#audio-player");
  const panel = find<HTMLElement>("#player");
  const status = find<HTMLElement>("#player-status");
  queueVersion += 1;
  if (tracks && tracks !== sourceTracks) {
    sourceTracks = tracks;
    queue = tracks.filter((item) => Boolean(item.music_url));
    loadMore = continuation;
    const details = new URL(detailsURL ?? `/music/comments.html?id=${track.id}`, location.origin);
    details.searchParams.delete("id");
    discussionQuery = details.searchParams.toString();
  } else if (!tracks && !queue.some((item) => item.id === track.id)) {
    sourceTracks = null;
    queue = [track];
    loadMore = undefined;
    discussionQuery = "";
  }
  const details = find<HTMLAnchorElement>("#player-discussion");
  const discussion = new URL("/music/comments.html", location.origin);
  discussion.search = discussionQuery;
  discussion.searchParams.set("id", String(track.id));
  discussion.hash = "discussion";
  details.href = discussion.href;
  find<HTMLAnchorElement>("#player-track-link").href = discussion.href;
  renderQueue();
  if (current?.id === track.id && audio.src) {
    try {
      if (audio.ended) {
        audio.currentTime = 0;
      }
      await audio.play();
    } catch {
      notice(status, "Use the audio controls to start playback.");
    }
    return;
  }
  panel.hidden = false;
  document.body.classList.add("has-player");
  find<HTMLElement>("#player-title").textContent = track.title || "Untitled";
  find<HTMLElement>("#player-author").textContent = track.created_by_username ?? "Deleted member";
  status.hidden = true;
  audio.pause();
  loadController?.abort();
  loadController = new AbortController();
  const controller = loadController;
  loading = true;
  renderQueue();
  try {
    if (!track.music_url) {
      throw new Error("This track has no audio URL.");
    }
    notice(status, "Loading audio…");
    const url = await mediaURL(track.music_url, controller.signal);
    if (controller.signal.aborted) {
      if (url.startsWith("blob:")) {
        URL.revokeObjectURL(url);
      }
      return;
    }
    if (currentURL?.startsWith("blob:")) {
      URL.revokeObjectURL(currentURL);
    }
    currentURL = url;
    current = track;
    audio.src = url;
    status.hidden = true;
    await audio.play();
  } catch (error) {
    if (!controller.signal.aborted) {
      notice(status, errorMessage(error), "error");
    }
  } finally {
    if (loadController === controller) {
      loading = false;
      renderQueue();
    }
  }
}

export function stopPlayer(): void {
  const audio = find<HTMLAudioElement>("#audio-player");
  audio.pause();
  audio.removeAttribute("src");
  audio.load();
  loadController?.abort();
  if (currentURL?.startsWith("blob:")) {
    URL.revokeObjectURL(currentURL);
  }
  current = null;
  loading = false;
  currentURL = null;
  queue = [];
  sourceTracks = null;
  loadMore = undefined;
  queueVersion += 1;
  discussionQuery = "";
  find<HTMLElement>("#player").hidden = true;
  document.body.classList.remove("has-player");
  closeQueue();
  renderQueue();
}

export function setupPlayer(): void {
  setupQueueView();
  find<HTMLButtonElement>("#player-next").addEventListener("click", () => {
    void advanceQueue();
  });
  find<HTMLElement>("#player-close").addEventListener("click", stopPlayer);
  find<HTMLAudioElement>("#audio-player").addEventListener("ended", () => {
    void advanceQueue();
  });
}

export function removeFromPlayer(id: number): void {
  queueVersion += 1;
  queue = queue.filter((track) => track.id !== id);
  if (current?.id === id) {
    stopPlayer();
  } else {
    renderQueue();
  }
}

async function advanceQueue(): Promise<void> {
  if (advancing || loading || !current) {
    return;
  }
  advancing = true;
  renderQueue();
  const version = queueVersion;
  try {
    const index = queue.findIndex((item) => item.id === current?.id);
    if (index === queue.length - 1 && loadMore) {
      const more = await loadMore();
      if (version !== queueVersion) {
        return;
      }
      const known = new Set(queue.map((track) => track.id));
      queue.push(...more.filter((track) => Boolean(track.music_url) && !known.has(track.id)));
      if (more.length === 0) {
        loadMore = undefined;
      }
    }
    const next = queue[index + 1] ?? queue[0];
    if (next) {
      await playMusic(next);
    }
  } catch (error) {
    if (version === queueVersion) {
      notice(find<HTMLElement>("#player-status"), errorMessage(error), "error");
    }
  } finally {
    advancing = false;
    renderQueue();
  }
}

function renderQueue(): void {
  updateQueue({
    tracks: queue,
    currentID: current?.id ?? null,
    busy: advancing || loading,
    hasMore: Boolean(loadMore),
  }, (track) => {
    void playMusic(track);
  });
}
