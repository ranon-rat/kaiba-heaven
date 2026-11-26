import { request, type Query } from "./base.js";
import type { Music } from "./types.js";

export interface Playlist {
  id: number;
  name: string;
  description: string;
  thumbnail_url: string | null;
  background_url: string | null;
  created_by: number | null;
  created_by_username: string | null;
  categories: string | null;
  keywords: string | null;
}

export function searchPlaylists(page: number, filters: Query = {}): Promise<Playlist[] | null> {
  return request("/playlist/search", { query: { page, "order-by": 0, ...filters } });
}

export function getPlaylist(id: number): Promise<Playlist> {
  return request("/playlist/individual", { query: { id } });
}

export function playlistMusic(id: number): Promise<Music[] | null> {
  return request("/music/playlist", { query: { id } });
}

export function savePlaylist(body: FormData, isNew: boolean): Promise<{ id?: number }> {
  return request(isNew ? "/playlist/new" : "/playlist/put", {
    method: isNew ? "POST" : "PUT", body,
  });
}

export function addPlaylistMusic(playlistID: number, musicID: number): Promise<{ message: string }> {
  return request("/playlist/members/new", {
    method: "POST", body: { playlist_id: playlistID, music_id: musicID },
  });
}

export function removePlaylistMusic(playlistID: number, musicID: number): Promise<{ message: string }> {
  return request("/playlist/members/del", {
    method: "DELETE", body: { playlist_id: playlistID, music_id: musicID },
  });
}
