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

export interface User {
  id: string
  username: string
  name: string
  role: "admin" | "cashier"
}

/** Kredensial untuk login saat offline. Yang disimpan hanya hash PBKDF2, bukan kata sandi/PIN. */
export interface LocalCredential {
  username: string
  salt: string
  hash: string
  iterations: number
  user: User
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

/** Transaksi lokal (outbox). Bentuk sama dengan yang nanti dikirim ke server (tahap 4). */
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
  sync_status: "pending"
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

export interface MetaRow {
  key: string
  value: string
}

class KasirDB extends Dexie {
  products!: EntityTable<Product, "id">
  credentials!: EntityTable<LocalCredential, "username">
  meta!: EntityTable<MetaRow, "key">
  sales!: EntityTable<Sale, "id">
  heldOrders!: EntityTable<HeldOrder, "id">

  constructor() {
    super("kasirgesit")
    this.version(1).stores({
      products: "id, barcode, name, category, updated_at",
      credentials: "username",
      meta: "key",
    })
    // v2 (tahap 3): transaksi lokal dan pesanan ditahan.
    this.version(2).stores({
      products: "id, barcode, name, category, updated_at",
      credentials: "username",
      meta: "key",
      sales: "id, receipt_no, sold_at, sync_status",
      heldOrders: "id, held_at",
    })
  }
}

export const db = new KasirDB()
