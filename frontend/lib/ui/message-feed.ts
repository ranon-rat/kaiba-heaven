import { releaseMessageMedia } from "./attachments.js";

export interface MessageFeed<T> {
  reset(): Promise<void>;
  refresh(): Promise<void>;
  redraw(): void;
  update(item: T): void;
  remove(id: number): void;
  append(item: T, scrollToLatest?: boolean): void;
  destroy(): void;
}

export interface MessageFeedOptions<T> {
  root: HTMLElement;
  pageSize: number;
  load: (page: number) => Promise<T[]>;
  render: (item: T) => HTMLElement;
  key: (item: T) => number;
  groupKey?: (item: T) => number | string;
  empty: () => HTMLElement;
  onError: (error: unknown) => void;
}

export function createMessageFeed<T>(options: MessageFeedOptions<T>): MessageFeed<T> {
  let page = 0;
  let loading = false;
  let hasMore = true;
  let generation = 0;
  let destroyed = false;
  let followLatest = true;
  const records = new Map<number, { item: T; node: HTMLElement }>();
  // Message IDs are assigned by the server. Keep HTTP pages and live events
  // in the same order even when their responses arrive out of order.
  const ids: number[] = [];
  const deleted = new Set<number>();
  const updates = new Map<number, T>();
  const nearTop = (): boolean => options.root.scrollTop <= 48;
  const nearBottom = (): boolean =>
    options.root.scrollHeight - options.root.scrollTop - options.root.clientHeight < 96;

  const observer = new ResizeObserver(() => {
    if (!destroyed && followLatest) options.root.scrollTop = options.root.scrollHeight;
  });
  observer.observe(options.root);

  function updateGroups(first: number, last = first): void {
    if (!options.groupKey) return;
    for (let index = Math.max(0, first - 1); index <= Math.min(ids.length - 1, last + 1); index += 1) {
      const record = records.get(ids[index]!)!;
      const sender = options.groupKey(record.item);
      const previous = index > 0 ? records.get(ids[index - 1]!) : undefined;
      const next = index + 1 < ids.length ? records.get(ids[index + 1]!) : undefined;
      record.node.dataset.groupStart = String(!previous || options.groupKey(previous.item) !== sender);
      record.node.dataset.groupEnd = String(!next || options.groupKey(next.item) !== sender);
    }
  }

  function merge(items: T[], forceLatest = false): void {
    if (destroyed) return;
    const stick = forceLatest || followLatest;
    const anchor = ids.map((id) => records.get(id)!.node)
      .find((node) => node.getBoundingClientRect().bottom > options.root.getBoundingClientRect().top);
    const anchorTop = anchor?.getBoundingClientRect().top;
    let firstAdded = Infinity;
    let lastAdded = -Infinity;
    for (const original of items) {
      const id = options.key(original);
      if (deleted.has(id) || records.has(id)) continue;
      const item = updates.get(id) ?? original;
      options.root.querySelector(".empty-state")?.remove();
      const node = options.render(item);
      node.dataset.messageId = String(id);
      let low = 0;
      let high = ids.length;
      while (low < high) {
        const middle = (low + high) >>> 1;
        if (ids[middle]! < id) low = middle + 1;
        else high = middle;
      }
      options.root.insertBefore(node, low < ids.length ? records.get(ids[low]!)!.node : null);
      ids.splice(low, 0, id);
      records.set(id, { item, node });
      observer.observe(node);
      firstAdded = Math.min(firstAdded, id);
      lastAdded = Math.max(lastAdded, id);
    }
    if (firstAdded !== Infinity) updateGroups(ids.indexOf(firstAdded), ids.indexOf(lastAdded));
    if (stick) {
      followLatest = true;
      options.root.scrollTop = options.root.scrollHeight;
    } else if (anchor && anchorTop !== undefined) {
      options.root.scrollTop += anchor.getBoundingClientRect().top - anchorTop;
    }
  }

  async function loadPage(targetPage: number): Promise<void> {
    if (loading || destroyed || !hasMore) return;
    loading = true;
    const currentGeneration = generation;
    let loaded = false;
    try {
      const items = await options.load(targetPage);
      if (destroyed || currentGeneration !== generation) return;
      loaded = true;
      hasMore = items.length >= options.pageSize;
      page = targetPage;
      merge(items);
      if (!records.size) options.root.replaceChildren(options.empty());
    } catch (error) {
      if (!destroyed && currentGeneration === generation) options.onError(error);
    } finally {
      // An old request must not unlock or paginate a newer conversation load.
      if (!destroyed && currentGeneration === generation) {
        loading = false;
        if (loaded && hasMore && nearTop()) void loadPage(page + 1);
      }
    }
  }

  async function reset(): Promise<void> {
    generation += 1;
    page = 0;
    loading = false;
    hasMore = true;
    followLatest = true;
    for (const { node } of records.values()) {
      observer.unobserve(node);
      releaseMessageMedia(node);
    }
    deleted.clear();
    updates.clear();
    records.clear();
    ids.length = 0;
    options.root.replaceChildren();
    await loadPage(1);
  }

  async function refresh(): Promise<void> {
    const currentGeneration = generation;
    try {
      const items = await options.load(1);
      if (!destroyed && currentGeneration === generation) merge(items);
    } catch (error) {
      if (!destroyed && currentGeneration === generation) options.onError(error);
    }
  }

  function redraw(): void {
    if (destroyed) return;
    for (const [id, record] of records) {
      const node = options.render(record.item);
      node.dataset.messageId = String(id);
      observer.unobserve(record.node);
      releaseMessageMedia(record.node);
      record.node.replaceWith(node);
      record.node = node;
      observer.observe(node);
    }
    updateGroups(0, ids.length - 1);
  }

  function update(item: T): void {
    if (destroyed) return;
    const id = options.key(item);
    if (deleted.has(id)) return;
    updates.set(id, item);
    const record = records.get(id);
    if (!record || JSON.stringify(record.item) === JSON.stringify(item)) return;
    const node = options.render(item);
    node.dataset.messageId = String(id);
    observer.unobserve(record.node);
    releaseMessageMedia(record.node);
    record.node.replaceWith(node);
    record.item = item;
    record.node = node;
    observer.observe(node);
    updateGroups(ids.indexOf(id));
  }

  function remove(id: number): void {
    if (destroyed) return;
    deleted.add(id);
    updates.delete(id);
    const record = records.get(id);
    if (!record) return;
    observer.unobserve(record.node);
    releaseMessageMedia(record.node);
    record.node.remove();
    records.delete(id);
    const index = ids.indexOf(id);
    ids.splice(index, 1);
    updateGroups(index);
    if (!records.size) options.root.replaceChildren(options.empty());
  }

  function onScroll(): void {
    followLatest = nearBottom();
    if (nearTop() && hasMore && !loading) void loadPage(page + 1);
  }
  options.root.addEventListener("scroll", onScroll);
  return {
    reset, refresh, redraw, update, remove,
    append: (item, scrollToLatest = false) => merge([item], scrollToLatest),
    destroy() {
      destroyed = true;
      observer.disconnect();
      for (const { node } of records.values()) releaseMessageMedia(node);
      options.root.removeEventListener("scroll", onScroll);
    },
  };
}
