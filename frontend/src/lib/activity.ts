/** Log aktivitas (owner). Kontrak: api.md, GET /api/activity-logs. Kunci tindakan harus sama dengan paket audit di backend. */
export interface ActivityItem {
  id: number
  created_at: string
  user_id: string
  user_name: string
  role: string
  store_id: number
  action: string
  entity_type: string
  entity_id: string
  summary: string
}

export interface ActivityPage {
  items: ActivityItem[]
  total: number
  page: number
  per_page: number
}

export const ACTION_LABEL: Record<string, string> = {
  "auth.password_change": "Ganti sandi",
  "user.create": "Tambah pengguna",
  "user.update": "Ubah pengguna",
  "store.update": "Ubah profil toko",
  "branch.create": "Tambah toko",
  "branch.update": "Ubah toko",
  "product.create": "Tambah produk",
  "product.update": "Ubah produk",
  "product.delete": "Hapus produk",
  "product.import": "Impor produk",
  "product.restock": "Barang masuk",
  "po.order": "Pesan PO",
  "po.receive": "Terima barang PO",
  "po.close": "Selesaikan PO",
  "po.cancel": "Batalkan PO",
  "opname.complete": "Selesaikan opname",
  "opname.cancel": "Batalkan opname",
  "return.create": "Retur",
}

export const actionLabel = (a: string) => ACTION_LABEL[a] ?? a

export interface ActivityFilter {
  action: string
  userId: string
  storeId: string
  from: string
  to: string
  page: number
}

export const EMPTY_FILTER: ActivityFilter = { action: "", userId: "", storeId: "", from: "", to: "", page: 1 }

/** Susun query string; filter kosong dibuang, halaman 1 tidak dikirim. */
export function activityQuery(f: ActivityFilter): string {
  const qs = new URLSearchParams()
  if (f.action) qs.set("action", f.action)
  if (f.userId) qs.set("user_id", f.userId)
  if (f.storeId) qs.set("store_id", f.storeId)
  if (f.from) qs.set("from", f.from)
  if (f.to) qs.set("to", f.to)
  if (f.page > 1) qs.set("page", String(f.page))
  return qs.toString()
}

export const pageCount = (p: Pick<ActivityPage, "total" | "per_page">) => Math.max(1, Math.ceil(p.total / p.per_page))
