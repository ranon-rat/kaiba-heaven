export interface MessageFeed<T> {
  reset(): Promise<void>;
  refresh(): Promise<void>;
  redraw(): void;
  append(item: T, scrollToLatest?: boolean): void;
  destroy(): void;
}

export interface MessageFeedOptions<T> {
  root: HTMLElement;
  pageSize: number;
  load: (page: number) => Promise<T[]>;
  render: (item: T) => HTMLElement;
  key: (item: T) => number;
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
  const nearTop = (): boolean => options.root.scrollTop <= 48;
  const nearBottom = (): boolean =>
    options.root.scrollHeight - options.root.scrollTop - options.root.clientHeight < 96;

  const observer = new ResizeObserver(() => {
    if (!destroyed && followLatest) options.root.scrollTop = options.root.scrollHeight;
  });
  observer.observe(options.root);

  function merge(items: T[], forceLatest = false): void {
    if (destroyed) return;
    const stick = forceLatest || followLatest;
    const anchor = ids.map((id) => records.get(id)!.node)
      .find((node) => node.getBoundingClientRect().bottom > options.root.getBoundingClientRect().top);
    const anchorTop = anchor?.getBoundingClientRect().top;
    for (const item of items) {
      const id = options.key(item);
      if (records.has(id)) continue;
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
    }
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
    for (const { node } of records.values()) observer.unobserve(node);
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
      record.node.replaceWith(node);
      record.node = node;
      observer.observe(node);
    }
  }

  function onScroll(): void {
    followLatest = nearBottom();
    if (nearTop() && hasMore && !loading) void loadPage(page + 1);
  }
  options.root.addEventListener("scroll", onScroll);
  return {
    reset, refresh, redraw,
    append: (item, scrollToLatest = false) => merge([item], scrollToLatest),
    destroy() {
      destroyed = true;
      observer.disconnect();
      options.root.removeEventListener("scroll", onScroll);
    },
  };
}
