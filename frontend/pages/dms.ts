import { setupPasswordVisibility } from "../lib/ui/password-visibility.js";
import * as api from "../lib/api/messages.js";
import { getToken, setToken } from "../lib/api/base.js";
import { login, logout } from "../lib/api/session.js";
import type { CipherKey, DirectMessageEvent, Message, WhoTalkedTo } from "../lib/api/messages.js";
import { searchUsers, getUser } from "../lib/api/users.js";
import type { KeyInfo, User } from "../lib/api/types.js";
import {
  decryptFromSender,
  decryptMessage,
  decryptWithPassword,
  encryptForRecipient,
  encryptMessage,
  encryptWithPassword,
  usesMessagePassword,
} from "../lib/crypto/conversation.js";
import { hasDeviceVault, saveDeviceVault, unlockDeviceVault } from "../lib/crypto/device-vault.js";
import { navigate } from "../lib/navigation.js";
import { pageSignal } from "../lib/page-signal.js";
import { randomBase64 } from "../lib/crypto/base64.js";
import { deriveMessagePasswordKey, importPublicKey, unlockKeys } from "../lib/crypto/keys.js";
import {
  getUnlocked,
  getPreparedKeys,
  keySessionVersion,
  lockMessages,
  rememberAccountKeys,
  storeUnlocked,
  getMessageKeyInfo,
  unlockLocalMessages,
  resetMessages,
  configureMessagePassword,
  type UnlockedKeys,
} from "../lib/crypto/session.js";
import { dateLabel, element, errorMessage, find, formValue, notice, submit } from "../lib/dom.js";
import { image } from "../lib/media.js";
import { markdown } from "../lib/markdown.js";
import { messageRow } from "../lib/ui/message-header.js";
import { messageActions } from "../lib/ui/message-actions.js";
import { attachments } from "../lib/ui/attachments.js";
import { createMessageFeed, type MessageFeed } from "../lib/ui/message-feed.js";
import { messageBack, setupMessaging } from "../lib/ui/messaging.js";
import { connectMessages } from "../lib/ws.js";

const outgoing = new Map<number, string>();
const incoming = new Map<number, string>();
const users = new Map<number, User>();
const conversations = new Map<number, WhoTalkedTo>();

let viewer: User;
let messaging: ReturnType<typeof setupMessaging>;
function currentKeys(): UnlockedKeys {
  const keys = getUnlocked(viewer.id);
  if (!keys) throw new Error("Unlock your messages first.");
  return keys;
}
let activeUser: User | null = null;
let feed: MessageFeed<Message> | null = null;
let closeSocket: (() => void) | null = null;

async function userByID(id: number): Promise<User> {
  const cached = users.get(id);
  if (cached) {
    return cached;
  }
  const user = await getUser(id);
  users.set(id, user);
  return user;
}

async function decryptOutgoingSecret(value: string): Promise<string> {
  return decryptWithPassword(value,currentKeys().passwordKey);
}

async function loadSecrets(): Promise<void> {
  outgoing.clear();
  incoming.clear();
  const keys = await api.getCipherKeys();
  for (const key of keys) {
    try {
      if (key.from_id === viewer.id) {
        const secret = await decryptOutgoingSecret(key.encrypted_shared_secret);
        outgoing.set(key.towards_id, secret);
      } else if (key.towards_id === viewer.id) {
        const sender = await userByID(key.from_id);
        if (!sender.public_key) {
          continue;
        }
        const secret = await decryptFromSender(
          key.cipher_key,
          currentKeys().privateKey,
          await importPublicKey(sender.public_key),
        );
        incoming.set(key.from_id, secret);
      }
    } catch (error) {
      console.error("Could not unlock a conversation key.", error);
    }
  }
}

