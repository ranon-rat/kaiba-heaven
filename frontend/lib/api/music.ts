import { request, type Query } from "./base.js";
import type { Music, Comment } from "./types.js";

export interface NewMusic {
  original_url: string;
  title: string;
  subtitle: string;
  description: string;
  categories: string[];
  keywords: string[];
}

export function publishMusic(body: NewMusic): Promise<{ id: number }> {
  return request("/music/new", { method: "POST", body });
}

export function searchMusic(query: Query): Promise<Music[] | null> {
  return request("/music/search", { query });
}

export function getMusic(id: number): Promise<Music> {
  return request("/music/individual", { query: { id } });
}

export function getComments(id: number): Promise<Comment[] | null> {
  return request("/music/comments/get", { query: { id } });
}

export function addComment(id: number, content: string): Promise<{ message: string }> {
  return request("/music/comments/new", { method: "POST", body: { music_id: id, content } });
}

export function deleteComment(id: number): Promise<{ message: string }> {
  return request("/music/comments/delete", { method: "DELETE", query: { id } });
}

export function updateMusic(id: number, body: NewMusic): Promise<{ message: string }> {
  return request("/music/update", { method: "PUT", body: { ...body, id } });
}

export function deleteMusic(id: number): Promise<{ message: string }> {
  return request("/music/individual", { method: "DELETE", query: { id } });
}
