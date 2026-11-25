import { request, type Query } from "./base.js";
import type { Post, Comment } from "./types.js";

export function searchPosts(query: Query): Promise<Post[] | null> {
  return request("/posts/search", { query });
}

export function getPost(id: number): Promise<Post> {
  return request("/posts/individual", { query: { id } });
}

export function byUser(id: number): Promise<Post[] | null> {
  return request("/posts/by-user", { query: { id } });
}

export function getComments(id: number): Promise<Comment[] | null> {
  return request("/posts/comments/by-post", { query: { id } });
}

export function addComment(id: number, content: string): Promise<{ message: string }> {
  return request("/posts/comments/new", { method: "POST", body: { post_id: id, content } });
}

export function deleteComment(id: number): Promise<{ message: string }> {
  return request("/posts/comments/delete", { method: "DELETE", query: { id } });
}

export function savePost(body: FormData, isNew: boolean): Promise<{ id?: number }> {
  return request(isNew ? "/posts/new" : "/posts/update", {
    method: isNew ? "POST" : "PUT",
    body,
  });
}

export function deletePost(id: number): Promise<{ message: string }> {
  return request("/posts/individual", { method: "DELETE", query: { id } });
}
