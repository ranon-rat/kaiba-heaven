import { getToken } from "../api/base.js";
import * as messages from "../api/messages.js";
import { decryptWithPassword, encryptWithPassword, usesMessagePassword } from "./conversation.js";
import { getDeviceKeyInfo, hasDeviceVault, unlockDeviceVault } from "./device-vault.js";
import type { KeyInfo } from "../api/types.js";
import { deriveMessagePasswordKey, type UnlockedKeys } from "./keys.js";

export type { UnlockedKeys } from "./keys.js";
interface PreparedKeys { keys: UnlockedKeys; info: KeyInfo; token: string }
let unlocked: PreparedKeys | null = null;
let prepared: PreparedKeys | null = null;
let epoch = 0;

function purgeLegacy(): void {
  for (const key of ["kaiba.e2e.public", "kaiba.e2e.private", "kaiba.e2e.password"]) sessionStorage.removeItem(key);
}
purgeLegacy();

export function clearUnlocked(): void {
  epoch += 1;
  unlocked = null;
  prepared = null;
  purgeLegacy();
}

export function getPreparedKeys(userID: number): PreparedKeys | null {
  return prepared?.info.id === userID && prepared.token === getToken() ? prepared : null;
}

export function getUnlocked(userID?: number): UnlockedKeys | null {
  if (unlocked && unlocked.token !== getToken()) clearUnlocked();
  return unlocked && (userID === undefined || unlocked.info.id === userID) ? unlocked.keys : null;
}

export function storeUnlocked(keys: UnlockedKeys, info: KeyInfo): void {
  const token = getToken();
  if (!token || info.public_key !== keys.publicKey) throw new Error("The account session has changed.");
  unlocked = { keys, info, token };
  purgeLegacy();
}

export function lockMessages(): void {
  epoch += 1;
  unlocked = null;
  purgeLegacy();
}

export function keySessionVersion(): number { return epoch; }

export function rememberAccountKeys(keys: UnlockedKeys, info: KeyInfo, token: string, version: number): void {
  if (token !== getToken() || version !== epoch) return;
  prepared = {keys,info,token};
}

export async function configureMessagePassword(userID: number, password: string, info: KeyInfo, existingKeys?: UnlockedKeys): Promise<PreparedKeys> {
  const token = getToken(), version = epoch;
  if (!token || info.id !== userID) throw new Error("The account session has changed.");
  const legacy = existingKeys ? {keys:existingKeys} : getPreparedKeys(userID) ?? (getUnlocked(userID) ? unlocked : null);
  if (info.public_key && !legacy) throw new Error("The account identity is not available in this browser.");
  if (!legacy) throw new Error("The account identity is not available in this browser.");
  const generated: UnlockedKeys = {...legacy.keys,passwordKey:await deriveMessagePasswordKey(password,legacy.keys.publicKey)};
  if (token !== getToken() || version !== epoch) throw new DOMException("Session changed.","AbortError");
  const originalKeys: Array<{id:number;encrypted_shared_secret:string}> = [];
  const encryptedKeys: Array<{id:number;encrypted_shared_secret:string}> = [];
  if (legacy) {
    const existing = await messages.getCipherKeys();
    for (const item of existing) {
      if (item.from_id !== userID) continue;
      const source = usesMessagePassword(item.encrypted_shared_secret) ? legacy.keys : getPreparedKeys(userID)?.keys;
      if (!source) throw new Error("Sign out and sign in once to migrate existing conversation keys.");
      const secret = await decryptWithPassword(item.encrypted_shared_secret,source.passwordKey);
      originalKeys.push({id:item.id,encrypted_shared_secret:item.encrypted_shared_secret});
      encryptedKeys.push({id:item.id,encrypted_shared_secret:await encryptWithPassword(secret,generated.passwordKey,true)});
    }
  }
  if (token !== getToken() || version !== epoch) throw new DOMException("Session changed.","AbortError");
  // Use the existing key endpoints; passwords never leave this browser.
  const update = async (items: typeof encryptedKeys) => {
    for (let i = 0; i < items.length; i += 100) {
      if (token !== getToken()) throw new DOMException("Session changed.","AbortError");
      await messages.updateCipherKeys(items.slice(i,i + 100));
    }
  };
  try {
    await update(encryptedKeys);
  } catch (error) {
    await update(originalKeys);
    throw error;
  }
  if (token !== getToken() || version !== epoch) throw new DOMException("Session changed.","AbortError");
  return {keys:generated,info,token};
}

export function getMessageKeyInfo(userID: number, publicKey?: string | null): KeyInfo {
  const known = publicKey ?? getPreparedKeys(userID)?.keys.publicKey ?? getDeviceKeyInfo(userID)?.public_key ?? null;
  return {id:userID,public_key:known,encrypted_private_key:null};
}

export async function unlockLocalMessages(userID: number, password: string): Promise<PreparedKeys> {
  const token = getToken(), version = epoch;
  const info = getMessageKeyInfo(userID);
  const current = getPreparedKeys(userID);
  if (await hasDeviceVault(userID,info)) {
    const keys = await unlockDeviceVault(userID,password,info);
    return {keys,info,token:token ?? ""};
  }
  if (!current) throw new Error("No encrypted message keys are saved on this browser.");
  const keys = {...current.keys,passwordKey:await deriveMessagePasswordKey(password,current.keys.publicKey)};
  const own = (await messages.getCipherKeys()).filter(item=>item.from_id===userID && usesMessagePassword(item.encrypted_shared_secret));
  if (!own.length) throw new Error("Set up a message password in DMs first.");
  for (const item of own) await decryptWithPassword(item.encrypted_shared_secret,keys.passwordKey);
  if (!token || token !== getToken() || version !== epoch) throw new DOMException("Session changed.","AbortError");
  return {keys,info,token};
}

export async function resetMessages(): Promise<void> {
  await messages.resetMessagePassword();
  lockMessages();
}
