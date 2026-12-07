import { ml_kem768 } from "@noble/post-quantum/ml-kem.js";
import { base64ToBytes, bytesToBase64, randomBase64, randomBytes } from "./base64.js";
import type { PrivateIdentity, PublicIdentity } from "./keys.js";

const IV_BYTES = 12;

interface Envelope {
  v: 1;
  alg: string;
  iv: string;
  ct: string;
  // ML-KEM-768 ciphertext, present only on hybrid conversation keys.
  kem?: string;
}

interface MessagePayload {
  content: string;
  entropy: string;
}

const HYBRID_ALG = "X25519+MLKEM768+HKDF-SHA256+A256GCM";
const HYBRID_LABEL = new TextEncoder().encode("kaiba-dm-v2-hybrid");

function subtle(): SubtleCrypto {
  return crypto.subtle;
}

function curveOf(key: CryptoKey): string {
  return key.algorithm.name === "X25519" ? "X25519" : "P256";
}

function concat(...parts: Uint8Array[]): Uint8Array<ArrayBuffer> {
  const out = new Uint8Array(new ArrayBuffer(parts.reduce((n, p) => n + p.length, 0)));
  let offset = 0;
  for (const part of parts) {
    out.set(part, offset);
    offset += part.length;
  }
  return out;
}

async function ecdhBits(privateKey: PrivateIdentity, publicKey: PublicIdentity): Promise<Uint8Array> {
  if (curveOf(privateKey.ecdh) !== curveOf(publicKey.ecdh) || Boolean(privateKey.kem) !== Boolean(publicKey.kem)) {
    throw new Error("This member uses a different key type. One of you must regenerate encryption keys.");
  }
  return new Uint8Array(await subtle().deriveBits(
    { name: privateKey.ecdh.algorithm.name, public: publicKey.ecdh } as EcdhKeyDeriveParams,
    privateKey.ecdh,
    256,
  ));
}

async function hkdfKey(ikm: Uint8Array<ArrayBuffer>, info: Uint8Array<ArrayBuffer>): Promise<CryptoKey> {
  const material = await subtle().importKey("raw", ikm, "HKDF", false, ["deriveKey"]);
  ikm.fill(0);
  return subtle().deriveKey(
    { name: "HKDF", hash: "SHA-256", salt: new Uint8Array(0), info },
    material,
    { name: "AES-GCM", length: 256 },
    false,
    ["encrypt", "decrypt"],
  );
}

// Legacy P-256 conversations: static-static ECDH only.
async function deriveClassicalKey(privateKey: PrivateIdentity, publicKey: PublicIdentity): Promise<CryptoKey> {
  return hkdfKey(concat(await ecdhBits(privateKey, publicKey)), new TextEncoder().encode("kaiba-dm-v1"));
}

// Hybrid: the static-static X25519 secret authenticates the sender, the
// ML-KEM-768 secret adds post-quantum confidentiality. Both feed one HKDF, so
// the key stays safe as long as either primitive holds. The info binds the
// KEM ciphertext and the recipient's ML-KEM public key (hashed, since HKDF
// implementations cap the info length).
async function deriveHybridKey(
  ecdh: Uint8Array,
  kemSecret: Uint8Array,
  kemCipherText: Uint8Array,
  recipientKemPublicKey: Uint8Array,
): Promise<CryptoKey> {
  const ikm = concat(ecdh, kemSecret);
  ecdh.fill(0);
  kemSecret.fill(0);
  const transcript = new Uint8Array(await subtle().digest("SHA-256", concat(kemCipherText, recipientKemPublicKey)));
  return hkdfKey(ikm, concat(HYBRID_LABEL, transcript));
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
  kem?: Uint8Array,
): Promise<string> {
  const iv = randomBytes(IV_BYTES);
  const ciphertext = await subtle().encrypt({ name: "AES-GCM", iv }, key, plaintext);
  const envelope: Envelope = {
    v: 1,
    alg: algorithm,
    iv: bytesToBase64(iv),
    ct: bytesToBase64(new Uint8Array(ciphertext)),
  };
  if (kem) envelope.kem = bytesToBase64(kem);
  return JSON.stringify(envelope);
}

function parseEnvelope(value: string): Envelope {
  const envelope = JSON.parse(value) as Envelope;
  if (envelope.v !== 1 || !envelope.iv || !envelope.ct) {
    throw new Error("Unsupported encrypted message.");
  }
  return envelope;
}

async function decryptEnvelope(key: CryptoKey, value: string | Envelope): Promise<Uint8Array<ArrayBuffer>> {
  const envelope = typeof value === "string" ? parseEnvelope(value) : value;
  const plaintext = await subtle().decrypt(
    { name: "AES-GCM", iv: base64ToBytes(envelope.iv) },
    key,
    base64ToBytes(envelope.ct),
  );
  return new Uint8Array(plaintext);
}

export async function encryptForRecipient(
  sharedSecret: string,
  privateKey: PrivateIdentity,
  recipientPublicKey: PublicIdentity,
): Promise<string> {
  const ecdh = await ecdhBits(privateKey, recipientPublicKey);
  const secret = base64ToBytes(sharedSecret);
  if (!recipientPublicKey.kem) {
    ecdh.fill(0);
    return encryptEnvelope(await deriveClassicalKey(privateKey, recipientPublicKey), secret, "ECDH-P256+A256GCM");
  }
  const { cipherText, sharedSecret: kemSecret } = ml_kem768.encapsulate(recipientPublicKey.kem);
  const key = await deriveHybridKey(ecdh, kemSecret, cipherText, recipientPublicKey.kem);
  return encryptEnvelope(key, secret, HYBRID_ALG, cipherText);
}

export async function decryptFromSender(
  cipherKey: string,
  privateKey: PrivateIdentity,
  senderPublicKey: PublicIdentity,
): Promise<string> {
  const envelope = parseEnvelope(cipherKey);
  let key: CryptoKey;
  if (privateKey.kem) {
    // Hybrid identities never accept a classical-only key (no downgrade).
    if (!envelope.kem || envelope.alg !== HYBRID_ALG) throw new Error("Unsupported encrypted message.");
    const cipherText = base64ToBytes(envelope.kem);
    if (cipherText.length !== ml_kem768.lengths.cipherText) throw new Error("Invalid ML-KEM ciphertext.");
    const ecdh = await ecdhBits(privateKey, senderPublicKey);
    // decapsulate wipes the secret key it is given, so pass a copy.
    const kemSecret = ml_kem768.decapsulate(cipherText, privateKey.kem.secretKey.slice());
    key = await deriveHybridKey(ecdh, kemSecret, cipherText, privateKey.kem.publicKey);
  } else {
    if (envelope.kem) throw new Error("Unsupported encrypted message.");
    key = await deriveClassicalKey(privateKey, senderPublicKey);
  }
  return bytesToBase64(await decryptEnvelope(key, envelope));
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
