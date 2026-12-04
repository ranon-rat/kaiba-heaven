import { request } from "./base.js";

export interface BasicChannel {
  id: number;
  name: string;
}

export interface Channel {
  id: number;
  name: string;
  description: string;
  channel_image_url: string | null;
  created_by: number;
  created_by_username: string;
  updated_by: number;
  updated_by_username: string;
  created_at: string;
  updated_at: string;
}

export function getChannels(): Promise<BasicChannel[]> {
  return request("/channels/get-all");
}

export function getChannel(id: number): Promise<Channel> {
  return request("/channels/full-info", { query: { id } });
}

export function createChannel(body: FormData): Promise<{ id: number }> {
  return request("/channels/new", { method: "POST", body });
}

export function updateChannel(body: FormData): Promise<{ message: string }> {
  return request("/channels/update", { method: "PUT", body });
}

export function deleteChannel(id: number): Promise<{ message: string }> {
  return request("/channels/delete", { method: "DELETE", query: { id } });
}
