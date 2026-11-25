import { searchMusic } from "./api/music.js";
import type { Query } from "./api/base.js";
import type { Music } from "./api/types.js";

export type LoadMoreMusic = () => Promise<Music[]>;

export function searchContinuation(query: Query, page: number, count: number): LoadMoreMusic {
  let nextPage = page + 1;
  let hasMore = count === 18;
  return async () => {
    if (!hasMore) {
      return [];
    }
    const items = await searchMusic({ ...query, page: nextPage }) ?? [];
    nextPage += 1;
    hasMore = items.length === 18;
    return items;
  };
}
