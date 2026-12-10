import { deviceDb, type SessionInfo, type User } from "@/db/db"

const ITERATIONS = 210_000
const enc = new TextEncoder()

const toHex = (b: ArrayBuffer | Uint8Array) =>
  Array.from(new Uint8Array(b as ArrayBuffer), (x) => x.toString(16).padStart(2, "0")).join("")
const fromHex = (h: string) => new Uint8Array((h.match(/../g) ?? []).map((x) => parseInt(x, 16)))

async function derive(secret: string, salt: Uint8Array, iterations: number): Promise<string> {
  const key = await crypto.subtle.importKey("raw", enc.encode(secret), "PBKDF2", false, ["deriveBits"])
  const bits = await crypto.subtle.deriveBits(
    { name: "PBKDF2", hash: "SHA-256", salt: salt as BufferSource, iterations },
    key,
    256,
  )
  return toHex(bits)
}

/** Kunci kredensial: kode usaha + username (huruf kecil), karena username hanya unik per usaha. */
export function credentialKey(tenantCode: string, username: string): string {
  return `${tenantCode.trim().toLowerCase()}|${username.trim().toLowerCase()}`
}

/** Simpan hash setelah login online berhasil, agar kasir bisa masuk saat internet mati. */
export async function saveCredential(tenantCode: string, username: string, secret: string, user: User, session: SessionInfo) {
  const salt = crypto.getRandomValues(new Uint8Array(16))
  await deviceDb.credentials.put({
    key: credentialKey(tenantCode, username),
    salt: toHex(salt),
    hash: await derive(secret, salt, ITERATIONS),
    iterations: ITERATIONS,
    user,
    session,
  })
}

/** Perbarui sesi tersimpan (toko, fitur) tanpa menyentuh hash. */
export async function updateCredentialSession(tenantCode: string, username: string, user: User, session: SessionInfo) {
  await deviceDb.credentials.update(credentialKey(tenantCode, username), { user, session })
}

export async function verifyCredential(
  tenantCode: string,
  username: string,
  secret: string,
): Promise<{ user: User; session: SessionInfo } | null> {
  const c = await deviceDb.credentials.get(credentialKey(tenantCode, username))
  if (!c) return null
  const hash = await derive(secret, fromHex(c.salt), c.iterations)
  return hash === c.hash ? { user: c.user, session: c.session } : null
}
