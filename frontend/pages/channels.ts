import * as channelsAPI from "../lib/api/channels.js";
import type { BasicChannel, Channel } from "../lib/api/channels.js";
import * as messagesAPI from "../lib/api/messages.js";
import type { Message } from "../lib/api/messages.js";
import { Role } from "../lib/api/roles.js";
import type { User } from "../lib/api/types.js";
import { element, errorMessage, find, formValue, notice, submit } from "../lib/dom.js";
import { image } from "../lib/media.js";
import { markdown } from "../lib/markdown.js";
import { messageActions } from "../lib/ui/message-actions.js";
import { attachments } from "../lib/ui/attachments.js";
import { createMessageFeed, type MessageFeed } from "../lib/ui/message-feed.js";
import { messageBack, setupMessaging } from "../lib/ui/messaging.js";
import { connectMessages } from "../lib/ws.js";

let viewer: User;
let messaging: ReturnType<typeof setupMessaging>;
let channelList: BasicChannel[] = [];
let selection = 0;
let activeChannel: Channel | null = null;
let feed: MessageFeed<Message> | null = null;
let closeSocket: (() => void) | null = null;

function messageNode(message: Message): HTMLElement {
  const article = element("article", "message-bubble");
  if (message.from_id === viewer.id) {
    article.dataset.own = "true";
  }
  const meta = element("div", "message-meta");
  meta.append(
    element("strong", "", `@${message.from_username ?? "member"}`),
    element("time", "", new Date(message.created_at).toLocaleString()),
  );
  const text = element("div", "message-text markdown");
  text.append(markdown(message.content ?? ""));
  article.append(meta, text);
  const actions = message.from_id === viewer.id ? messageActions(message, {
    read: async () => message.content ?? "",
    encode: async (content: string) => content,
    changed: (updated) => {
      if (updated.event === "deleted") feed?.remove(updated.id);
      else feed?.update(updated);
    },
    removed: (id) => feed?.remove(id),
  }) : null;
  if (message.files_urls) {
    article.append(attachments(message.files_urls, message.files_types, actions ? { ids: message.files_ids, remove: actions.removeFile } : undefined));
  }
  if (actions) article.append(actions.root);
  return article;
}

function createFeed(channel: Channel): MessageFeed<Message> {
  return createMessageFeed<Message>({
    root: find<HTMLElement>("#channel-messages"),
    pageSize: 18,
    load: (page) => messagesAPI.getChannelMessages(channel.id, page),
    render: messageNode,
    key: (message) => message.id,
    empty: () => element("p", "empty-state", "No messages yet. Start the conversation."),
    onError: (error) => notice(find<HTMLElement>("#channel-status"), errorMessage(error), "error"),
  });
}

async function selectChannel(channel: BasicChannel): Promise<void> {
  const request = ++selection;
  const full = await channelsAPI.getChannel(channel.id);
  if (request !== selection || !document.querySelector("#channel-workspace")) return;
  activeChannel = full;
  const header = find<HTMLElement>("#channel-chat-header");
  const identity = element("div", "message-identity");
  identity.append(image(full.channel_image_url, full.name, "avatar"), element("div"));
  const text = identity.lastElementChild as HTMLElement;
  text.append(element("strong", "", full.name), element("small", "", full.description));
  header.replaceChildren(messageBack("channels"), identity);
  if (viewer.role_id === Role.Superadmin) {
    const edit = element("button", "button button-secondary button-small channel-edit", "Edit channel");
    const pencil = element("span", "icon icon-pencil");
    pencil.setAttribute("aria-hidden", "true");
    edit.prepend(pencil);
    edit.type = "button";
    edit.addEventListener("click", () => openEditor(full));
    header.append(edit);
  }
  find<HTMLFormElement>("#channel-form").hidden = false;
  for (const row of document.querySelectorAll<HTMLElement>("[data-channel-id]")) {
    row.dataset.active = String(Number(row.dataset.channelId) === channel.id);
    row.setAttribute("aria-current", row.dataset.active);
  }
  messaging.open(full.id);
  feed?.destroy();
  feed = createFeed(full);
  await feed.reset();
}

