const rupiah = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 0 })

/** 18000 -> "Rp 18.000". Uang selalu bilangan bulat rupiah. */
export function formatRupiah(n: number): string {
  const sign = n < 0 ? "-" : ""
  return `${sign}Rp ${rupiah.format(Math.abs(Math.round(n)))}`
}

/** "18.000" / "Rp 18.000" / "18000" -> 18000. Kosong atau tidak valid -> 0. */
export function parseRupiah(s: string): number {
  const digits = s.replace(/\D/g, "")
  return digits ? Number(digits) : 0
}

export function formatDateTime(iso: string): string {
  return new Date(iso).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" })
}

export function initials(name: string): string {
  const words = name.trim().split(/\s+/).filter(Boolean)
  if (words.length === 0) return "?"
  const letters = words.length === 1 ? words[0].slice(0, 2) : words[0][0] + words[1][0]
  return letters.toUpperCase()
}
