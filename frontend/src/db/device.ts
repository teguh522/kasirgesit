const DEVICE_KEY = "kg.device"
const ALPHABET = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

function randomCode(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(4))
  return Array.from(bytes, (b) => ALPHABET[b % ALPHABET.length]).join("")
}

/** Kode perangkat bila sudah dibuat, atau null. Disimpan di localStorage agar bisa dipakai lintas database toko. */
export function readDeviceCode(): string | null {
  return localStorage.getItem(DEVICE_KEY)
}

/**
 * Kode perangkat (awalan nomor struk, device_id saat sinkron). Dibuat sekali per perangkat, saat pertama dibutuhkan.
 * Sengaja tidak menyentuh IndexedDB: aman dipanggil di dalam transaksi Dexie database toko mana pun.
 */
export async function ensureDeviceCode(): Promise<string> {
  let code = readDeviceCode()
  if (!code) {
    code = randomCode()
    localStorage.setItem(DEVICE_KEY, code)
  }
  return code
}
