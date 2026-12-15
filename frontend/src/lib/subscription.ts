/** Masa aktif langganan (tahap 24). Tanggal berupa teks YYYY-MM-DD, hari berakhir inklusif. */

export type Plan = "" | "monthly" | "yearly"
export type SubState = "none" | "active" | "expiring" | "grace" | "expired"

export interface Subscription {
  plan: Plan
  start: string
  end: string
}

export const WARN_DAYS = 7
export const GRACE_DAYS = 3

export const PLAN_LABEL: Record<Plan, string> = { "": "Tanpa batas", monthly: "Bulanan", yearly: "Tahunan" }

const DAY = 86_400_000

function toUtc(s: string): number | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(s)
  if (!m) return null
  const t = Date.UTC(+m[1], +m[2] - 1, +m[3])
  const d = new Date(t)
  return d.getUTCFullYear() === +m[1] && d.getUTCMonth() === +m[2] - 1 && d.getUTCDate() === +m[3] ? t : null
}

function fmt(t: number): string {
  return new Date(t).toISOString().slice(0, 10)
}

/** Tanggal hari ini menurut jam perangkat (zona lokal), format YYYY-MM-DD. */
export function todayLocal(now: Date = new Date()): string {
  const p = (n: number) => String(n).padStart(2, "0")
  return `${now.getFullYear()}-${p(now.getMonth() + 1)}-${p(now.getDate())}`
}

/** Sisa hari sampai tanggal berakhir (negatif bila lewat); null bila kosong atau tidak sah. */
export function daysLeft(end: string, today: string): number | null {
  const e = toUtc(end)
  const t = toUtc(today)
  if (e === null || t === null) return null
  return Math.round((e - t) / DAY)
}

export function subscriptionState(end: string, today: string): SubState {
  const d = daysLeft(end, today)
  if (d === null) return "none"
  if (d < -GRACE_DAYS) return "expired"
  if (d < 0) return "grace"
  if (d <= WARN_DAYS) return "expiring"
  return "active"
}

/** Tambah hari ke tanggal. */
export function addDays(date: string, n: number): string {
  const t = toUtc(date)
  return t === null ? "" : fmt(t + n * DAY)
}

/** Mulai + 1 bulan/1 tahun - 1 hari (akhir bulan dijepit: 31 Jan + 1 bulan = 28/29 Feb). */
export function endOfPeriod(start: string, plan: Plan): string {
  const t = toUtc(start)
  if (t === null || !plan) return ""
  const d = new Date(t)
  const y = d.getUTCFullYear() + (plan === "yearly" ? 1 : 0)
  const mo = d.getUTCMonth() + (plan === "monthly" ? 1 : 0)
  const lastDay = new Date(Date.UTC(y, mo + 1, 0)).getUTCDate()
  const next = Date.UTC(y, mo, Math.min(d.getUTCDate(), lastDay))
  return fmt(next - DAY)
}

/** Perpanjang satu periode. Masih berlaku: mulai tetap, periode baru dihitung dari hari setelah akhir. Sudah lewat: mulai hari ini. */
export function extend(plan: Plan, start: string, end: string, today: string): { start: string; end: string } {
  if (!plan) return { start, end }
  if (end && (daysLeft(end, today) ?? -1) >= 0) {
    return { start: start || today, end: endOfPeriod(addDays(end, 1), plan) }
  }
  return { start: today, end: endOfPeriod(today, plan) }
}

const MONTHS = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"]

/** 2026-12-31 -> "31 Des 2026". */
export function formatDate(s: string): string {
  const t = toUtc(s)
  if (t === null) return s
  const d = new Date(t)
  return `${d.getUTCDate()} ${MONTHS[d.getUTCMonth()]} ${d.getUTCFullYear()}`
}

export function remainingText(d: number): string {
  if (d === 0) return "hari ini"
  if (d === 1) return "besok"
  return `H-${d}`
}

export interface BannerInfo {
  tone: "warning" | "danger"
  text: string
}

/** Teks banner untuk pengguna usaha; null bila tidak perlu tampil. */
export function bannerInfo(sub: Subscription | undefined, today: string): BannerInfo | null {
  if (!sub?.end) return null
  const d = daysLeft(sub.end, today)
  const state = subscriptionState(sub.end, today)
  if (d === null) return null
  if (state === "expiring") {
    return {
      tone: "warning",
      text: `Langganan berakhir ${formatDate(sub.end)} (${remainingText(d)}). Hubungi Kasirgesit untuk perpanjangan.`,
    }
  }
  if (state === "grace") {
    return {
      tone: "danger",
      text: `Langganan sudah berakhir. Usaha masih bisa dipakai sampai ${formatDate(addDays(sub.end, GRACE_DAYS))}. Hubungi Kasirgesit untuk perpanjangan.`,
    }
  }
  return null
}
