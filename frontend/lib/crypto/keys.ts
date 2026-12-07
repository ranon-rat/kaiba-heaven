import { ml_kem768 } from "@noble/post-quantum/ml-kem.js";
import type { KeyInfo } from "../api/types.js";
import { base64ToBytes, bytesToBase64, randomBytes } from "./base64.js";

const PBKDF2_ITERATIONS = 250_000;
const SALT_BYTES = 16;
const IV_BYTES = 12;
const MLKEM_SEED_BYTES = 64;

// An account identity is a hybrid keypair: X25519 (classical, through
// WebCrypto) plus ML-KEM-768 (post-quantum, through @noble/post-quantum).
// Accounts created before the switch still carry a single P-256 key; those
// keep working with each other but cannot talk to hybrid accounts.
export interface PrivateIdentity {
  ecdh: CryptoKey;
  kem?: { seed: Uint8Array; secretKey: Uint8Array; publicKey: Uint8Array };
}

export interface PublicIdentity {
  ecdh: CryptoKey;
  kem?: Uint8Array;
}

export interface UnlockedKeys {
  publicKey: string;
  privateKey: PrivateIdentity;
  passwordKey: CryptoKey;
}

export interface GeneratedKeys extends UnlockedKeys {
  encryptedPrivateKey: string;
}

interface PrivateKeyEnvelope {
  // v1: ct is a P-256 pkcs8. v2: ct is a JSON HybridPrivateKey.
  v: 1 | 2;
  kdf: "PBKDF2-SHA256";
  iterations: number;
  salt: string;
  iv: string;
  ct: string;
}

interface HybridPublicKey {
  v: 2;
  x25519: JsonWebKey;
  mlkem768: string;
}

interface HybridPrivateKey {
  v: 2;
  x25519: string;
  mlkem768_seed: string;
}

function subtle(): SubtleCrypto {
  return crypto.subtle;
}

const X25519: Algorithm = { name: "X25519" };
const P256: EcKeyImportParams = { name: "ECDH", namedCurve: "P-256" };

function algorithmFromJwk(jwk: JsonWebKey): Algorithm {
  if (jwk.kty === "OKP" && jwk.crv === "X25519") return X25519;
  if (jwk.kty === "EC" && jwk.crv === "P-256") return P256;
  throw new Error("Unsupported public key type.");
}