async function updateSecretFromKey(key: CipherKey): Promise<void> {
  try {
    if (key.from_id === viewer.id) {
      const secret = await decryptOutgoingSecret(key.encrypted_shared_secret);
      outgoing.set(key.towards_id, secret);
    } else if (key.towards_id === viewer.id) {
      const sender = await userByID(key.from_id);
      if (!sender.public_key) {
        return;
      }
      const secret = await decryptFromSender(
        key.cipher_key,
        currentKeys().privateKey,
        await importPublicKey(sender.public_key),
      );
      incoming.set(key.from_id, secret);
    }
  } catch (error) {
    console.error("Could not unlock the new conversation key.", error);
  }
}

async function ensureOutgoingSecret(userID: number): Promise<string> {
  const existing = outgoing.get(userID);
  if (existing) {
    return existing;
  }
  const recipient = await userByID(userID);
  if (!recipient.public_key) {
    throw new Error("This member has not set up encryption keys yet.");
  }
  const secret = randomBase64(32);
  const cipherKey = await encryptForRecipient(
    secret,
    currentKeys().privateKey,
    await importPublicKey(recipient.public_key),
  );
  const encryptedSharedSecret = await encryptWithPassword(secret, currentKeys().passwordKey,true);
  try {
    await api.newCipherKey({
      towards_id: userID,
      cipher_key: cipherKey,
      encrypted_shared_secret: encryptedSharedSecret,
    });
    outgoing.set(userID, secret);
    return secret;
  } catch (error) {
    // Another tab may have created the same directional key first.
    await loadSecrets();
    const existing = outgoing.get(userID);
    if (existing) {
      return existing;
    }
    throw error;
  }
}

function secretFor(message: Message): string | null {
  if (message.from_id === viewer.id) {
    return message.towards_id === null ? null : outgoing.get(message.towards_id) ?? null;
  }
  return incoming.get(message.from_id) ?? null;
}

async function decryptContent(message: Message): Promise<string> {
  if (!message.content) {
    return "";
  }
  const secret = secretFor(message);
  if (!secret) {
    return "[Encrypted message — key unavailable]";
  }
  try {
    return await decryptMessage(message.content, secret);
  } catch {
    return "[Unable to decrypt this message]";
  }
}

async function decryptPreview(item: WhoTalkedTo): Promise<string> {
  if (!item.last_message) {
    return "No messages yet";
  }
  const secret = item.from_id === viewer.id
    ? outgoing.get(item.towards_id)
    : incoming.get(item.from_id);
  if (!secret) {
    return "Encrypted message";
  }
  try {
    return await decryptMessage(item.last_message, secret);
  } catch {
    return "Encrypted message";
  }
}

function messageNode(message: Message): HTMLElement {
  const { row, bubble: article } = messageRow(message, viewer.id);
  const text = element("div", "message-text markdown", "Decrypting…");
  article.append(text);
  const actions = message.from_id === viewer.id ? messageActions(message, {
    read: async () => {
      if (!message.content) return "";
      const secret = secretFor(message);
      if (!secret) throw new Error("Unlock this conversation before editing the message.");
      return decryptMessage(message.content, secret);
    },
    encode: async (content: string) => {
      if (!message.towards_id) throw new Error("Message recipient is unavailable.");
      return encryptMessage(content, await ensureOutgoingSecret(message.towards_id));
    },
    changed: (updated) => {
      updateConversation(updated);
      if (updated.event === "deleted") feed?.remove(updated.id);
      else feed?.update(updated);
    },
    removed: (id) => {
      feed?.remove(id);
      updateConversation({ ...message, event: "deleted" });
    },
  }) : null;
  if (message.files_urls) {
    article.append(attachments(message.files_urls, message.files_types, actions ? { ids: message.files_ids, remove: actions.removeFile } : undefined));
  }
  if (actions) article.append(actions.root);
  void decryptContent(message).then((content) => {
    if (article.isConnected) {
      text.replaceChildren(markdown(content));
    }
  });
  return row;
}

function createFeed(user: User): MessageFeed<Message> {
  return createMessageFeed<Message>({
    root: find<HTMLElement>("#dm-messages"),
    pageSize: 18,
    load: (page) => api.getDirectMessages(user.id, page),
    render: messageNode,
    key: (message) => message.id,
    groupKey: (message) => message.from_id,
    empty: () => element("p", "empty-state", "No messages yet. Say hello."),
    onError: (error) => notice(find<HTMLElement>("#dm-status"), errorMessage(error), "error"),
  });
}

