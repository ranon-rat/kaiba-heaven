import { setupPasswordVisibility } from "../lib/ui/password-visibility.js";
import { configureMessagePassword, storeUnlocked, unlockLocalMessages } from "../lib/crypto/session.js";
import { saveDeviceVault } from "../lib/crypto/device-vault.js";
import { Role } from "../lib/api/roles.js";
import * as api from "../lib/api/users.js";
import { searchMusic } from "../lib/api/music.js";
import { byUser } from "../lib/api/posts.js";
import { clearToken } from "../lib/api/base.js";
import type { User } from "../lib/api/types.js";
import { button, element, errorMessage, find, formValue, link, notice, submit } from "../lib/dom.js";
import { image } from "../lib/media.js";
import { navigate } from "../lib/navigation.js";
import { pageSignal } from "../lib/page-signal.js";
import { canDisableUser, canEditUser, roleLabel } from "../lib/permissions.js";
import { musicCard, postCard, userCard } from "../lib/ui/cards.js";
import { setupSearch } from "../lib/ui/search.js";

export function mountUsers(viewer: User): void {
  const create = find<HTMLElement>("#create-user-link");
  create.hidden = viewer.role_id === Role.Normal;
  const form = find<HTMLFormElement>("#search-form");
  setupSearch<User>(form, async (page) => {
    const role = formValue(form, "role");
    const search = formValue(form, "search");
    const disabled = formValue(form, "disable");
    const result = await api.searchUsers({
      search: search ? `%${search}%` : undefined,
      role: role || undefined,
      disable: disabled || undefined,
      page,
      "order-by": 2,
      desc: true,
    });
    return { items: result.users ?? [], hasMore: result.hasMore };
  }, (user) => userCard(user, viewer));
}

export async function mountProfile(viewer: User): Promise<void> {
  const value = new URLSearchParams(location.search).get("id");
  const id = value === null ? viewer.id : Number(value);
  if (!Number.isInteger(id) || id < 1) {
    throw new Error("Choose a member from the directory.");
  }
  const root = find<HTMLElement>("#profile");
  const user = id === viewer.id ? viewer : await api.getUser(id);
  if (!root.isConnected) {
    return;
  }
  const banner = image(user.profile_banner_url, "", "profile-banner banner-image");
  const info = element("div", "profile-info");
  const identity = element("div", "profile-identity");
  const title = element("div");
  title.append(element("span", "eyebrow", roleLabel(user.role_id)), element("h1", "", user.name));
  title.append(element("p", "muted", `@${user.username}`));
  identity.append(image(user.profile_picture_url, user.username, "avatar avatar-profile"), title);
  const actions = element("div", "profile-actions");
  if (user.id !== viewer.id && !user.disable) {
    actions.append(link("Message", `/dms/index.html?user-id=${user.id}`, "button button-secondary"));
  }
  if (canEditUser(viewer, user)) {
    actions.append(link("Edit profile", `/users/edit.html?id=${user.id}`, "button button-secondary"));
  }
  if (canDisableUser(viewer, user)) {
    const toggle = button(user.disable ? "Reactivate" : "Disable user", () => {
      if (!confirm(`${user.disable ? "Reactivate" : "Disable"} @${user.username}?`)) {
        return;
      }
      toggle.disabled = true;
      void api.disableUser(user.id, !user.disable).then(() => navigate(location.href)).catch((error: unknown) => {
        notice(find<HTMLElement>("#page-status"), errorMessage(error), "error");
        toggle.disabled = false;
      });
    });
    actions.append(toggle);
  }
  if (user.disable) {
    actions.append(element("span", "tag tag-category", "Account disabled"));
  }
  info.append(identity, actions);
  root.replaceChildren(banner, info);
  find<HTMLAnchorElement>("#profile-music-link").href = `/music/index.html?author=${encodeURIComponent(user.username)}`;
  find<HTMLAnchorElement>("#profile-posts-link").href = `/posts/index.html?author=${encodeURIComponent(user.username)}`;
  const musicRoot = find<HTMLElement>("#profile-music");
  const postsRoot = find<HTMLElement>("#profile-posts");
  await Promise.all([
    (async () => {
      try {
        const tracks = (await searchMusic({ author: user.username, page: 1 }) ?? []).filter((track) => track.created_by === user.id);
        if (!musicRoot.isConnected) {
          return;
        }
        musicRoot.replaceChildren(...tracks.slice(0, 4).map((track) => musicCard(track, tracks)));
        if (!tracks.length) {
          musicRoot.append(element("p", "empty-state", "No music shared yet."));
        }
      } catch (error) {
        musicRoot.replaceChildren(element("p", "notice", errorMessage(error)));
      }
    })(),
    (async () => {
      try {
        const posts = await byUser(user.id) ?? [];
        if (!postsRoot.isConnected) {
          return;
        }
        postsRoot.replaceChildren(...posts.slice(0, 4).map(postCard));
        if (!posts.length) {
          postsRoot.append(element("p", "empty-state", "No posts shared yet."));
        }
      } catch (error) {
        postsRoot.replaceChildren(element("p", "notice", errorMessage(error)));
      }
    })(),
  ]);
}

