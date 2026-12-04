import type { KeyInfo } from "../api/types.js";
import { base64ToBytes, bytesToBase64, randomBytes } from "./base64.js";

const PBKDF2_ITERATIONS = 250_000;
const SALT_BYTES = 16;
const IV_BYTES = 12;

export interface UnlockedKeys {
  publicKey: string;
  privateKey: CryptoKey;
  passwordKey: CryptoKey;
}

export interface GeneratedKeys extends UnlockedKeys {
  encryptedPrivateKey: string;
}

interface PrivateKeyEnvelope {
  v: 1;
  kdf: "PBKDF2-SHA256";
  iterations: number;
  salt: string;
  iv: string;
  ct: string;
}

function subtle(): SubtleCrypto {
  return crypto.subtle;
}

async function derivePasswordKey(
  password: string,
  salt: Uint8Array<ArrayBuffer>,
  iterations: number,
): Promise<CryptoKey> {
  const material = await subtle().importKey(
    "raw",
    new TextEncoder().encode(password),
    "PBKDF2",
    false,
    ["deriveKey"],
  );
  return subtle().deriveKey(
    { name: "PBKDF2", salt, iterations, hash: "SHA-256" },
    material,
    { name: "AES-GCM", length: 256 },
    true,
    ["encrypt", "decrypt"],
  );
}

async function encryptPrivateKey(
  privateKey: CryptoKey,
  password: string,
): Promise<{ encryptedPrivateKey: string; passwordKey: CryptoKey }> {
  const pkcs8 = await subtle().exportKey("pkcs8", privateKey);
  const salt = randomBytes(SALT_BYTES);
  const iv = randomBytes(IV_BYTES);
  const passwordKey = await derivePasswordKey(password, salt, PBKDF2_ITERATIONS);
  const ciphertext = await subtle().encrypt({ name: "AES-GCM", iv }, passwordKey, pkcs8);
  const envelope: PrivateKeyEnvelope = {
    v: 1,
    kdf: "PBKDF2-SHA256",
    iterations: PBKDF2_ITERATIONS,
    salt: bytesToBase64(salt),
    iv: bytesToBase64(iv),
    ct: bytesToBase64(new Uint8Array(ciphertext)),
  };
  return { encryptedPrivateKey: JSON.stringify(envelope), passwordKey };
}

async function decryptPrivateKey(
  envelopeValue: string,
  password: string,
): Promise<{ privateKey: CryptoKey; passwordKey: CryptoKey }> {
  const envelope = JSON.parse(envelopeValue) as PrivateKeyEnvelope;
  if (envelope.v !== 1 || envelope.kdf !== "PBKDF2-SHA256") {
    throw new Error("Unsupported private key format.");
  }
  const salt = base64ToBytes(envelope.salt);
  const passwordKey = await derivePasswordKey(password, salt, envelope.iterations);
  const plaintext = await subtle().decrypt(
    { name: "AES-GCM", iv: base64ToBytes(envelope.iv) },
    passwordKey,
    base64ToBytes(envelope.ct),
  );
  const privateKey = await subtle().importKey(
    "pkcs8",
    plaintext,
    { name: "ECDH", namedCurve: "P-256" },
    true,
    ["deriveBits"],
  );
  return { privateKey, passwordKey };
}

export async function generateKeys(password: string): Promise<GeneratedKeys> {
  const pair = await subtle().generateKey(
    { name: "ECDH", namedCurve: "P-256" },
    true,
    ["deriveBits"],
  );
  const publicJwk = await subtle().exportKey("jwk", pair.publicKey);
  const { encryptedPrivateKey, passwordKey } = await encryptPrivateKey(pair.privateKey, password);
  return {
    publicKey: JSON.stringify(publicJwk),
    privateKey: pair.privateKey,
    passwordKey,
    encryptedPrivateKey,
  };
}

export async function unlockKeys(password: string, keyInfo: KeyInfo): Promise<UnlockedKeys> {
  if (!keyInfo.public_key || !keyInfo.encrypted_private_key) {
    throw new Error("This account does not have encryption keys yet.");
  }
  const { privateKey, passwordKey } = await decryptPrivateKey(keyInfo.encrypted_private_key, password);
  return {
    publicKey: keyInfo.public_key,
    privateKey,
    passwordKey,
  };
}

export async function importPublicKey(publicKey: string): Promise<CryptoKey> {
  const jwk = JSON.parse(publicKey) as JsonWebKey;
  return subtle().importKey(
    "jwk",
    jwk,
    { name: "ECDH", namedCurve: "P-256" },
    false,
    [],
  );
}

export async function exportPrivateKey(privateKey: CryptoKey): Promise<string> {
  const pkcs8 = await subtle().exportKey("pkcs8", privateKey);
  return bytesToBase64(new Uint8Array(pkcs8));
}

export async function importPrivateKey(pkcs8Base64: string): Promise<CryptoKey> {
  return subtle().importKey(
    "pkcs8",
    base64ToBytes(pkcs8Base64),
    { name: "ECDH", namedCurve: "P-256" },
    true,
    ["deriveBits"],
  );
}

export async function exportPasswordKey(passwordKey: CryptoKey): Promise<string> {
  const raw = await subtle().exportKey("raw", passwordKey);
  return bytesToBase64(new Uint8Array(raw));
}

export async function importPasswordKey(rawBase64: string): Promise<CryptoKey> {
  return subtle().importKey(
    "raw",
    base64ToBytes(rawBase64),
    { name: "AES-GCM" },
    true,
    ["encrypt", "decrypt"],
  );
}

// A stable salt lets the same DM password unwrap outgoing secrets on another
// browser. The account keypair and its login-password backup stay unchanged.
export async function deriveMessagePasswordKey(password: string, publicKey: string): Promise<CryptoKey> {
  const salt = new Uint8Array(await crypto.subtle.digest("SHA-256",new TextEncoder().encode("kaiba-dm-password:" + publicKey)));
  return derivePasswordKey(password,salt,600_000);
}
