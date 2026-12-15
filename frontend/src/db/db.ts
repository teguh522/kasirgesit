import Dexie, { type EntityTable } from "dexie"

export interface Product {
  id: string
  store_id: number
  barcode: string
  name: string
  category: string
  unit: string
  cost_price: number
  sell_price: number
  stock: number
  min_stock: number
  active: boolean
  updated_at: string
}

export type Role = "owner" | "admin" | "cashier"

export interface User {
  id: string
  tenant_id: number
  username: string
  name: string
  role: Role
}

export interface StoreBrief {
  id: number
  name: string
  address: string
}

/** Sesi dari login atau GET /me: tenant, toko yang boleh diakses, toko aktif, dan modul yang aktif. */
export interface SessionInfo {
  tenant: { id: number; code: string; name: string; business_type: string }
  stores: StoreBrief[]
  active_store_id: number
  features: string[]
  /** Langganan usaha (tahap 24); tidak ada pada sesi lama. */
  subscription?: { plan: "" | "monthly" | "yearly"; start: string; end: string }
}

/** Kredensial untuk login saat offline. Yang disimpan hanya hash PBKDF2, bukan kata sandi/PIN. */
export interface LocalCredential {
  /** `kodeusaha|username` (huruf kecil). */
  key: string
  salt: string
  hash: string
  iterations: number
  user: User
  /** Sesi terakhir akun ini, dipakai untuk menentukan toko dan fitur saat login offline. */
  session: SessionInfo
}

export type PaymentMethod = "cash" | "qris" | "transfer"

export interface SaleItem {
  product_id: string
  barcode: string
  name: string
  qty: number
  unit_price: number
  cost_price: number
  discount: number
  line_total: number
}

/** Transaksi lokal (outbox). Dikirim ke server lewat sync/sales.ts. */
export interface Sale {
  id: string
  receipt_no: string
  device_code: string
  cashier_id: string
  cashier_name: string
  shift_id: string | null
  sold_at: string
  subtotal: number
  discount: number
  total: number
  paid: number
  change: number
  items: SaleItem[]
  payments: { method: PaymentMethod; amount: number }[]
  /** pending = menunggu kirim; failed = ditolak server (lihat sync_error); synced = sudah di server. */
  sync_status: SyncStatus
  sync_error?: string
  synced_at?: string
}

export type SyncStatus = "pending" | "failed" | "synced"

/** Shift kasir di perangkat ini. closed_at null = masih terbuka. Dikirim lewat sync/shifts.ts. */
export interface Shift {
  id: string
  cashier_id: string
  cashier_name: string
  device_code: string
  opened_at: string
  closed_at: string | null
  opening_cash: number
  /** Kas seharusnya saat tutup = modal + pembayaran tunai pada shift. */
  expected_cash?: number
  counted_cash?: number
  note?: string
  sync_status: SyncStatus
  sync_error?: string
}

export interface HeldItem {
  product_id: string
  barcode: string
  name: string
  qty: number
  unit_price: number
  cost_price: number
}

export interface HeldOrder {
  id: string
  held_at: string
  items: HeldItem[]
  discount: number
}

/** Peristiwa perangkat yang menunggu dikirim ke log aktivitas (offline-sync.md, tahap 17). */
export interface QueuedActivity {
  id: string
  type: "receipt.reprint"
  /** Waktu kejadian menurut perangkat (ISO). */
  at: string
  user_id: string
  receipt_no: string
  created_at: string
}

/** Laporan barang rusak/kedaluwarsa dari perangkat ini (offline-sync.md, tahap 22). Stok baru berkurang setelah admin menyetujui. */
export interface QueuedWriteoff {
  id: string
  product_id: string
  barcode: string
  name: string
  unit: string
  qty: number
  reason: "damaged" | "expired" | "other"
  note: string
  reported_by: string
  reported_at: string
  created_at: string
  /** pending = menunggu kirim; synced = diterima server; failed = ditolak server (lihat sync_error). */
  sync_status: SyncStatus
  sync_error?: string
  /** Nomor WO dari server setelah terkirim. */
  number?: string
  synced_at?: string
}

export interface MetaRow {
  key: string
  value: string
}

/** Database satu toko: produk, transaksi, shift, dan meta toko itu saja (lihat offline-sync.md). */
class KasirDB extends Dexie {
  products!: EntityTable<Product, "id">
  meta!: EntityTable<MetaRow, "key">
  sales!: EntityTable<Sale, "id">
  heldOrders!: EntityTable<HeldOrder, "id">
  shifts!: EntityTable<Shift, "id">
  activityQueue!: EntityTable<QueuedActivity, "id">
  writeoffQueue!: EntityTable<QueuedWriteoff, "id">

  constructor(name: string) {
    super(name)
    this.version(1).stores({
      products: "id, barcode, name, category, updated_at",
      meta: "key",
      sales: "id, receipt_no, sold_at, sync_status",
      heldOrders: "id, held_at",
      shifts: "id, opened_at, sync_status",
    })
    // Tahap 17: antrean peristiwa untuk log aktivitas. Jangan ubah version(1).
    this.version(2).stores({ activityQueue: "id, created_at" })
    // Tahap 22: antrean laporan barang rusak/kedaluwarsa.
    this.version(3).stores({ writeoffQueue: "id, created_at, sync_status" })
  }
}

/** Database perangkat: hanya kredensial login offline (dipakai bersama semua toko dan usaha). */
class DeviceDB extends Dexie {
  credentials!: EntityTable<LocalCredential, "key">

  constructor() {
    super("kasirgesit-device")
    this.version(1).stores({ credentials: "key" })
  }
}

export const deviceDb = new DeviceDB()

export function storeDbName(tenantCode: string, storeId: number): string {
  return `kasirgesit-${tenantCode}-${storeId}`
}

const opened = new Map<string, KasirDB>()
let current: KasirDB | null = null

/** Arahkan `db` ke database toko ini (dibuat bila belum ada). Mengembalikan nama database. */
export function openStoreDb(tenantCode: string, storeId: number): string {
  const name = storeDbName(tenantCode, storeId)
  let d = opened.get(name)
  if (!d) {
    d = new KasirDB(name)
    opened.set(name, d)
  }
  current = d
  return name
}

/**
 * Penunjuk stabil ke database toko aktif. Kode lain tetap menulis `db.products`, `db.transaction(...)`, dll.
 * Antarmuka di bawah gerbang aplikasi dipasang ulang (key = nama database) setiap toko berganti.
 */
export const db: KasirDB = new Proxy({} as KasirDB, {
  get(_, prop) {
    if (!current) throw new Error("Database toko belum dibuka. Masuk dulu.")
    const v = Reflect.get(current, prop)
    return typeof v === "function" ? v.bind(current) : v
  },
})
