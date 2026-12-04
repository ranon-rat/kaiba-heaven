import { getKeyInfo, saveKeyInfo } from "../api/users.js";
import type { KeyInfo } from "../api/types.js";
import {
  exportPasswordKey,
  exportPrivateKey,
  generateKeys,
  importPasswordKey,
  importPrivateKey,
  unlockKeys,
  type UnlockedKeys,
} from "./keys.js";

export type { UnlockedKeys } from "./keys.js";

const PUBLIC_KEY = "kaiba.e2e.public";
const PRIVATE_KEY = "kaiba.e2e.private";
const PASSWORD_KEY = "kaiba.e2e.password";

let unlocked: UnlockedKeys | null = null;

export function getUnlocked(): UnlockedKeys | null {
  return unlocked;
}

export async function storeUnlocked(keys: UnlockedKeys): Promise<void> {
  unlocked = keys;
  sessionStorage.setItem(PUBLIC_KEY, keys.publicKey);
  sessionStorage.setItem(PRIVATE_KEY, await exportPrivateKey(keys.privateKey));
  sessionStorage.setItem(PASSWORD_KEY, await exportPasswordKey(keys.passwordKey));
}

export async function loadUnlocked(): Promise<UnlockedKeys | null> {
  if (unlocked) {
    return unlocked;
  }
  const publicKey = sessionStorage.getItem(PUBLIC_KEY);
  const privateKey = sessionStorage.getItem(PRIVATE_KEY);
  const passwordKey = sessionStorage.getItem(PASSWORD_KEY);
  if (!publicKey || !privateKey || !passwordKey) {
    return null;
  }
  try {
    unlocked = {
      publicKey,
      privateKey: await importPrivateKey(privateKey),
      passwordKey: await importPasswordKey(passwordKey),
    };
    return unlocked;
  } catch {
    clearUnlocked();
    return null;
  }
}

export function clearUnlocked(): void {
  unlocked = null;
  sessionStorage.removeItem(PUBLIC_KEY);
  sessionStorage.removeItem(PRIVATE_KEY);
  sessionStorage.removeItem(PASSWORD_KEY);
}

export async function initializeKeys(password: string, keyInfo: KeyInfo | null): Promise<UnlockedKeys> {
  if (keyInfo?.public_key && keyInfo.encrypted_private_key) {
    const keys = await unlockKeys(password, keyInfo);
    await storeUnlocked(keys);
    return keys;
  }
  const generated = await generateKeys(password);
  await saveKeyInfo({
    public_key: generated.publicKey,
    encrypted_private_key: generated.encryptedPrivateKey,
  });
  const keys: UnlockedKeys = {
    publicKey: generated.publicKey,
    privateKey: generated.privateKey,
    passwordKey: generated.passwordKey,
  };
  await storeUnlocked(keys);
  return keys;
}

export async function unlockFromServer(password: string): Promise<UnlockedKeys> {
  const keyInfo = await getKeyInfo();
  return initializeKeys(password, keyInfo);
}