async function selectUser(user: User): Promise<void> {
  activeUser = user;
  const header = find<HTMLElement>("#dm-chat-header");
  const identity = element("div", "message-identity");
  identity.append(image(user.profile_picture_url, user.username, "avatar"), element("div"));
  const text = identity.lastElementChild as HTMLElement;
  text.append(element("strong", "", user.name), element("small", "", `@${user.username}`));
  header.replaceChildren(messageBack("conversations"), identity);
  find<HTMLFormElement>("#dm-form").hidden = false;
  for (const row of document.querySelectorAll<HTMLElement>("[data-dm-user]")) {
    row.dataset.active = String(Number(row.dataset.dmUser) === user.id);
    row.setAttribute("aria-current", row.dataset.active);
  }
  messaging.open(user.id);
  feed?.destroy();
  feed = createFeed(user);
  await feed.reset();
}

function conversationRow(item: WhoTalkedTo): HTMLElement {
  const row = element("button", "conversation-row");
  row.type = "button";
  row.dataset.dmUser = String(item.user_id);
  row.dataset.active = String(activeUser?.id === item.user_id);
  row.setAttribute("aria-current", row.dataset.active);
  const avatar = image(item.profile_picture_url, item.username, "avatar");
  const body = element("span", "conversation-body");
  const title = element("span", "conversation-title");
  title.append(element("strong", "", item.name), element("small", "", `@${item.username}`));
  const preview = element("span", "conversation-preview", "Encrypted message");
  body.append(title, preview);
  const time = element("time", "conversation-time", dateLabel(item.last_message_at));
  row.append(avatar, body, time);
  void decryptPreview(item).then((value) => {
    if (row.isConnected) {
      preview.textContent = value;
    }
  });
  row.addEventListener("click", () => {
    void userByID(item.user_id).then(selectUser).catch((error: unknown) => {
      notice(find<HTMLElement>("#page-status"), errorMessage(error), "error");
    });
  });
  return row;
}

function renderConversation(item: WhoTalkedTo): void {
  const root = document.querySelector<HTMLElement>("#dm-conversations");
  if (!root) return;
  root.querySelector(".empty-state")?.remove();
  root.querySelector(`[data-dm-user="${item.user_id}"]`)?.remove();
  const rows = [...root.querySelectorAll<HTMLElement>("[data-dm-user]")];
  const before = rows.find((row) => {
    const other = conversations.get(Number(row.dataset.dmUser));
    return other && (Date.parse(item.last_message_at) > Date.parse(other.last_message_at) ||
      (item.last_message_at === other.last_message_at && item.last_message_id > other.last_message_id));
  });
  root.insertBefore(conversationRow(item), before ?? null);
}

async function loadConversations(): Promise<void> {
  const items = await api.getTalkedTo();
  const root = find<HTMLElement>("#dm-conversations");
  conversations.clear();
  root.replaceChildren();
  for (const item of items) {
    conversations.set(item.user_id, item);
    renderConversation(item);
  }
  if (!items.length) root.append(element("p", "empty-state", "No conversations yet. Search for a member to start one."));
}

