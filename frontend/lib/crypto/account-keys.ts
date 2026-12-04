import { getToken } from "../api/base.js";
import { saveKeyInfo } from "../api/users.js";
import type { KeyInfo } from "../api/types.js";
import { generateKeys, unlockKeys } from "./keys.js";
import { keySessionVersion, rememberAccountKeys } from "./session.js";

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
