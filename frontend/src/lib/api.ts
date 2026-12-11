const TOKEN_KEY = "kg.token"

export class ApiError extends Error {
  status: number
  /** Rincian per baris (mis. galat impor CSV), bila server mengirimnya. */
  rows?: unknown[]
  constructor(status: number, message: string, rows?: unknown[]) {
    super(message)
    this.status = status
    this.rows = rows
  }
}

/** Gagal karena tidak ada koneksi (bukan balasan server). */
export class OfflineError extends Error {
  constructor() {
    super("Tidak ada koneksi internet. Sambungkan internet lalu coba lagi.")
  }
}

export const tokenStore = {
  get: () => localStorage.getItem(TOKEN_KEY),
  set: (t: string) => localStorage.setItem(TOKEN_KEY, t),
  clear: () => localStorage.removeItem(TOKEN_KEY),
}

let onUnauthorized: (() => void) | null = null
export function setUnauthorizedHandler(fn: (() => void) | null) {
  onUnauthorized = fn
}

export async function api<T>(path: string, init: RequestInit & { json?: unknown } = {}): Promise<T> {
  const headers = new Headers(init.headers)
  const token = tokenStore.get()
  if (token) headers.set("Authorization", `Bearer ${token}`)
  let body = init.body
  if (init.json !== undefined) {
    headers.set("Content-Type", "application/json")
    body = JSON.stringify(init.json)
  }

  let res: Response
  try {
    res = await fetch(`/api${path}`, { ...init, headers, body })
  } catch {
    throw new OfflineError()
  }

  if (res.status === 204) return undefined as T
  const data = await res.json().catch(() => null)
  if (!res.ok) {
    // Token ditolak server (bukan salah login): minta masuk lagi.
    if (res.status === 401 && token && !path.startsWith("/auth/")) onUnauthorized?.()
    throw new ApiError(res.status, data?.error ?? "Terjadi gangguan. Coba lagi sebentar.", Array.isArray(data?.rows) ? data.rows : undefined)
  }
  return data as T
}

/** Unduh berkas (mis. CSV) dengan token. Nama berkas diambil dari Content-Disposition. */
export async function apiDownload(path: string): Promise<{ blob: Blob; filename: string }> {
  const headers = new Headers()
  const token = tokenStore.get()
  if (token) headers.set("Authorization", `Bearer ${token}`)
  let res: Response
  try {
    res = await fetch(`/api${path}`, { headers })
  } catch {
    throw new OfflineError()
  }
  if (!res.ok) {
    const data = await res.json().catch(() => null)
    if (res.status === 401 && token) onUnauthorized?.()
    throw new ApiError(res.status, data?.error ?? "Terjadi gangguan. Coba lagi sebentar.")
  }
  const name = /filename="([^"]+)"/.exec(res.headers.get("Content-Disposition") ?? "")?.[1]
  return { blob: await res.blob(), filename: name ?? "unduhan.csv" }
}
