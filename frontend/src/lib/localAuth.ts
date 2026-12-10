import { db, type User } from "@/db/db"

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

/** Simpan hash setelah login online berhasil, agar kasir bisa masuk saat internet mati. */
export async function saveCredential(username: string, secret: string, user: User) {
  const salt = crypto.getRandomValues(new Uint8Array(16))
  await db.credentials.put({
    username,
    salt: toHex(salt),
    hash: await derive(secret, salt, ITERATIONS),
    iterations: ITERATIONS,
    user,
  })
}

export async function verifyCredential(username: string, secret: string): Promise<User | null> {
  const c = await db.credentials.get(username)
  if (!c) return null
  const hash = await derive(secret, fromHex(c.salt), c.iterations)
  return hash === c.hash ? c.user : null
}
