/** Barcode otomatis untuk barang tanpa barcode: EAN-13 berawalan 200 (rentang GS1 untuk pemakaian internal toko). */

export function ean13Check(d12: string): number {
  let sum = 0
  for (let i = 0; i < 12; i++) sum += Number(d12[i]) * (i % 2 === 0 ? 1 : 3)
  return (10 - (sum % 10)) % 10
}

export function randomDigits(n: number): string {
  const a = new Uint32Array(n)
  crypto.getRandomValues(a)
  return Array.from(a, (x) => String(x % 10)).join("")
}

/** Buat barcode baru yang belum ada di `taken`; ulang bila kembar. */
export function generateBarcode(taken: Set<string>): string {
  for (let i = 0; i < 50; i++) {
    const base = "200" + randomDigits(9)
    const code = base + ean13Check(base)
    if (!taken.has(code)) return code
  }
  throw new Error("Gagal membuat barcode unik. Coba lagi.")
}
