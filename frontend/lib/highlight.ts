declare global {
  interface Window {
    hljs?: {
      getLanguage(name: string): unknown;
      highlightElement(code: HTMLElement): void;
    };
  }
}

export function highlightCode(root: ParentNode): void {
  const highlighter = window.hljs;
  if (!highlighter) {
    return;
  }
  for (const code of root.querySelectorAll<HTMLElement>("pre > code")) {
    const language = code.className.match(/\blanguage-([\w+-]+)/)?.[1];
    if (language && !highlighter.getLanguage(language)) {
      continue;
    }
    highlighter.highlightElement(code);
  }
}
