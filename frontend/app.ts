import { mountPlaylists, mountPlaylist } from "./pages/playlists.js";
import { mountPlaylistEditor } from "./pages/playlist-editor.js";
import { mountPlaylistTracks } from "./pages/playlist-tracks.js";
import { applyBackground } from "./lib/backgrounds.js";
import { clearToken, getToken, tokenKey } from "./lib/api/base.js";
import { Role } from "./lib/api/roles.js";
import { logout } from "./lib/api/session.js";
import { me } from "./lib/api/users.js";
import type { User } from "./lib/api/types.js";
import { errorMessage, find, notice } from "./lib/dom.js";
import { image } from "./lib/media.js";
import { navigate, scrollToAnchor, setupNavigation } from "./lib/navigation.js";
import { roleLabel } from "./lib/permissions.js";
import { setupPlayer, stopPlayer } from "./lib/player.js";
import { mountAuth } from "./pages/auth.js";
import { mountCatkeys, mountRequests } from "./pages/admin.js";
import { mountMusicDetail, mountMusicSearch } from "./pages/music.js";
import { mountPostEditor } from "./pages/post-editor.js";
import { mountMusicEditor } from "./pages/music-editor.js";
import { mountPost, mountPosts } from "./pages/posts.js";
import { mountProfile, mountUserEditor, mountUsers } from "./pages/users.js";
import { mountNotifications } from "./pages/notifications.js";
import { mountDMs } from "./pages/dms.js";
import { mountChannels } from "./pages/channels.js";
import { clearDeviceVaults } from "./lib/crypto/device-vault.js";
import { clearUnlocked } from "./lib/crypto/session.js";
import { refreshNotificationCount } from "./lib/ui/notification-count.js";

function closeMenu(): void {
  find<HTMLElement>("#sidebar").classList.remove("is-open");
  find<HTMLElement>("#menu-toggle").setAttribute("aria-expanded", "false");
  find<HTMLElement>("#menu-backdrop").hidden = true;
}

function updateShell(user: User): void {
  for (const node of document.querySelectorAll<HTMLElement>("[data-username]")) {
    node.textContent = `@${user.username}`;
  }
  for (const node of document.querySelectorAll<HTMLElement>("[data-name]")) {
    node.textContent = user.name;
  }
  find<HTMLElement>("#sidebar-role").textContent = roleLabel(user.role_id);
  const avatar = find<HTMLElement>("#sidebar-avatar");
  avatar.replaceChildren(image(user.profile_picture_url, user.username, "avatar"));
  for (const node of document.querySelectorAll<HTMLElement>("[data-admin]")) {
    node.hidden = user.role_id === Role.Normal;
  }
  for (const node of document.querySelectorAll<HTMLElement>("[data-superadmin]")) {
    node.hidden = user.role_id !== Role.Superadmin;
  }
  const pathname = location.pathname;
  const profileID = new URLSearchParams(location.search).get("id");
  const ownProfile = profileID === null || Number(profileID) === user.id;
  for (const anchor of document.querySelectorAll<HTMLAnchorElement>("[data-nav]")) {
    const section = anchor.dataset.nav;
    const active = section === "profile"
      ? ownProfile && (pathname === "/index.html" || pathname === "/" || pathname === "/users/profile.html")
      : section === "users"
        ? pathname === "/users/index.html" || pathname === "/users/edit.html"
        : pathname.startsWith(`/${section}/`);
    if (active) {
      anchor.setAttribute("aria-current", "page");
    } else {
      anchor.removeAttribute("aria-current");
    }
  }
}

