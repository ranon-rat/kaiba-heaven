export interface MessageFeed<T> {
  reset(): Promise<void>;
  append(item: T): void;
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
  const seen = new Set<number>();

  const nearTop = (): boolean => options.root.scrollTop <= 48;
  const nearBottom = (): boolean =>
    options.root.scrollHeight - options.root.scrollTop - options.root.clientHeight < 96;

  async function loadPage(targetPage: number, prepend: boolean): Promise<void> {
    if (loading || destroyed || !hasMore) {
      return;
    }
    loading = true;
    const currentGeneration = generation;
    let loaded = false;
    try {
      const items = await options.load(targetPage);
      loaded = true;
      if (destroyed || currentGeneration !== generation) {
        return;
      }
      // The API returns the newest page first; render it oldest to newest.
      items.reverse();
      if (items.length < options.pageSize) {
        hasMore = false;
      }
      if (targetPage === 1 && !items.length) {
        options.root.replaceChildren(options.empty());
        page = 1;
        return;
      }
      if (!items.length) {
        return;
      }

      const previousHeight = options.root.scrollHeight;
      const previousTop = options.root.scrollTop;
      const fragment = document.createDocumentFragment();
      let added = 0;
      for (const item of items) {
        const id = options.key(item);
        if (seen.has(id)) {
          continue;
        }
        seen.add(id);
        fragment.append(options.render(item));
        added += 1;
      }
      page = targetPage;
      if (!added) {
        return;
      }
      if (prepend) {
        options.root.prepend(fragment);
        options.root.scrollTop = previousTop + (options.root.scrollHeight - previousHeight);
      } else {
        options.root.append(fragment);
        options.root.scrollTop = options.root.scrollHeight;
      }
    } catch (error) {
      if (!destroyed && currentGeneration === generation) {
        options.onError(error);
      }
    } finally {
      loading = false;
      if (loaded && !destroyed && currentGeneration === generation && hasMore && nearTop()) {
        void loadPage(page + 1, true);
      }
    }
  }

  async function reset(): Promise<void> {
    generation += 1;
    page = 0;
    loading = false;
    hasMore = true;
    seen.clear();
    options.root.replaceChildren();
    await loadPage(1, false);
  }

  function append(item: T): void {
    const id = options.key(item);
    if (seen.has(id)) {
      return;
    }
    seen.add(id);
    const stickToBottom = nearBottom();
    options.root.querySelector(".empty-state")?.remove();
    options.root.append(options.render(item));
    if (stickToBottom) {
      options.root.scrollTop = options.root.scrollHeight;
    }
  }

  function onScroll(): void {
    if (nearTop() && hasMore && !loading) {
      void loadPage(page + 1, true);
    }
  }

  const observer = new ResizeObserver(() => {
    if (nearBottom()) options.root.scrollTop = options.root.scrollHeight;
  });
  observer.observe(options.root);
  options.root.addEventListener("scroll", onScroll);
  return {
    reset,
    append,
    destroy() {
      destroyed = true;
      observer.disconnect();
      options.root.removeEventListener("scroll", onScroll);
    },
  };
}
