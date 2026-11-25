import { request } from "./base.js";
import type { Music } from "./types.js";

export interface Playlist {
  id: number;
  name: string;
}

export function searchPlaylists(page: number): Promise<Playlist[] | null> {
  return request("/playlist/search", { query: { page, "order-by": 0 } });
}

export function playlistMusic(id: number): Promise<Music[] | null> {
  return request("/music/playlist", { query: { id } });
}
