import { request } from "./base.js";

export interface CipherKey {
  id: number;
  from_id: number;
  towards_id: number;
  cipher_key: string;
  encrypted_shared_secret: string;
}

export interface Message {
  event?: "updated" | "deleted" | "channel-deleted";
  id: number;
  from_id: number;
  towards_id: number | null;
  to_channel: number | null;
  content: string | null;
  created_at: string;
  from_username: string | null;
  from_name: string | null;
  from_profile_picture: string | null;
  files_urls: string;
  files_ids: string;
  files_types: string;
}

export interface WhoTalkedTo {
  last_message_id: number;
  user_id: number;
  username: string;
  name: string;
  profile_picture_url: string;
  last_message: string;
  last_message_at: string;
  from_id: number;
  towards_id: number;
}

export interface DirectMessageEvent {
  incoming_message: Message;
  cipher_key: CipherKey;
}

export function getCipherKeys(): Promise<CipherKey[]> {
  return request("/messages/cipherkeys/get-all");
}

export function newCipherKey(body: {
  towards_id: number;
  cipher_key: string;
  encrypted_shared_secret: string;
}): Promise<CipherKey> {
  return request("/messages/cipherkey/new", { method: "POST", body });
}

export function updateCipherKeys(
  keys: Array<{ id: number; encrypted_shared_secret: string }>,
): Promise<{ message: string }> {
  return request("/messages/cipherkeys/update", { method: "PUT", body: keys });
}

export function getDirectMessages(towardsID: number, page = 1): Promise<Message[]> {
  return request("/messages/dms", { query: { towards_id: towardsID, page } });
}

export function getChannelMessages(channelID: number, page = 1): Promise<Message[]> {
  return request("/messages/channels", { query: { channel_id: channelID, page } });
}

export function getTalkedTo(): Promise<WhoTalkedTo[]> {
  return request("/messages/talked-to");
}

export function sendMessage(body: FormData | Record<string, unknown>): Promise<{ message: string; id: number; message_data?: Message }> {
  return request("/messages/new-message", { method: "POST", body });
}

export function deleteMessage(id: number): Promise<{ message: string }> {
  return request("/messages/delete-message", { method: "DELETE", query: { id } });
}

export function deleteFileUpload(id: number): Promise<{ message: string; message_data: Message }> {
  return request("/messages/delete-file-upload", { method: "DELETE", query: { id } });
}

export function editMessage(id: number, content: string): Promise<{ message: string; message_data: Message }> {
  return request("/messages/modify-message", { method: "PUT", body: { id, content } });
}

export function resetMessagePassword(): Promise<{message:string}> {
  return request("/messages/password/reset", {method:"POST",body:{confirmation:"DELETE MY DMS"}});
}
