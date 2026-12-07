import { getToken } from "../api/base.js";
import { getKeyInfo, saveKeyInfo } from "../api/users.js";
import type { KeyInfo } from "../api/types.js";
import { generateKeys, unlockKeys } from "./keys.js";
import { clearDeviceVaults } from "./device-vault.js";
import { clearUnlocked, keySessionVersion, rememberAccountKeys } from "./session.js";

// Account identity initialization happens only during account login.
// DMs never upload or fetch the encrypted private-key backup.
export async function prepareAccountKeys(accountPassword: string, info: KeyInfo): Promise<void> {
  if (!info?.id) throw new Error("The login response did not include account key information.");
  const token = getToken(), version = keySessionVersion();
  const existing = Boolean(info.public_key && info.encrypted_private_key);
  const keys = existing ? await unlockKeys(accountPassword,info) : await generateKeys(accountPassword);
  if (!token || token !== getToken() || version !== keySessionVersion()) return;
  if (!existing) {
    const generated = keys as Awaited<ReturnType<typeof generateKeys>>;
    await saveKeyInfo({public_key:generated.publicKey,encrypted_private_key:generated.encryptedPrivateKey});
    info = {id:info.id,public_key:generated.publicKey,encrypted_private_key:generated.encryptedPrivateKey};
  }
  rememberAccountKeys(keys,info,token,version);
}

export function isHybridPublicKey(publicKey: string | null | undefined): boolean {
  try { return Boolean(publicKey) && JSON.parse(publicKey as string).v === 2; }
  catch { return false; }
}

// Replaces the account keypair with a fresh hybrid X25519 + ML-KEM-768 one.
// The password must be the account password: it has to open the current
// server backup before anything is replaced, and it encrypts the new backup
// so the next login can unlock it. The server deletes the user's DMs and
// cipher keys when the public key changes.
export async function regenerateAccountKeys(accountPassword: string): Promise<KeyInfo> {
  const token = getToken();
  if (!token) throw new Error("Sign in again before updating your keys.");
  const info = await getKeyInfo();
  if (!info.public_key || !info.encrypted_private_key) {
    throw new Error("This account has no keys yet. Sign out and sign in again to create them.");
  }
  try {
    await unlockKeys(accountPassword, info);
  } catch {
    throw new Error("The account password is incorrect.");
  }
  const generated = await generateKeys(accountPassword);
  if (token !== getToken()) throw new DOMException("Session changed.", "AbortError");
  await saveKeyInfo({public_key:generated.publicKey,encrypted_private_key:generated.encryptedPrivateKey});
  const updated: KeyInfo = {id:info.id,public_key:generated.publicKey,encrypted_private_key:generated.encryptedPrivateKey};
  // Drop the old unlocked keys and local copies; DMs will ask for a new
  // message password, using the new identity prepared here.
  clearUnlocked();
  clearDeviceVaults();
  rememberAccountKeys(generated,updated,token,keySessionVersion());
  return updated;
}
