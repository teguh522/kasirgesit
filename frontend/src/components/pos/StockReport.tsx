import { useCallback, useEffect, useMemo, useState } from "react"
import { createPortal } from "react-dom"
import { CircleAlert, CircleCheck, Clock, Download, Printer, Search } from "lucide-react"

import { Chips } from "@/components/pos/Chips"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { api } from "@/lib/api"
import { formatRupiah } from "@/lib/format"
import { signed } from "@/lib/opname"
import { RESOLUTION_LABEL } from "@/lib/supplierReturn"
import { REASON_LABEL as WRITEOFF_REASON } from "@/lib/writeoff"
import { filterStock, STATUS_LABEL, stockCsv, stockFileName, type StockItem, type StockReportData, type StockStatus } from "@/lib/stockReportCsv"

const th = "py-2 pr-4 text-left text-xs font-semibold text-muted-foreground"
const num = "num whitespace-nowrap py-2 pl-4 text-right"

function StatusBadge({ status }: { status: StockStatus }) {
  if (status === "out") return <Badge variant="danger"><CircleAlert /> {STATUS_LABEL.out}</Badge>
  if (status === "low") return <Badge variant="warning"><Clock /> {STATUS_LABEL.low}</Badge>
  return <Badge variant="success"><CircleCheck /> {STATUS_LABEL.ok}</Badge>
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <Card className="shadow-card">
      <CardContent className="grid gap-1 pt-4">
        <p className="text-xs font-semibold text-muted-foreground">{label}</p>
        <p className="num text-2xl font-extrabold">{value}</p>
      </CardContent>
    </Card>
  )
}

const longDate = (v: string) => new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "long", year: "numeric" }).format(new Date(`${v}T00:00:00`))