async function mountPage(): Promise<void> {
  const page = find<HTMLElement>("#page");
  const screen = page.dataset.page ?? "profile";
  const isPublic = screen === "login" || screen === "password-reset";
  document.body.dataset.screen = screen;
  void applyBackground(screen);
  document.body.dataset.auth = isPublic ? "public" : "private";
  closeMenu();
  const status = find<HTMLElement>("#page-status");
  status.hidden = true;
  const token = getToken();
  void refreshNotificationCount();
  if (!token) {
    if (isPublic) {
      mountAuth(screen === "password-reset");
    } else {
      await navigate("/login/index.html");
    }
    return;
  }
  let viewer: User;
  try {
    viewer = await me();
  } catch (error) {
    if (!page.isConnected) {
      return;
    }
    const expired = error instanceof Error && "status" in error && error.status === 401;
    if (expired) {
      if (expiringSession) return;
      clearToken();
      clearUnlocked();
      clearDeviceVaults();
      stopPlayer();
      if (!isPublic) {
        await navigate("/login/index.html");
        return;
      }
    }
    if (isPublic) {
      mountAuth(screen === "password-reset");
    } else {
      notice(status, errorMessage(error), "error");
    }
    return;
  }
  if (!page.isConnected) {
    return;
  }
  if (isPublic) {
    await navigate("/users/profile.html");
    return;
  }
  updateShell(viewer);
  try {
    switch (screen) {
      case "profile":
        await mountProfile(viewer);
        break;
      case "users":
        mountUsers(viewer);
        break;
      case "user-edit":
        await mountUserEditor(viewer);
        break;
      case "music":
        await mountMusicSearch();
        break;
      case "music-detail":
        await mountMusicDetail(viewer);
        break;
      case "posts":
        mountPosts();
        break;
      case "post-edit":
        await mountPostEditor(viewer);
        break;
      case "music-edit":
        await mountMusicEditor(viewer);
        break;
      case "post-detail":
        await mountPost(viewer);
        break;
      case "playlists":
        mountPlaylists();
        break;
      case "notifications":
        mountNotifications();
        break;
      case "dms":
        await mountDMs(viewer);
        break;
      case "channels":
        await mountChannels(viewer);
        break;
      case "playlist-detail":
        await mountPlaylist(viewer);
        break;
      case "playlist-edit":
        await mountPlaylistEditor(viewer);
        break;
      case "playlist-tracks":
        await mountPlaylistTracks(viewer);
        break;
      case "catkeys":
        if (viewer.role_id === Role.Normal) {
          throw new Error("This section is available to administrators.");
        }
        await mountCatkeys(viewer);
        break;
      case "password-requests":
        if (viewer.role_id !== Role.Superadmin) {
          throw new Error("This section is available to the superadmin.");
        }
        mountRequests(viewer);
        break;
    }
  } catch (error) {
    if (page.isConnected) {
      notice(status, errorMessage(error), "error");
    }
  }
  page.querySelector<HTMLElement>("h1")?.focus({ preventScroll: true });
  scrollToAnchor();
}

find<HTMLElement>("#menu-toggle").addEventListener("click", () => {
  const sidebar = find<HTMLElement>("#sidebar");
  const opened = sidebar.classList.toggle("is-open");
  find<HTMLElement>("#menu-toggle").setAttribute("aria-expanded", String(opened));
  find<HTMLElement>("#menu-backdrop").hidden = !opened;
});
find<HTMLElement>("#menu-backdrop").addEventListener("click", closeMenu);
window.addEventListener("keydown", (event) => {
  if (event.key === "Escape") {
    closeMenu();
  }
});
find<HTMLButtonElement>("#logout").addEventListener("click", () => {
  const control = find<HTMLButtonElement>("#logout");
  control.disabled = true;
  void logout().then(async () => {
    clearToken();
    clearUnlocked();
    clearDeviceVaults();
    stopPlayer();
    await navigate("/login/index.html");
  }).catch((error: unknown) => {
    notice(find<HTMLElement>("#page-status"), errorMessage(error), "error");
  }).finally(() => {
    control.disabled = false;
  });
});
window.addEventListener("storage", (event) => {
  if (event.key === tokenKey) {
    clearUnlocked();
    if (!event.newValue) clearDeviceVaults();
    stopPlayer();
    void navigate(location.href);
  }
});
let expiringSession = false;
document.addEventListener("auth:expired", () => {
  if (expiringSession) return;
  expiringSession = true;
  clearToken();
  clearUnlocked();
  clearDeviceVaults();
  stopPlayer();
  void navigate("/login/index.html").finally(() => { expiringSession = false; });
});
document.addEventListener("page:ready", () => {
  void mountPage();
});
setupNavigation();
setupPlayer();
window.addEventListener("focus", () => {
  void refreshNotificationCount();
});
void mountPage();