function updateConversation(message: Message, peer?: User): void {
  if (message.to_channel !== null || !document.querySelector("#dm-conversations")) return;
  const peerID = message.from_id === viewer.id ? message.towards_id : message.from_id;
  if (!peerID || (message.from_id !== viewer.id && message.towards_id !== viewer.id)) return;
  const previous = conversations.get(peerID);
  if (message.event === "deleted") {
    if (previous?.last_message_id !== message.id) return;
    // Only deleting the last preview requires data we don't already have.
    // Read that conversation, never reload the entire inbox.
    void api.getDirectMessages(peerID, 1).then((items) => {
      if (conversations.get(peerID) !== previous || !document.querySelector("#dm-conversations")) return;
      if (items.length) {
        conversations.set(peerID, { ...previous, last_message_id: 0, last_message: "" });
        updateConversation(items[0]!, peer);
      } else {
        conversations.delete(peerID);
        const root = find<HTMLElement>("#dm-conversations");
        root.querySelector(`[data-dm-user="${peerID}"]`)?.remove();
        if (!conversations.size) root.replaceChildren(element("p", "empty-state", "No conversations yet. Search for a member to start one."));
      }
    }).catch(() => undefined);
    return;
  }
  if (previous && message.id < (previous.last_message_id ?? 0)) return;
  if (previous && message.id === previous.last_message_id && (message.content ?? "") === previous.last_message) return;
  const known = peer ?? users.get(peerID) ?? (activeUser?.id === peerID ? activeUser : undefined);
  const incoming = message.from_id === peerID;
  const item: WhoTalkedTo = {
    user_id: peerID,
    name: known?.name ?? previous?.name ?? (incoming ? message.from_name : null) ?? "Member",
    username: known?.username ?? previous?.username ?? (incoming ? message.from_username : null) ?? "member",
    profile_picture_url: known?.profile_picture_url ?? previous?.profile_picture_url ?? (incoming ? message.from_profile_picture : null) ?? "",
    last_message_id: message.id,
    last_message: message.content ?? "",
    last_message_at: message.created_at,
    from_id: message.from_id,
    towards_id: message.towards_id!,
  };
  conversations.set(peerID, item);
  renderConversation(item);
}

async function handleEvent(value: unknown): Promise<void> {
  if (!document.querySelector("#dm-workspace")) {
    return;
  }
  const event = value as DirectMessageEvent;
  if (event.cipher_key?.id) {
    await updateSecretFromKey(event.cipher_key);
    for (const item of conversations.values()) renderConversation(item);
    if (activeUser) feed?.redraw();
  }
  const message = event.incoming_message;
  if (!message?.id) {
    return;
  }
  const belongs = activeUser !== null && (
    (message.from_id === activeUser.id && message.towards_id === viewer.id) ||
    (message.from_id === viewer.id && message.towards_id === activeUser.id)
  );
  if (belongs) {
    if (message.event === "deleted") feed?.remove(message.id);
    else if (message.event === "updated") feed?.update(message);
    else feed?.append(message);
  }
  updateConversation(message);
}

function connectSocket(): void {
  closeSocket?.();
  closeSocket = connectMessages("/messages/dms-ws", handleEvent);
}

function setupSearch(): void {
  const form = find<HTMLFormElement>("#dm-search-form");
  const results = find<HTMLElement>("#dm-search-results");
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const search = formValue(form, "search");
    if (!search) {
      results.replaceChildren();
      return;
    }
    void searchUsers({ search: `%${search}%`, page: 1, "order-by": 2, desc: true }).then((result) => {
      const matches = (result.users ?? []).filter((user) => user.id !== viewer.id);
      if (!matches.length) {
        results.replaceChildren(element("p", "empty-state", "No members found."));
        return;
      }
      results.replaceChildren(...matches.map((user) => {
        const row = element("button", "conversation-row");
        row.type = "button";
        row.append(image(user.profile_picture_url, user.username, "avatar"));
        const body = element("span", "conversation-body");
        body.append(element("strong", "", user.name), element("small", "", `@${user.username}`));
        row.append(body);
        row.addEventListener("click", () => {
          results.replaceChildren();
          form.reset();
          void selectUser(user).catch((error: unknown) => {
            notice(find<HTMLElement>("#page-status"), errorMessage(error), "error");
          });
        });
        return row;
      }));
    }).catch((error: unknown) => {
      notice(find<HTMLElement>("#page-status"), errorMessage(error), "error");
    });
  });
}