/** Tab Stok di halaman Laporan: stok saat ini + pergerakan pada rentang from..to. */
export function StockReport({ from, to, storeName, address, reloadKey, actionsSlot }: { from: string; to: string; storeName: string; address: string; reloadKey: number; actionsSlot: HTMLElement | null }) {
  const [data, setData] = useState<StockReportData | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  const [status, setStatus] = useState<StockStatus | "all">("all")
  const [query, setQuery] = useState("")

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      setData(await api<StockReportData>(`/reports/stock?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`))
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat laporan. Coba lagi.")
    } finally {
      setLoading(false)
    }
  }, [from, to])

  // reloadKey naik saat tombol Muat di induk ditekan.
  useEffect(() => {
    void load()
  }, [load, reloadKey])

  const shown = useMemo(() => (data ? filterStock(data.items, status, query) : []), [data, status, query])

  const exportExcel = () => {
    if (!data) return
    const url = URL.createObjectURL(new Blob([stockCsv(data, shown, storeName)], { type: "text/csv;charset=utf-8" }))
    const a = document.createElement("a")
    a.href = url
    a.download = stockFileName(data.from, data.to)
    document.body.appendChild(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(url)
  }
  const ready = !!data && !loading

  return (
    <>
      {actionsSlot && createPortal(
        <>
        <Button variant="secondary" disabled={!ready} onClick={() => window.print()}>
          <Printer strokeWidth={1.75} /> <span className="sm:hidden">Cetak PDF</span><span className="hidden sm:inline">Cetak / simpan PDF</span>
        </Button>
        <Button variant="secondary" disabled={!ready} onClick={exportExcel}>
          <Download strokeWidth={1.75} /> Unduh Excel
        </Button>
        </>,
        actionsSlot,
      )}

      {error && (
        <p role="alert" className="flex items-center gap-2 rounded-md bg-accent px-3 py-2 text-sm font-medium text-destructive">
          <CircleAlert className="size-4 shrink-0" aria-hidden /> {error}
        </p>
      )}

      {!data ? (
        !error && <Skeleton className="h-40" />
      ) : (
        <>
          <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
            <Stat label="Produk aktif" value={String(data.summary.product_count)} />
            <Stat label="Nilai persediaan" value={formatRupiah(data.summary.cost_value)} />
            <Stat label="Stok habis" value={String(data.summary.out_count)} />
            <Stat label="Stok menipis" value={String(data.summary.low_count)} />
          </div>
          <Card className="shadow-card">
            <CardContent className="grid gap-2 pt-4">
              <div className="flex flex-wrap items-baseline justify-between gap-2">
                <div>
                  <p className="text-xs font-semibold text-muted-foreground">Retur ke supplier pada rentang ini</p>
                  <p className="text-sm text-muted-foreground">{data.supplier_returns.count} retur, {data.supplier_returns.qty} barang</p>
                </div>
                <p className="num text-2xl font-extrabold">{formatRupiah(data.supplier_returns.total)}</p>
              </div>
              {data.supplier_returns.by_resolution.length > 0 && (
                <table className="w-full text-[15px]">
                  <thead>
                    <tr>
                      <th className={th}>Penyelesaian</th>
                      <th className={`${th} text-right`}>Retur</th>
                      <th className={`${th} text-right`}>Barang</th>
                      <th className={`${th} text-right`}>Nilai</th>
                    </tr>
                  </thead>
                  <tbody>
                    {data.supplier_returns.by_resolution.map((x) => (
                      <tr key={x.resolution} className="border-t">
                        <td className="py-2 pr-4">{RESOLUTION_LABEL[x.resolution]}</td>
                        <td className={num}>{x.count}</td>
                        <td className={num}>{x.qty}</td>
                        <td className={num}>{formatRupiah(x.total)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </CardContent>
          </Card>
          <Card className="shadow-card">
            <CardContent className="grid gap-2 pt-4">
              <div className="flex flex-wrap items-baseline justify-between gap-2">
                <div>
                  <p className="text-xs font-semibold text-muted-foreground">Kerugian barang rusak/kedaluwarsa pada rentang ini</p>
                  <p className="text-sm text-muted-foreground">{data.writeoffs.count} laporan disetujui, {data.writeoffs.qty} barang</p>
                </div>
                <p className="num text-2xl font-extrabold">{formatRupiah(data.writeoffs.loss)}</p>
              </div>
              {data.writeoffs.by_reason.length > 0 && (
                <table className="w-full text-[15px]">
                  <thead>
                    <tr>
                      <th className={th}>Alasan</th>
                      <th className={`${th} text-right`}>Laporan</th>
                      <th className={`${th} text-right`}>Barang</th>
                      <th className={`${th} text-right`}>Kerugian</th>
                    </tr>
                  </thead>
                  <tbody>
                    {data.writeoffs.by_reason.map((x) => (
                      <tr key={x.reason} className="border-t">
                        <td className="py-2 pr-4">{WRITEOFF_REASON[x.reason]}</td>
                        <td className={num}>{x.count}</td>
                        <td className={num}>{x.qty}</td>
                        <td className={num}>{formatRupiah(x.loss)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </CardContent>
          </Card>
          <p className="text-sm text-muted-foreground">Stok adalah kondisi saat ini. Terjual, Masuk, Penyesuaian (stok opname), Retur (barang masuk stok), dan Retur supplier (barang keluar ke supplier), dan Rusak (barang rusak/kedaluwarsa yang disetujui) dihitung pada rentang tanggal yang dipilih.</p>

          <div className="flex flex-wrap items-center gap-3">
            <Chips
              label="Filter status"
              value={status}
              onChange={setStatus}
              options={[{ id: "all", label: "Semua" }, { id: "out", label: "Habis" }, { id: "low", label: "Menipis" }]}
            />
            <div className="relative w-full sm:ml-auto sm:max-w-xs">
              <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
              <Input aria-label="Cari produk atau barcode" placeholder="Cari nama atau barcode" className="h-control pl-9" value={query} onChange={(e) => setQuery(e.target.value)} />
            </div>
          </div>

          <Card className="shadow-card">
            <CardContent className="overflow-x-auto pt-4">
              {shown.length === 0 ? (
                <p className="py-6 text-center text-muted-foreground">Tidak ada produk yang cocok. Ubah filter atau kata kunci Anda.</p>
              ) : (
                <table className="w-full text-[15px]">
                  <thead>
                    <tr>
                      <th className={th}>Produk</th>
                      <th className={th}>Status</th>
                      <th className={`${th} text-right`}>Stok</th>
                      <th className={`${th} text-right`}>Min.</th>
                      <th className={`${th} text-right`}>Terjual</th>
                      <th className={`${th} text-right`}>Masuk</th>
                      <th className={`${th} text-right`}>Penyesuaian</th>
                      <th className={`${th} text-right`}>Retur</th>
                      <th className={`${th} text-right`}>Retur supplier</th>
                      <th className={`${th} text-right`}>Rusak</th>
                      <th className={`${th} text-right`}>Nilai</th>
                    </tr>
                  </thead>
                  <tbody>
                    {shown.map((i) => (
                      <tr key={i.product_id} className="border-t align-top">
                        <td className="min-w-36 py-2 pr-4">
                          {i.name}
                          <span className="block text-xs text-muted-foreground">{i.barcode}{i.category ? ` · ${i.category}` : ""}</span>
                        </td>
                        <td className="py-2 pr-4"><StatusBadge status={i.status} /></td>
                        <td className={num}>{i.stock} {i.unit}</td>
                        <td className={num}>{i.min_stock}</td>
                        <td className={num}>{i.sold_qty}</td>
                        <td className={num}>{i.restock_qty}</td>
                        <td className={num}>{signed(i.adjustment_qty)}</td>
                        <td className={num}>{i.return_qty}</td>
                        <td className={num}>{i.supplier_return_qty}</td>
                        <td className={num}>{i.writeoff_qty}</td>
                        <td className={num}>{formatRupiah(i.stock_value)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </CardContent>
          </Card>

          {createPortal(<StockPrint data={data} items={shown} storeName={storeName} address={address} />, document.body)}
        </>
      )}
    </>
  )
}

/** Tata letak cetak (A4) laporan stok; memuat produk sesuai filter aktif. */
function StockPrint({ data, items, storeName, address }: { data: StockReportData; items: StockItem[]; storeName: string; address: string }) {
  const range = data.from === data.to ? longDate(data.from) : `${longDate(data.from)} sampai ${longDate(data.to)}`
  const printed = new Intl.DateTimeFormat("id-ID", { dateStyle: "long", timeStyle: "short" }).format(new Date())
  return (
    <div className="report-print" data-testid="report-print">
      <h1>{storeName}</h1>
      {address && <p>{address}</p>}
      <h2>Laporan stok</h2>
      <p>Pergerakan (Terjual, Masuk, Penyesuaian, Retur, Retur supplier, Rusak): {range}</p>
      <p>Dicetak: {printed}. Stok adalah kondisi saat dicetak.</p>
      <h3>Ringkasan</h3>
      <table>
        <tbody>
          <tr><td>Produk aktif</td><td className="r">{data.summary.product_count}</td></tr>
          <tr><td>Nilai persediaan (harga beli)</td><td className="r">{formatRupiah(data.summary.cost_value)}</td></tr>
          <tr><td>Stok habis</td><td className="r">{data.summary.out_count}</td></tr>
          <tr><td>Stok menipis</td><td className="r">{data.summary.low_count}</td></tr>
          <tr><td>Retur ke supplier ({data.supplier_returns.count} retur, {data.supplier_returns.qty} barang)</td><td className="r">{formatRupiah(data.supplier_returns.total)}</td></tr>
          {data.supplier_returns.by_resolution.map((x) => (
            <tr key={x.resolution}><td>&nbsp;&nbsp;{RESOLUTION_LABEL[x.resolution]} ({x.count} retur, {x.qty} barang)</td><td className="r">{formatRupiah(x.total)}</td></tr>
          ))}
          <tr><td>Kerugian barang rusak/kedaluwarsa ({data.writeoffs.count} laporan, {data.writeoffs.qty} barang)</td><td className="r">{formatRupiah(data.writeoffs.loss)}</td></tr>
          {data.writeoffs.by_reason.map((x) => (
            <tr key={x.reason}><td>&nbsp;&nbsp;{WRITEOFF_REASON[x.reason]} ({x.count} laporan, {x.qty} barang)</td><td className="r">{formatRupiah(x.loss)}</td></tr>
          ))}
        </tbody>
      </table>
      <h3>Produk ({items.length})</h3>
      <table>
        <thead>
          <tr><th>Produk</th><th>Status</th><th className="r">Stok</th><th className="r">Min.</th><th className="r">Terjual</th><th className="r">Masuk</th><th className="r">Penyes.</th><th className="r">Retur</th><th className="r">Retur sup.</th><th className="r">Rusak</th><th className="r">Nilai</th></tr>
        </thead>
        <tbody>
          {items.map((i) => (
            <tr key={i.product_id}>
              <td>{i.name} <small>{i.barcode}</small></td>
              <td>{STATUS_LABEL[i.status]}</td>
              <td className="r">{i.stock} {i.unit}</td>
              <td className="r">{i.min_stock}</td>
              <td className="r">{i.sold_qty}</td>
              <td className="r">{i.restock_qty}</td>
              <td className="r">{signed(i.adjustment_qty)}</td>
              <td className="r">{i.return_qty}</td>
              <td className="r">{i.supplier_return_qty}</td>
              <td className="r">{i.writeoff_qty}</td>
              <td className="r">{formatRupiah(i.stock_value)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
