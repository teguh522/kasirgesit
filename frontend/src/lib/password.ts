/** Aturan sandi baru; harus sama dengan server (`ChangePassword` di handlers/auth.go). Lihat api.md. */
export function validatePasswordChange(role: string | undefined, current: string, next: string, repeat: string): string | null {
  const cashier = role === "cashier"
  const label = cashier ? "PIN" : "Kata sandi"
  if (!current) return cashier ? "Isi PIN saat ini." : "Isi sandi saat ini."
  if (next.length < (cashier ? 4 : 8)) return `${label} baru minimal ${cashier ? 4 : 8} karakter.`
  if (new TextEncoder().encode(next).length > 72) return "Sandi baru terlalu panjang. Gunakan paling banyak 72 karakter."
  if (next === current) return "Sandi baru harus berbeda dari sandi saat ini."
  if (next !== repeat) return `Ulangan ${cashier ? "PIN" : "sandi"} tidak sama. Ketik ulang dengan teliti.`
  return null
}
