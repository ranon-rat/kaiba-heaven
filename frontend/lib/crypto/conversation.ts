import { base64ToBytes, bytesToBase64, randomBase64, randomBytes } from "./base64.js";

const IV_BYTES = 12;

interface Envelope {
  v: 1;
  alg: string;
  iv: string;
  ct: string;
}

interface MessagePayload {
  content: string;
  entropy: string;
}

function subtle(): SubtleCrypto {
  return crypto.subtle;
}

async function deriveConversationKey(privateKey: CryptoKey, publicKey: CryptoKey): Promise<CryptoKey> {
  const bits = await subtle().deriveBits({ name: "ECDH", public: publicKey }, privateKey, 256);
  const material = await subtle().importKey("raw", bits, "HKDF", false, ["deriveKey"]);
  return subtle().deriveKey(
    {
      name: "HKDF",
      hash: "SHA-256",
      salt: new Uint8Array(0),
      info: new TextEncoder().encode("kaiba-dm-v1"),
    },
    material,
    { name: "AES-GCM", length: 256 },
    false,
    ["encrypt", "decrypt"],
  );
}

async function importSharedSecret(sharedSecret: string): Promise<CryptoKey> {
  const bytes = base64ToBytes(sharedSecret);
  if (bytes.length !== 32) {
    throw new Error("Invalid conversation key.");
  }
  return subtle().importKey("raw", bytes, { name: "AES-GCM" }, false, ["encrypt", "decrypt"]);
}

async function encryptEnvelope(
  key: CryptoKey,
  plaintext: Uint8Array<ArrayBuffer>,
  algorithm: string,
): Promise<string> {
  const iv = randomBytes(IV_BYTES);
  const ciphertext = await subtle().encrypt({ name: "AES-GCM", iv }, key, plaintext);
  const envelope: Envelope = {
    v: 1,
    alg: algorithm,
    iv: bytesToBase64(iv),
    ct: bytesToBase64(new Uint8Array(ciphertext)),
  };
  return JSON.stringify(envelope);
}

async function decryptEnvelope(key: CryptoKey, value: string): Promise<Uint8Array<ArrayBuffer>> {
  const envelope = JSON.parse(value) as Envelope;
  if (envelope.v !== 1 || !envelope.iv || !envelope.ct) {
    throw new Error("Unsupported encrypted message.");
  }
  const plaintext = await subtle().decrypt(
    { name: "AES-GCM", iv: base64ToBytes(envelope.iv) },
    key,
    base64ToBytes(envelope.ct),
  );
  return new Uint8Array(plaintext);
}

export async function encryptForRecipient(
  sharedSecret: string,
  privateKey: CryptoKey,
  recipientPublicKey: CryptoKey,
): Promise<string> {
  const conversationKey = await deriveConversationKey(privateKey, recipientPublicKey);
  return encryptEnvelope(conversationKey, base64ToBytes(sharedSecret), "ECDH-P256+A256GCM");
}

export async function decryptFromSender(
  cipherKey: string,
  privateKey: CryptoKey,
  senderPublicKey: CryptoKey,
): Promise<string> {
  const conversationKey = await deriveConversationKey(privateKey, senderPublicKey);
  const plaintext = await decryptEnvelope(conversationKey, cipherKey);
  return bytesToBase64(plaintext);
}

export async function encryptWithPassword(sharedSecret: string, passwordKey: CryptoKey, messagePassword = false): Promise<string> {
  return encryptEnvelope(passwordKey, base64ToBytes(sharedSecret), messagePassword ? "DM-PBKDF2-SHA256+A256GCM" : "A256GCM");
}

export async function decryptWithPassword(encryptedSharedSecret: string, passwordKey: CryptoKey): Promise<string> {
  const plaintext = await decryptEnvelope(passwordKey, encryptedSharedSecret);
  return bytesToBase64(plaintext);
}

export async function encryptMessage(content: string, sharedSecret: string): Promise<string> {
  const key = await importSharedSecret(sharedSecret);
  const payload: MessagePayload = {
    content,
    entropy: randomBase64(16),
  };
  return encryptEnvelope(key, new TextEncoder().encode(JSON.stringify(payload)), "A256GCM");
}

export async function decryptMessage(value: string, sharedSecret: string): Promise<string> {
  const key = await importSharedSecret(sharedSecret);
  const plaintext = await decryptEnvelope(key, value);
  const payload = JSON.parse(new TextDecoder().decode(plaintext)) as MessagePayload;
  if (typeof payload.content !== "string") {
    throw new Error("Invalid message payload.");
  }
  return payload.content;
}

export function usesMessagePassword(value: string): boolean {
  try { return JSON.parse(value).alg === "DM-PBKDF2-SHA256+A256GCM"; }
  catch { return false; }
}
