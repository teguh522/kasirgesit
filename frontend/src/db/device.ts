import { db } from "@/db/db"

const DEVICE_KEY = "device.code"
const ALPHABET = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

function randomCode(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(4))
  return Array.from(bytes, (b) => ALPHABET[b % ALPHABET.length]).join("")
}

/** Kode perangkat (awalan nomor struk, device_id saat sinkron). Dibuat sekali, saat pertama dibutuhkan. Panggil di dalam transaksi Dexie yang mencakup `meta`. */
export async function ensureDeviceCode(): Promise<string> {
  let code = (await db.meta.get(DEVICE_KEY))?.value
  if (!code) {
    code = randomCode()
    await db.meta.put({ key: DEVICE_KEY, value: code })
  }
  return code
}