function channelRow(channel: BasicChannel): HTMLElement {
  const row = element("button", "conversation-row");
  row.type = "button";
  row.dataset.channelId = String(channel.id);
  row.dataset.active = String(activeChannel?.id === channel.id);
  row.setAttribute("aria-current", activeChannel?.id === channel.id ? "true" : "false");
  const body = element("span", "conversation-body");
  body.append(element("strong", "", channel.name));
  const hash = element("span", "channel-hash", "#");
  hash.setAttribute("aria-hidden", "true");
  row.append(hash, body);
  row.addEventListener("click", () => {
    void selectChannel(channel).catch((error: unknown) => {
      notice(find<HTMLElement>("#page-status"), errorMessage(error), "error");
    });
  });
  return row;
}

function renderChannels(): void {
  const query = find<HTMLInputElement>("#channel-filter").value.trim().toLowerCase();
  const filtered = channelList.filter((channel) => channel.name.toLowerCase().includes(query));
  const root = find<HTMLElement>("#channel-list");
  root.replaceChildren(...filtered.map(channelRow));
  if (!filtered.length) root.append(element("p", "empty-state", query ? "No matching channels." : "No channels yet."));
  find<HTMLElement>("#channel-count").textContent = String(channelList.length);
}

async function loadChannels(): Promise<void> {
  channelList = await channelsAPI.getChannels();
  renderChannels();
}

function handleEvent(value: unknown): void {
  if (!document.querySelector("#channel-messages")) {
    return;
  }
  const message = value as Message;
  if (message?.event === "channel-deleted" && message.to_channel) {
    removeChannel(message.to_channel);
    return;
  }
  if (!message?.id || message.to_channel === null) {
    return;
  }
  if (activeChannel && message.to_channel === activeChannel.id) {
    if (message.event === "deleted") feed?.remove(message.id);
    else if (message.event === "updated") feed?.update(message);
    else feed?.append(message);
  }
}

function connectSocket(): void {
  closeSocket?.();
  closeSocket = connectMessages("/messages/channels-ws", handleEvent);
}

function setupComposer(): void {
  const form = find<HTMLFormElement>("#channel-form");
  const status = find<HTMLElement>("#channel-status");
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const target = activeChannel;
    if (!target) {
      return;
    }
    void submit(form, status, async () => {
      const content = formValue(form, "content");
      const files = find<HTMLInputElement>('[name="file"]', form).files;
      if (!content && (!files || files.length === 0)) {
        throw new Error("Write a message or attach a file.");
      }
      const body = new FormData();
      body.set("to_channel", String(target.id));
      body.set("content", content);
      if (files) {
        for (const file of files) {
          body.append("file", file);
        }
      }
      const sent = await messagesAPI.sendMessage(body);
      messaging.clear(target.id);
      if (activeChannel?.id === target.id) {
        if (sent.message_data) feed?.append(sent.message_data, true);
        else await feed?.refresh();
      }
      notice(status, "Message sent.", "success");
    });
  });
}

let editingChannel: Channel | null = null;

function openEditor(channel: Channel | null): void {
  if (find<HTMLButtonElement>("#channel-editor-save").disabled) return;
  find<HTMLButtonElement>("#channel-editor-delete").hidden = channel === null;
  editingChannel = channel;
  const form = find<HTMLFormElement>("#channel-new-form");
  form.reset();
  find<HTMLInputElement>('[name="name"]', form).value = channel?.name ?? "";
  find<HTMLTextAreaElement>('[name="description"]', form).value = channel?.description ?? "";
  find<HTMLElement>("#channel-editor-title").textContent = channel ? "Edit channel" : "New channel";
  find<HTMLElement>("#channel-editor-save").textContent = channel ? "Save changes" : "Create channel";
  find<HTMLElement>("#channel-editor-status").hidden = true;
  find<HTMLDialogElement>("#channel-editor").showModal();
}