function setupComposer(): void {
  const form = find<HTMLFormElement>("#dm-form");
  const status = find<HTMLElement>("#dm-status");
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const target = activeUser;
    if (!target) {
      return;
    }
    void submit(form, status, async () => {
      const content = formValue(form, "content");
      const files = find<HTMLInputElement>('[name="file"]', form).files;
      if (!content && (!files || files.length === 0)) {
        throw new Error("Write a message or attach a file.");
      }
      const secret = await ensureOutgoingSecret(target.id);
      const body = new FormData();
      body.set("towards_id", String(target.id));
      body.set("content", content ? await encryptMessage(content, secret) : "");
      if (files) {
        for (const file of files) {
          body.append("file", file);
        }
      }
      const sent = await api.sendMessage(body);
      messaging.clear(target.id);
      if (activeUser?.id === target.id) {
        if (sent.message_data) feed?.append(sent.message_data, true);
        else await feed?.refresh();
      }
      if (sent.message_data) updateConversation(sent.message_data, target);
      notice(status, "Message sent.", "success");
    });
  });
}

async function start(): Promise<void> {
  await loadSecrets();
  messaging = setupMessaging("dm");
  setupSearch();
  setupComposer();
  await loadConversations();
  const target = Number(new URLSearchParams(location.search).get("user-id"));
  if (Number.isInteger(target) && target > 0 && target !== viewer.id) {
    try {
      await selectUser(await userByID(target));
    } catch (error) {
      console.error("Could not open the requested conversation.", error);
    }
  }
  connectSocket();
  document.addEventListener("page:leave", () => {
    closeSocket?.();
    feed?.destroy();
    feed = null;
    outgoing.clear();
    incoming.clear();
  }, { once: true });
}

export async function mountDMs(currentViewer: User): Promise<void> {
  viewer = currentViewer;
  activeUser = null;
  feed?.destroy();
  feed = null;
  outgoing.clear();
  incoming.clear();
  users.clear();
  conversations.clear();
  const unlockPanel = find<HTMLElement>("#dm-unlock");
  setupPasswordVisibility(unlockPanel);
  const workspace = find<HTMLElement>("#dm-workspace");
  const signal = pageSignal();
  const keys = getUnlocked(viewer.id);
  if (keys) {
    unlockPanel.hidden = true;
    workspace.hidden = false;
    find<HTMLButtonElement>("#dm-lock").addEventListener("click", () => {
      closeSocket?.();
      outgoing.clear();
      incoming.clear();
      lockMessages();
      void navigate(location.href);
    });
    await start();
    return;
  }
  workspace.hidden = true;
  unlockPanel.hidden = false;
  const ready = getPreparedKeys(viewer.id);
  let info: KeyInfo = getMessageKeyInfo(viewer.id,viewer.public_key);
  if (signal.aborted) return;
  const status = find<HTMLElement>("#dm-unlock-status");
  let saved = false;
  try { saved = await hasDeviceVault(viewer.id, info); }
  catch (error) { notice(status, errorMessage(error), "error"); }
  if (signal.aborted) return;
  const unlockForm = find<HTMLFormElement>("#dm-unlock-form");
  const setupForm = find<HTMLFormElement>("#dm-device-form");
  const cipherKeys = await api.getCipherKeys();
  if (signal.aborted) return;
  const protectedSecrets = cipherKeys.some(item => item.from_id === viewer.id && usesMessagePassword(item.encrypted_shared_secret));
  const needsSetup = !saved && !protectedSecrets && Boolean(ready);
  const showPasswordForm = (setup: boolean): void => {
    unlockForm.hidden = setup;
    setupForm.hidden = !setup;
    find<HTMLElement>("#dm-unlock-title").textContent = setup ? "Set your message password" : "Unlock your messages";
    find<HTMLElement>("#dm-unlock-description").textContent = setup
      ? "Choose a message password."
      : "Enter your message password to open the encrypted copy on this browser.";
  };
  showPasswordForm(needsSetup);
  const back = find<HTMLButtonElement>("#dm-back-unlock");
  back.addEventListener("click", () => {
    showPasswordForm(false);
    back.hidden = true;
    status.hidden = true;
  });
  find<HTMLButtonElement>("#dm-reset").hidden = !info.public_key;
  setupReset(currentViewer, unlockForm, setupForm, back, status, signal);
  setupForm.addEventListener("submit", (event) => {
    event.preventDefault();
    void submit(setupForm, status, async () => {
      const data = new FormData(setupForm), password = String(data.get("password") ?? "");
      const current = saved || protectedSecrets ? await unlockLocalMessages(viewer.id,password) : null;
      const configured = current ?? await configureMessagePassword(viewer.id,password,info);
      if (signal.aborted) return;
      info = configured.info;
      await saveDeviceVault(viewer.id,password,configured.keys,configured.info);
      if (signal.aborted) return;
      storeUnlocked(configured.keys,configured.info);
      setupForm.reset();
      await navigate(location.href);
    });
  });
  unlockForm.addEventListener("submit", (event) => {
    event.preventDefault();
    void submit(unlockForm, status, async () => {
      const password = String(new FormData(unlockForm).get("password") ?? "");
      try {
        if (saved) {
          const keys = await unlockDeviceVault(viewer.id,password,info);
          if (signal.aborted) return;
          storeUnlocked(keys,info);
        } else {
          let restored;
          try { restored = await unlockLocalMessages(viewer.id,password); }
          catch { throw new Error("The message password could not unlock your local messages."); }
          if (signal.aborted) return;
          await saveDeviceVault(viewer.id,password,restored.keys,restored.info);
          if (signal.aborted) return;
          storeUnlocked(restored.keys,restored.info);
        }
      } catch (error) {
        if (signal.aborted) return;
        showPasswordForm(true);
        back.hidden = false;
        find<HTMLInputElement>('[name="password"]',setupForm).focus();
        throw error;
      }
      unlockForm.reset();
      await navigate(location.href);
    });
  });
}

