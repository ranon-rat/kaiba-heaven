import { getToken } from "../api/base.js";
import type { KeyInfo } from "../api/types.js";
import { base64ToBytes, bytesToBase64, randomBytes } from "./base64.js";
import { exportPasswordKey, exportPrivateKey, importPasswordKey, importPrivateKey, type UnlockedKeys } from "./keys.js";

const PREFIX = "kaiba.dm.device.";
const ITERATIONS = 600_000;
let epoch = 0;

interface DeviceVault {
  v: 1;
  user_id: number;
  public_key: string;
  server_fingerprint: string;
  kdf: "PBKDF2-SHA256";
  iterations: number;
  salt: string;
  iv: string;
  ct: string;
}

async function fingerprint(info: KeyInfo): Promise<string> {
  if (!info.public_key) throw new Error("The account public key is unavailable.");
  return bytesToBase64(new Uint8Array(await crypto.subtle.digest("SHA-256", new TextEncoder().encode(info.public_key))));
}

function read(userID: number): DeviceVault | null {
  const stored = localStorage.getItem(PREFIX + userID);
  if (!stored) return null;
  try {
    if (stored.length > 32_768) throw new Error();
    const value = JSON.parse(stored) as DeviceVault;
    if (value.v !== 1 || value.user_id !== userID || value.kdf !== "PBKDF2-SHA256" ||
      !Number.isInteger(value.iterations) || value.iterations < ITERATIONS || value.iterations > 2_000_000 ||
      typeof value.public_key !== "string" || typeof value.server_fingerprint !== "string" ||
      typeof value.ct !== "string" || base64ToBytes(value.salt).length !== 16 || base64ToBytes(value.iv).length !== 12) throw new Error();
    return value;
  } catch {
    throw new Error("The saved copy cannot be opened. Restore it with your message password.");
  }
}

function context(value: DeviceVault): Uint8Array<ArrayBuffer> {
  return new TextEncoder().encode(JSON.stringify(["kaiba-device-vault", value.v, value.user_id, value.public_key, value.server_fingerprint]));
}

async function deviceKey(password: string, salt: Uint8Array<ArrayBuffer>, iterations: number): Promise<CryptoKey> {
  const material = await crypto.subtle.importKey("raw", new TextEncoder().encode(password), "PBKDF2", false, ["deriveKey"]);
  return crypto.subtle.deriveKey({name:"PBKDF2",salt,iterations,hash:"SHA-256"},material,{name:"AES-GCM",length:256},false,["encrypt","decrypt"]);
}

export function getDeviceKeyInfo(userID: number): KeyInfo | null {
  const value = read(userID);
  return value ? {id:userID,public_key:value.public_key,encrypted_private_key:null} : null;
}

export async function hasDeviceVault(userID: number, info: KeyInfo): Promise<boolean> {
  const value = read(userID);
  // Re-encrypting the server backup changes its fingerprint, not the identity.
  // The stored fingerprint still authenticates the local ciphertext through AAD.
  return value !== null && info.id === userID && value.public_key === info.public_key;
}

export function clearDeviceVaults(): void {
  epoch += 1;
  for (const key of Object.keys(localStorage)) if (key.startsWith(PREFIX)) localStorage.removeItem(key);
}

export async function saveDeviceVault(userID: number, password: string, keys: UnlockedKeys, info: KeyInfo): Promise<void> {
  if (info.id !== userID || info.public_key !== keys.publicKey) throw new Error("The account keys have changed. Sign in again.");
  const token = getToken(), version = epoch;
  if (!token) throw new Error("Sign in before configuring this device.");
  const salt = randomBytes(16), iv = randomBytes(12);
  const value: DeviceVault = {v:1,user_id:userID,public_key:keys.publicKey,server_fingerprint:await fingerprint(info),kdf:"PBKDF2-SHA256",iterations:ITERATIONS,salt:bytesToBase64(salt),iv:bytesToBase64(iv),ct:""};
  // Include the message-password wrapping key so existing outgoing messages
  // remain readable without retaining the message password on this device.
  const payload = new TextEncoder().encode(JSON.stringify({private_key:await exportPrivateKey(keys.privateKey),wrapping_key:await exportPasswordKey(keys.passwordKey)}));
  const ciphertext = await crypto.subtle.encrypt({name:"AES-GCM",iv,additionalData:context(value)},await deviceKey(password,salt,ITERATIONS),payload);
  value.ct = bytesToBase64(new Uint8Array(ciphertext));
  if (token !== getToken() || version !== epoch) throw new DOMException("Session changed.", "AbortError");
  localStorage.setItem(PREFIX + userID, JSON.stringify(value));
}

export async function unlockDeviceVault(userID: number, password: string, info: KeyInfo): Promise<UnlockedKeys> {
  const token = getToken(), version = epoch;
  const value = read(userID);
  if (!token || !value || !await hasDeviceVault(userID, info)) throw new Error("Restore this device with your message password.");
  let plaintext: ArrayBuffer;
  try {
    plaintext = await crypto.subtle.decrypt({name:"AES-GCM",iv:base64ToBytes(value.iv),additionalData:context(value)},await deviceKey(password,base64ToBytes(value.salt),value.iterations),base64ToBytes(value.ct));
  } catch {
    throw new Error("The message password is incorrect or the saved copy is damaged.");
  }
  const payload = JSON.parse(new TextDecoder().decode(plaintext)) as {private_key:string;wrapping_key:string};
  const keys = {publicKey:value.public_key,privateKey:await importPrivateKey(payload.private_key),passwordKey:await importPasswordKey(payload.wrapping_key)};
  if (token !== getToken() || version !== epoch) throw new DOMException("Session changed.", "AbortError");
  return keys;
}
