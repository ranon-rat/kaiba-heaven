import { request } from "./base.js";
import type { Catkey } from "./types.js";

export function getCatkeys(): Promise<Catkey[] | null> {
  return request("/catkeys/");
}

export function deleteCatkey(id: number): Promise<{ message: string }> {
  return request("/catkeys/", { method: "DELETE", query: { id } });
}