function setupReset(
  account: User,
  unlockForm: HTMLFormElement,
  setupForm: HTMLFormElement,
  back: HTMLButtonElement,
  status: HTMLElement,
  signal: AbortSignal,
): void {
  const button = find<HTMLButtonElement>("#dm-reset");
  const form = find<HTMLFormElement>("#dm-reset-form");
  const cancel = find<HTMLButtonElement>("#dm-cancel-reset", form);
  const title = find<HTMLElement>("#dm-unlock-title");
  const description = find<HTMLElement>("#dm-unlock-description");
  let previous = unlockForm;
  let previousTitle = "";
  let showBack = false;
  button.addEventListener("click", () => {
    previous = setupForm.hidden ? unlockForm : setupForm;
    previousTitle = title.textContent ?? "";
    showBack = !back.hidden;
    previous.hidden = back.hidden = button.hidden = status.hidden = true;
    title.textContent = "Reset your message password";
    description.hidden = true;
    form.hidden = false;
    find<HTMLInputElement>('[name="account_password"]', form).focus();
  });
  cancel.addEventListener("click", () => {
    form.reset();
    form.hidden = status.hidden = true;
    previous.hidden = button.hidden = false;
    back.hidden = !showBack;
    title.textContent = previousTitle;
    description.hidden = false;
    button.focus();
  });
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    void submit(form, status, async () => {
      const data = new FormData(form);
      const accountPassword = String(data.get("account_password") ?? "");
      const password = String(data.get("password") ?? "");
      if (password !== data.get("confirmation")) throw new Error("The message passwords do not match.");
      const currentToken = getToken();
      cancel.disabled = true;
      try {
        const { token, key_info: info } = await login(account.username, accountPassword, signal);
        if (info.id !== account.id) throw new Error("The account session has changed.");
        const accountKeys = await unlockKeys(accountPassword, info);
        const keys = { ...accountKeys, passwordKey: await deriveMessagePasswordKey(password, accountKeys.publicKey) };
        if (signal.aborted || currentToken !== getToken()) return;
        await logout();
        if (currentToken !== getToken()) return;
        setToken(token);
        rememberAccountKeys(accountKeys, info, token, keySessionVersion());
        if (signal.aborted) return;
        await resetMessages();
        if (token !== getToken()) return;
        await saveDeviceVault(account.id, password, keys, info);
        if (signal.aborted) return;
        storeUnlocked(keys, info);
        form.reset();
        await navigate("/dms/index.html");
      } finally {
        cancel.disabled = false;
      }
    });
  });
}
