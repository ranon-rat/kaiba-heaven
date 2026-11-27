const selected = new Map<string, string>();
let images: Promise<string[]> | undefined;
let activeSection = "";

function sectionName(screen: string): string {
  if (screen === "profile" || screen.startsWith("user")) {
    return "users";
  }
  if (screen.startsWith("music")) {
    return "music";
  }
  if (screen.startsWith("post")) {
    return "posts";
  }
  if (screen.startsWith("playlist")) {
    return "playlists";
  }
  return screen;
}

async function loadImages(): Promise<string[]> {
  const response = await fetch("/images/backgrounds.json");
  if (!response.ok) {
    return [];
  }
  const value: unknown = await response.json();
  if (!Array.isArray(value)) {
    return [];
  }
  return value.filter((item: unknown): item is string => {
    return typeof item === "string" && item.startsWith("/images/") && !item.includes("..");
  });
}

export async function applyBackground(screen: string): Promise<void> {
  const section = sectionName(screen);
  activeSection = section;
  if (screen === "login" || screen === "password-reset") {
    const image = "/images/watchdog%20eyes.gif";
    selected.set(section, image);
    document.body.style.setProperty("--section-background", `url(${JSON.stringify(image)})`);
    return;
  }
  try {
    images ??= loadImages();
    const available = await images;
    if (!available.length || activeSection !== section) {
      return;
    }
    let image = selected.get(section);
    if (!image) {
      const unused = available.filter((item) => ![...selected.values()].includes(item));
      const pool = unused.length ? unused : available;
      image = pool[Math.floor(Math.random() * pool.length)];
      selected.set(section, image);
    }
    document.body.style.setProperty("--section-background", `url(${JSON.stringify(image)})`);
  } catch {
    // Keep the CSS fallback if the image manifest cannot be read.
  }
}
