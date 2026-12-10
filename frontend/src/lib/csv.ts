import { parseRupiah } from "@/lib/format"

export const MAX_IMPORT_ROWS = 1000

export interface ImportRow {
  barcode: string
  name: string
  category: string
  unit: string
  cost_price: number
  sell_price: number
  stock: number
  min_stock: number
}

export interface RowError {
  /** Urutan baris data (1 = baris pertama setelah judul kolom). */
  row: number
  error: string
}

export interface ParsedCsv {
  rows: ImportRow[]
  errors: RowError[]
  /** Galat yang membuat berkas tidak bisa diproses sama sekali. */
  fatal?: string
}

export const CSV_TEMPLATE = [
  "barcode,nama,kategori,satuan,harga_beli,harga_jual,stok,stok_minimum",
  "8991234500011,Indomie Goreng,Makanan,pcs,3000,3500,40,5",
  "8991234500028,Teh Botol 450 ml,Minuman,botol,3500,5000,24,6",
  "",
].join("\r\n")

/** Mengurai CSV (RFC 4180 sederhana): kutip ganda, "" sebagai kutip, baris baru dalam kutip, BOM, pemisah , atau ; . */
export function parseCsv(text: string): string[][] {
  if (text.charCodeAt(0) === 0xfeff) text = text.slice(1)
  const firstLine = text.split(/\r?\n/, 1)[0] ?? ""
  let inQ = false
  let commas = 0
  let semis = 0
  for (const ch of firstLine) {
    if (ch === '"') inQ = !inQ
    else if (!inQ && ch === ",") commas++
    else if (!inQ && ch === ";") semis++
  }
  const sep = semis > commas ? ";" : ","

  const out: string[][] = []
  let row: string[] = []
  let cell = ""
  inQ = false
  const endCell = () => {
    row.push(cell)
    cell = ""
  }
  const endRow = () => {
    endCell()
    if (row.some((c) => c.trim() !== "")) out.push(row.map((c) => c.trim()))
    row = []
  }
  for (let i = 0; i < text.length; i++) {
    const ch = text[i]
    if (inQ) {
      if (ch === '"') {
        if (text[i + 1] === '"') {
          cell += '"'
          i++
        } else inQ = false
      } else cell += ch
    } else if (ch === '"') inQ = true
    else if (ch === sep) endCell()
    else if (ch === "\n") endRow()
    else if (ch === "\r") continue
    else cell += ch
  }
  if (cell !== "" || row.length > 0) endRow()
  return out
}

/** Rupiah bulat: "18000", "18.000", "Rp 18.000". Desimal atau teks lain -> null (tidak dibulatkan diam-diam). */
export function parseMoney(raw: string): number | null {
  const s = raw.replace(/^rp\.?\s*/i, "").replace(/\s/g, "")
  if (s === "") return 0
  if (/^\d+$/.test(s)) return Number(s)
  if (/^\d{1,3}(\.\d{3})+$/.test(s)) return parseRupiah(s)
  return null
}

const ALIASES: Record<string, keyof ImportRow> = {
  barcode: "barcode",
  nama: "name",
  name: "name",
  kategori: "category",
  category: "category",
  satuan: "unit",
  unit: "unit",
  harga_beli: "cost_price",
  cost_price: "cost_price",
  harga_jual: "sell_price",
  sell_price: "sell_price",
  stok: "stock",
  stock: "stock",
  stok_minimum: "min_stock",
  min_stock: "min_stock",
}
const REQUIRED: (keyof ImportRow)[] = ["barcode", "name", "sell_price"]
const LABEL: Record<keyof ImportRow, string> = {
  barcode: "barcode",
  name: "nama",
  category: "kategori",
  unit: "satuan",
  cost_price: "harga_beli",
  sell_price: "harga_jual",
  stock: "stok",
  min_stock: "stok_minimum",
}
const MONEY_MAX = 1_000_000_000_000
const STOCK_MAX = 1_000_000

export function parseProductCsv(text: string): ParsedCsv {
  const table = parseCsv(text)
  if (table.length === 0) return { rows: [], errors: [], fatal: "Berkas kosong. Gunakan contoh CSV sebagai acuan." }

  const col: Partial<Record<keyof ImportRow, number>> = {}
  table[0].forEach((h, i) => {
    const key = ALIASES[h.trim().toLowerCase().replace(/[\s-]+/g, "_")]
    if (key && col[key] === undefined) col[key] = i
  })
  const missing = REQUIRED.filter((k) => col[k] === undefined).map((k) => LABEL[k])
  if (missing.length) {
    return { rows: [], errors: [], fatal: `Kolom wajib tidak ditemukan: ${missing.join(", ")}. Periksa baris judul (baris pertama) berkas Anda.` }
  }
  const data = table.slice(1)
  if (data.length === 0) return { rows: [], errors: [], fatal: "Berkas hanya berisi judul kolom. Tambahkan baris produk." }
  if (data.length > MAX_IMPORT_ROWS) {
    return { rows: [], errors: [], fatal: `Berkas berisi ${data.length} baris; maksimal ${MAX_IMPORT_ROWS}. Bagi menjadi beberapa berkas.` }
  }

  const rows: ImportRow[] = []
  const errors: RowError[] = []
  const seen = new Map<string, number>()
  data.forEach((cells, idx) => {
    const n = idx + 1
    const get = (k: keyof ImportRow) => (col[k] === undefined ? "" : (cells[col[k]!] ?? "").trim())
    const err = (e: string) => errors.push({ row: n, error: e })

    const barcode = get("barcode")
    const name = get("name")
    if (!barcode) return err("Barcode kosong.")
    if (/^\d(\.\d+)?e\+?\d+$/i.test(barcode)) return err("Barcode tampak berubah menjadi notasi ilmiah oleh Excel. Format kolom barcode sebagai Teks, lalu simpan ulang.")
    if (!name) return err("Nama produk kosong.")
    if (seen.has(barcode)) return err(`Barcode sama dengan baris ${seen.get(barcode)}.`)

    const money = (k: "cost_price" | "sell_price") => {
      const v = parseMoney(get(k))
      if (v === null) err(`Kolom ${LABEL[k]} harus rupiah bulat tanpa desimal (contoh 18000 atau 18.000).`)
      else if (v > MONEY_MAX) err(`Kolom ${LABEL[k]} terlalu besar.`)
      return v
    }
    const count = (k: "stock" | "min_stock") => {
      const s = get(k)
      if (s === "") return 0
      if (!/^\d+$/.test(s) || Number(s) > STOCK_MAX) {
        err(`Kolom ${LABEL[k]} harus bilangan bulat 0 sampai ${STOCK_MAX}.`)
        return null
      }
      return Number(s)
    }
    const before = errors.length
    const cost = money("cost_price")
    if (errors.length > before) return
    const sell = money("sell_price")
    if (errors.length > before) return
    const stock = count("stock")
    if (errors.length > before) return
    const minStock = count("min_stock")
    if (errors.length > before) return

    seen.set(barcode, n)
    rows.push({
      barcode,
      name,
      category: get("category"),
      unit: get("unit") || "pcs",
      cost_price: cost!,
      sell_price: sell!,
      stock: stock!,
      min_stock: minStock!,
    })
  })
  return { rows, errors }
}