function kemFromSeed(seed: Uint8Array): NonNullable<PrivateIdentity["kem"]> {
  if (seed.length !== MLKEM_SEED_BYTES) throw new Error("Invalid ML-KEM seed.");
  const { secretKey, publicKey } = ml_kem768.keygen(seed);
  return { seed, secretKey, publicKey };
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

async function serializePrivate(identity: PrivateIdentity): Promise<Uint8Array<ArrayBuffer>> {
  const pkcs8 = new Uint8Array(await subtle().exportKey("pkcs8", identity.ecdh));
  if (!identity.kem) return pkcs8;
  const value: HybridPrivateKey = {
    v: 2,
    x25519: bytesToBase64(pkcs8),
    mlkem768_seed: bytesToBase64(identity.kem.seed),
  };
  return new TextEncoder().encode(JSON.stringify(value));
}

async function deserializePrivate(bytes: Uint8Array<ArrayBuffer>, hybrid: boolean): Promise<PrivateIdentity> {
  if (!hybrid) {
    return { ecdh: await subtle().importKey("pkcs8", bytes, P256, true, ["deriveBits"]) };
  }
  const value = JSON.parse(new TextDecoder().decode(bytes)) as HybridPrivateKey;
  if (value.v !== 2 || typeof value.x25519 !== "string" || typeof value.mlkem768_seed !== "string") {
    throw new Error("Unsupported private key format.");
  }
  return {
    ecdh: await subtle().importKey("pkcs8", base64ToBytes(value.x25519), X25519, true, ["deriveBits"]),
    kem: kemFromSeed(base64ToBytes(value.mlkem768_seed)),
  };
}

async function encryptPrivateKey(
  privateKey: PrivateIdentity,
  password: string,
): Promise<{ encryptedPrivateKey: string; passwordKey: CryptoKey }> {
  const plaintext = await serializePrivate(privateKey);
  const salt = randomBytes(SALT_BYTES);
  const iv = randomBytes(IV_BYTES);
  const passwordKey = await derivePasswordKey(password, salt, PBKDF2_ITERATIONS);
  const ciphertext = await subtle().encrypt({ name: "AES-GCM", iv }, passwordKey, plaintext);
  plaintext.fill(0);
  const envelope: PrivateKeyEnvelope = {
    v: privateKey.kem ? 2 : 1,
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
): Promise<{ privateKey: PrivateIdentity; passwordKey: CryptoKey }> {
  const envelope = JSON.parse(envelopeValue) as PrivateKeyEnvelope;
  if ((envelope.v !== 1 && envelope.v !== 2) || envelope.kdf !== "PBKDF2-SHA256") {
    throw new Error("Unsupported private key format.");
  }
  const salt = base64ToBytes(envelope.salt);
  const passwordKey = await derivePasswordKey(password, salt, envelope.iterations);
  const plaintext = new Uint8Array(await subtle().decrypt(
    { name: "AES-GCM", iv: base64ToBytes(envelope.iv) },
    passwordKey,
    base64ToBytes(envelope.ct),
  ));
  try {
    return { privateKey: await deserializePrivate(plaintext, envelope.v === 2), passwordKey };
  } finally {
    plaintext.fill(0);
  }
}

export async function generateKeys(password: string): Promise<GeneratedKeys> {
  const pair = await subtle().generateKey(X25519, true, ["deriveBits"]) as CryptoKeyPair;
  const kem = kemFromSeed(randomBytes(MLKEM_SEED_BYTES));
  const privateKey: PrivateIdentity = { ecdh: pair.privateKey, kem };
  const publicValue: HybridPublicKey = {
    v: 2,
    x25519: await subtle().exportKey("jwk", pair.publicKey),
    mlkem768: bytesToBase64(kem.publicKey),
  };
  const { encryptedPrivateKey, passwordKey } = await encryptPrivateKey(privateKey, password);
  return {
    publicKey: JSON.stringify(publicValue),
    privateKey,
    passwordKey,
    encryptedPrivateKey,
  };
}

// Re-encrypts the server backup of the private key for a password change.
// Throws if the current password cannot open the backup.
export async function rewrapPrivateKey(encryptedPrivateKey: string, currentPassword: string, newPassword: string): Promise<string> {
  const { privateKey } = await decryptPrivateKey(encryptedPrivateKey, currentPassword);
  return (await encryptPrivateKey(privateKey, newPassword)).encryptedPrivateKey;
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

export async function importPublicKey(publicKey: string): Promise<PublicIdentity> {
  const value = JSON.parse(publicKey) as JsonWebKey | HybridPublicKey;
  if ("v" in value && value.v === 2) {
    const kem = base64ToBytes(value.mlkem768);
    if (kem.length !== ml_kem768.lengths.publicKey) throw new Error("Invalid ML-KEM public key.");
    return {
      ecdh: await subtle().importKey("jwk", value.x25519, algorithmFromJwk(value.x25519), true, []),
      kem,
    };
  }
  // Legacy single-key accounts published a bare P-256 JWK.
  const jwk = value as JsonWebKey;
  return { ecdh: await subtle().importKey("jwk", jwk, algorithmFromJwk(jwk), true, []) };
}

// Used by the device vault. Legacy identities stay a bare base64 pkcs8 string;
// hybrid identities are the JSON HybridPrivateKey.
export async function exportPrivateKey(privateKey: PrivateIdentity): Promise<string> {
  const bytes = await serializePrivate(privateKey);
  const value = privateKey.kem ? new TextDecoder().decode(bytes) : bytesToBase64(bytes);
  bytes.fill(0);
  return value;
}

export async function importPrivateKey(value: string): Promise<PrivateIdentity> {
  if (value.startsWith("{")) return deserializePrivate(new TextEncoder().encode(value), true);
  return deserializePrivate(base64ToBytes(value), false);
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
