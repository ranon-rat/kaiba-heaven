export function pageSignal(): AbortSignal {
  const controller = new AbortController();
  document.addEventListener("page:leave", () => {
    controller.abort();
  }, { once: true });
  return controller.signal;
}
