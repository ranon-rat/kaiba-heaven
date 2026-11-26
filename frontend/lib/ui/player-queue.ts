import type { Music } from "../api/types.js";
import { button, element, find } from "../dom.js";
import { icon } from "./icons.js";

interface QueueState {
  tracks: Music[];
  currentID: number | null;
  busy: boolean;
  hasMore: boolean;
}

export function closeQueue(): void {
  find<HTMLElement>("#player-queue").hidden = true;
  find<HTMLButtonElement>("#player-queue-toggle").setAttribute("aria-expanded", "false");
}

export function setupQueueView(): void {
  const toggle = find<HTMLButtonElement>("#player-queue-toggle");
  toggle.addEventListener("click", () => {
    const panel = find<HTMLElement>("#player-queue");
    panel.hidden = !panel.hidden;
    toggle.setAttribute("aria-expanded", String(!panel.hidden));
  });
  find<HTMLButtonElement>("#player-queue-close").addEventListener("click", () => {
    closeQueue();
    toggle.focus();
  });
  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && !find<HTMLElement>("#player-queue").hidden) {
      closeQueue();
      toggle.focus();
    }
  });
}

export function updateQueue(state: QueueState, select: (track: Music) => void): void {
  const list = find<HTMLOListElement>("#player-queue-list");
  const index = state.tracks.findIndex((track) => track.id === state.currentID);
  const current = state.tracks[index];
  find<HTMLElement>("#player-queue-current").textContent = current?.title || "Loading track…";
  find<HTMLElement>("#player-queue-count").textContent = `${state.tracks.length} loaded`;
  find<HTMLButtonElement>("#player-next").disabled = state.busy || !current;
  list.setAttribute("aria-busy", String(state.busy));
  list.replaceChildren();
  const following = state.tracks.slice(index + 1);
  const repeated = state.hasMore ? [] : state.tracks.slice(0, Math.max(index, 0));
  for (const [tracks, wraps] of [[following, false], [repeated, true]] as const) {
    if (wraps && tracks.length > 0) {
      list.append(element("li", "queue-divider", "Then repeat from the beginning"));
    }
    for (const track of tracks) {
      const item = element("li");
      const control = button("", () => {
        select(track);
      }, "queue-track");
      control.disabled = state.busy;
      control.dataset.trackId = String(track.id);
      control.setAttribute("aria-label", `Play ${track.title || "Untitled"}`);
      const text = element("span", "queue-track-text");
      text.append(element("strong", "", track.title || "Untitled"));
      text.append(element("small", "muted", track.created_by_username ?? "Deleted member"));
      control.append(icon("play", "queue-play"), text);
      item.append(control);
      list.append(item);
    }
  }
  const note = find<HTMLElement>("#player-queue-note");
  if (state.hasMore) {
    note.textContent = "More tracks will be checked when the loaded list ends.";
  } else if (following.length === 0 && repeated.length === 0) {
    note.textContent = "This track will repeat.";
  } else {
    note.textContent = "The queue repeats after the last track.";
  }
}