export async function mountUserEditor(viewer: User): Promise<void> {
  setupPasswordVisibility(find<HTMLElement>("#page"));
  const params = new URLSearchParams(location.search);
  const isNew = params.get("new") === "true";
  const id = Number(params.get("id") ?? viewer.id);
  const form = find<HTMLFormElement>("#user-form");
  const status = find<HTMLElement>("#user-status");
  const passwordForm = find<HTMLFormElement>("#password-form");
  const target = isNew ? null : await api.getUser(id);
  if (!form.isConnected) {
    return;
  }
  if ((isNew && viewer.role_id === Role.Normal) || (target && !canEditUser(viewer, target))) {
    form.hidden = true;
    passwordForm.hidden = true;
    throw new Error("You do not have permission to edit this account.");
  }
  find<HTMLElement>("#editor-title").textContent = isNew ? "Add a member" : "Edit profile";
  find<HTMLElement>("#new-password-field").hidden = !isNew;
  find<HTMLInputElement>('[name="password"]', form).required = isNew;
  const role = find<HTMLSelectElement>('[name="role_id"]', form);
  if (viewer.role_id !== Role.Superadmin) {
    role.value = String(Role.Normal);
    role.disabled = true;
  }
  if (target) {
    find<HTMLInputElement>('[name="username"]', form).value = target.username;
    find<HTMLInputElement>('[name="name"]', form).value = target.name;
    role.value = String(target.role_id);
    if (target.id === viewer.id) {
      role.disabled = true;
    }
  }
  passwordForm.hidden = isNew || (viewer.role_id !== Role.Superadmin && target?.id !== viewer.id);
  const passwordSignal = pageSignal();
  const dmPasswordForm = find<HTMLFormElement>("#dm-password-form");
  dmPasswordForm.hidden = isNew || target?.id !== viewer.id;
  dmPasswordForm.addEventListener("submit", (event) => {
    event.preventDefault();
    if (isNew || target?.id !== viewer.id) return;
    const dmStatus = find<HTMLElement>("#dm-password-status");
    void submit(dmPasswordForm,dmStatus,async () => {
      const data = new FormData(dmPasswordForm), password = String(data.get("password") ?? "");
      if (password !== data.get("confirmation")) throw new Error("The message passwords do not match.");
      let current;
      try { current = await unlockLocalMessages(viewer.id,String(data.get("current_password") ?? "")); }
      catch { throw new Error("The current message password is incorrect or messages have not been set up yet."); }
      if (passwordSignal.aborted) return;
      const configured = await configureMessagePassword(viewer.id,password,current.info,current.keys);
      if (passwordSignal.aborted) return;
      storeUnlocked(configured.keys,configured.info);
      await saveDeviceVault(viewer.id,password,configured.keys,configured.info);
      if (passwordSignal.aborted) return;
      dmPasswordForm.reset();
      notice(dmStatus,"Message password updated. Your messages were preserved.","success");
    });
  });
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    void submit(form, status, async () => {
      const body = new FormData(form);
      body.set("role_id", role.value);
      if (target) {
        body.set("id", String(target.id));
        body.delete("password");
      }
      for (const name of ["profile_picture", "banner_picture"]) {
        const file = body.get(name);
        if (file instanceof File && file.size === 0) {
          body.delete(name);
        }
      }
      const result = await api.saveUser(body, isNew);
      await navigate(`/users/profile.html?id=${result.id ?? target?.id}`);
    });
  });
  passwordForm.addEventListener("submit", (event) => {
    event.preventDefault();
    const passwordStatus = find<HTMLElement>("#password-status");
    void submit(passwordForm, passwordStatus, async () => {
      const body = new FormData(passwordForm);
      const password = String(body.get("new_password") ?? "");
      if (password !== body.get("confirmation")) {
        throw new Error("The passwords do not match.");
      }
      notice(passwordStatus, "Verifying…");
      await api.changePassword(id, password, passwordSignal);
      if (!passwordForm.isConnected || passwordSignal.aborted) {
        return;
      }
      if (id === viewer.id) {
        clearToken();
        await navigate("/login/index.html");
      } else {
        passwordForm.reset();
        notice(passwordStatus, "Password changed.", "success");
      }
    });
  });
}