function removeChannel(id: number): void {
  if (!channelList.some((channel) => channel.id === id) && activeChannel?.id !== id && editingChannel?.id !== id) return;
  selection += 1;
  channelList = channelList.filter((channel) => channel.id !== id);
  renderChannels();
  if (editingChannel?.id === id) {
    find<HTMLDialogElement>("#channel-editor").close();
    editingChannel = null;
  }
  if (activeChannel?.id !== id) return;
  activeChannel = null;
  feed?.destroy();
  feed = null;
  find<HTMLElement>("#channel-chat-header").replaceChildren(element("p", "muted", "Select a channel."));
  find<HTMLElement>("#channel-messages").replaceChildren(element("p", "empty-state", "Choose a channel to join the conversation."));
  find<HTMLFormElement>("#channel-form").hidden = true;
  find<HTMLElement>("#channel-status").hidden = true;
  find<HTMLElement>("#channel-workspace").dataset.view = "list";
}

function setupEditor(): void {
  const form = find<HTMLFormElement>("#channel-new-form");
  const dialog = find<HTMLDialogElement>("#channel-editor");
  const status = find<HTMLElement>("#channel-editor-status");
  const add = find<HTMLButtonElement>("#channel-add");
  add.hidden = viewer.role_id !== Role.Superadmin;
  add.addEventListener("click", () => openEditor(null));
  const remove = find<HTMLButtonElement>("#channel-editor-delete");
  remove.addEventListener("click", () => {
    const target = editingChannel;
    if (!target || viewer.role_id !== Role.Superadmin || remove.disabled) return;
    if (!confirm(`Delete #${target.name} and all its messages and files? This cannot be undone.`)) return;
    remove.disabled = true;
    void submit(form, status, async () => {
      await channelsAPI.deleteChannel(target.id);
      removeChannel(target.id);
      dialog.close();
      notice(find<HTMLElement>("#page-status"), "Channel deleted.", "success");
    }).finally(() => { remove.disabled = false; });
  });
  for (const id of ["#channel-editor-close", "#channel-editor-cancel"]) {
    find<HTMLButtonElement>(id).addEventListener("click", () => dialog.close());
  }
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    if (viewer.role_id !== Role.Superadmin) return;
    void submit(form, status, async () => {
      const target = editingChannel;
      const name = formValue(form, "name");
      if (!name) throw new Error("Enter a channel name.");
      const body = new FormData();
      body.set("name", name);
      body.set("description", formValue(form, "description"));
      const file = find<HTMLInputElement>('[name="channel_image_url"]', form).files?.[0];
      if (file) body.set("channel_image_url", file);
      let id: number;
      if (target) {
        body.set("id", String(target.id));
        await channelsAPI.updateChannel(body);
        id = target.id;
      } else {
        id = (await channelsAPI.createChannel(body)).id;
      }
      await loadChannels();
      await selectChannel({ id, name });
      dialog.close();
      notice(find<HTMLElement>("#channel-status"), target ? "Channel updated." : "Channel created.", "success");
    });
  });
}

export async function mountChannels(currentViewer: User): Promise<void> {
  viewer = currentViewer;
  activeChannel = null;
  feed?.destroy();
  feed = null;
  messaging = setupMessaging("channel");
  setupComposer();
  setupEditor();
  find<HTMLInputElement>("#channel-filter").addEventListener("input", renderChannels);
  await loadChannels();
  connectSocket();
  document.addEventListener("page:leave", () => {
    selection += 1;
    closeSocket?.();
    feed?.destroy();
    feed = null;
  }, { once: true });

  const target = Number(new URLSearchParams(location.search).get("channel-id"));
  if (Number.isInteger(target) && target > 0) {
    try {
      await selectChannel({ id: target, name: "" });
    } catch (error) {
      console.error("Could not open the requested channel.", error);
    }
  }
}
