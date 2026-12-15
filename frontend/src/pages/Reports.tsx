import { useCallback, useEffect, useState } from "react"
import { useLiveQuery } from "dexie-react-hooks"
import { createPortal } from "react-dom"
import { CircleAlert, CircleCheck, CloudOff, Download, Printer, RefreshCw } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { Chips } from "@/components/pos/Chips"
import { StockReport } from "@/components/pos/StockReport"
import { DatePicker } from "@/components/pos/DatePicker"
import { db } from "@/db/db"
import { api } from "@/lib/api"
import { useAuth } from "@/lib/auth"
import { FEATURE } from "@/lib/features"
import { formatRupiah } from "@/lib/format"
import { METHOD_LABEL, reportCsv, reportFileName, type DailyReport } from "@/lib/reportCsv"
import { differenceLabel } from "@/lib/shift"
import { readStoreProfile, useSync } from "@/sync/SyncProvider"

/** Tanggal hari ini menurut jam perangkat, format TTTT-BB-HH (server memakai zona Asia/Jakarta). */
function today(): string {
  const d = new Date()
  const p = (n: number) => String(n).padStart(2, "0")
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

function addDays(value: string, n: number): string {
  const [y, m, d] = value.split("-").map(Number)
  const t = new Date(y, m - 1, d + n)
  const p = (x: number) => String(x).padStart(2, "0")
  return `${t.getFullYear()}-${p(t.getMonth() + 1)}-${p(t.getDate())}`
}

const MAX_DAYS = 366
const days = (from: string, to: string) => Math.round((Date.parse(to) - Date.parse(from)) / 86400000) + 1
const longDate = (v: string) => new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "long", year: "numeric" }).format(new Date(`${v}T00:00:00`))

const time = (iso: string) => new Date(iso).toLocaleTimeString("id-ID", { hour: "2-digit", minute: "2-digit" })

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

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <Card className="shadow-card">
      <CardHeader>
        <CardTitle className="text-lg font-bold">{title}</CardTitle>
      </CardHeader>
      <CardContent className="overflow-x-auto">{children}</CardContent>
    </Card>
  )
}

const th = "py-2 pr-4 text-left text-xs font-semibold text-muted-foreground"
const num = "num whitespace-nowrap py-2 pl-4 text-right"

export function Reports() {
  const { online } = useSync()
  const { has } = useAuth()
  const showSales = has(FEATURE.reportsSales)
  const showStock = has(FEATURE.reportsStock)
  const [from, setFrom] = useState(today)
  const [to, setTo] = useState(today)
  const [tab, setTab] = useState<"sales" | "stock">(showSales ? "sales" : "stock")
  const [reloadKey, setReloadKey] = useState(0)
  // Tempat tombol ekspor di baris Pintasan; tab Stok memasukkan tombolnya ke sini lewat portal.
  const [actionsSlot, setActionsSlot] = useState<HTMLElement | null>(null)
  const [data, setData] = useState<DailyReport | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  const store = useLiveQuery(readStoreProfile, [], undefined)
  const unsynced = useLiveQuery(() => db.sales.where("sync_status").anyOf("pending", "failed").count(), [], 0)

  const load = useCallback(async () => {
    if (days(from, to) > MAX_DAYS) {
      setError("Rentang terlalu panjang. Pilih maksimal 1 tahun.")
      return
    }
    setLoading(true)
    setError(null)
    try {
      setData(await api<DailyReport>(`/reports/daily?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`))
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat laporan. Coba lagi.")
    } finally {
      setLoading(false)
    }
  }, [from, to])

  useEffect(() => {
    if (online && tab === "sales") void load()
  }, [online, tab, load])

  const setRange = (f: string, t: string) => {
    setFrom(f)
    setTo(t)
  }
  const changeFrom = (v: string) => {
    setFrom(v)
    if (to < v) setTo(v)
  }
  const exportExcel = () => {
    if (!data) return
    const url = URL.createObjectURL(new Blob([reportCsv(data, store?.name ?? "Kasirgesit")], { type: "text/csv;charset=utf-8" }))
    const a = document.createElement("a")
    a.href = url
    a.download = reportFileName(data.from, data.to)
    document.body.appendChild(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(url)
  }
  const multi = from !== to
  const ready = !!data && !loading

  if (!online) {
    return (
      <div className="mx-auto max-w-md py-16 text-center">
        <CloudOff className="mx-auto mb-3 size-8 text-muted-foreground" aria-hidden />
        <h2 className="text-xl font-bold">Laporan butuh internet</h2>
        <p className="mt-2 text-muted-foreground">Sambungkan internet, lalu muat ulang halaman ini.</p>
      </div>
    )
  }

  return (
    <div className="mx-auto grid max-w-4xl gap-5">
      <h2 className="sr-only">{tab === "sales" ? "Laporan penjualan" : "Laporan stok"}</h2>
      {showSales && showStock && (
        <Chips label="Jenis laporan" value={tab} onChange={setTab} options={[{ id: "sales", label: "Penjualan" }, { id: "stock", label: "Stok" }]} />
      )}
      <div className="flex flex-wrap items-end gap-x-3 gap-y-4">
        <div className="grid w-full gap-1 sm:w-auto">
          <span className="text-sm font-medium">Pintasan</span>
          <div className="grid grid-cols-3 gap-2 sm:flex">
            <Button variant="secondary" onClick={() => setRange(today(), today())}>Hari ini</Button>
            <Button variant="secondary" onClick={() => setRange(addDays(today(), -6), today())}>7 hari</Button>
            <Button variant="secondary" onClick={() => setRange(today().slice(0, 8) + "01", today())}>Bulan ini</Button>
          </div>
        </div>
        <div className="grid w-full grid-cols-2 items-end gap-3 sm:ml-auto sm:flex sm:w-auto [&>*]:min-w-0">
          <div className="grid gap-1">
            <Label htmlFor="report-from">Dari</Label>
            <DatePicker className="w-full sm:w-52" id="report-from" value={from} max={today()} onChange={changeFrom} />
          </div>
          <div className="grid gap-1">
            <Label htmlFor="report-to">Sampai</Label>
            <DatePicker className="w-full sm:w-52" id="report-to" value={to} min={from} max={today()} onChange={setTo} />
          </div>
          <Button className="col-span-2 sm:col-span-1" variant="secondary" disabled={loading} onClick={() => (tab === "sales" ? void load() : setReloadKey((k) => k + 1))}>
            <RefreshCw className={loading ? "animate-spin" : ""} strokeWidth={1.75} /> Muat
          </Button>
        </div>
      </div>
      <div ref={setActionsSlot} className="grid grid-cols-2 gap-2 sm:flex sm:justify-end">
        {tab === "sales" && (
          <>
            <Button variant="secondary" disabled={!ready} onClick={() => window.print()}>
              <Printer strokeWidth={1.75} /> <span className="sm:hidden">Cetak PDF</span><span className="hidden sm:inline">Cetak / simpan PDF</span>
            </Button>
            <Button variant="secondary" disabled={!ready} onClick={exportExcel}>
              <Download strokeWidth={1.75} /> Unduh Excel
            </Button>
          </>
        )}
      </div>

      {tab === "stock" ? (
        <StockReport from={from} to={to} storeName={store?.name ?? "Kasirgesit"} address={store?.address ?? ""} reloadKey={reloadKey} actionsSlot={actionsSlot} />
      ) : (
        <>
        {unsynced > 0 && (
          <p role="status" className="flex items-center gap-2 rounded-md border bg-warning-soft px-3 py-2 text-sm font-medium text-warning">
            <CircleAlert className="size-4 shrink-0" aria-hidden />
            {unsynced} transaksi di perangkat ini belum terkirim dan belum masuk laporan.
          </p>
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
              <Stat label="Omzet" value={formatRupiah(data.total)} />
              <Stat label="Transaksi" value={String(data.sales_count)} />
              <Stat label="Laba kotor" value={formatRupiah(data.gross_profit)} />
              <Stat label="Diskon" value={formatRupiah(data.discount)} />
            </div>
            {data.returns_count > 0 && (
              <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
                <Stat label={`Retur (${data.returns_count})`} value={formatRupiah(data.returns_total)} />
                <Stat label="Omzet bersih" value={formatRupiah(data.net_total)} />
                <Stat label="Laba bersih" value={formatRupiah(data.net_profit)} />
              </div>
            )}

            {data.writeoff_count > 0 && (
              <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
                <Stat label={`Kerugian barang rusak (${data.writeoff_count})`} value={formatRupiah(data.writeoff_loss)} />
                <Stat label="Laba setelah kerugian" value={formatRupiah(data.profit_after_writeoff)} />
              </div>
            )}

            {data.sales_count === 0 && <p className="text-muted-foreground">Belum ada transaksi pada {multi ? "rentang" : "tanggal"} ini.</p>}

            {multi && data.daily.length > 1 && (
              <Section title="Per hari">
                <table className="w-full text-[15px]">
                  <thead><tr><th className={th}>Tanggal</th><th className={`${th} text-right`}>Transaksi</th><th className={`${th} text-right`}>Omzet</th><th className={`${th} text-right`}>Laba kotor</th><th className={`${th} text-right`}>Retur</th><th className={`${th} text-right`}>Rusak</th></tr></thead>
                  <tbody>
                    {data.daily.map((d) => (
                      <tr key={d.date} className="border-t">
                        <td className="py-2 pr-4">{longDate(d.date)}</td>
                        <td className={num}>{d.sales_count}</td>
                        <td className={num}>{formatRupiah(d.total)}</td>
                        <td className={num}>{formatRupiah(d.gross_profit)}</td>
                        <td className={num}>{formatRupiah(d.returns_total)}</td>
                        <td className={num}>{formatRupiah(d.writeoff_loss)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </Section>
            )}

            {data.sales_count > 0 && (
              <div className="grid gap-5 md:grid-cols-2">
                <Section title="Per metode bayar">
                  <table className="w-full text-[15px]">
                    <thead><tr><th className={th}>Metode</th><th className={`${th} text-right`}>Transaksi</th><th className={`${th} text-right`}>Jumlah</th></tr></thead>
                    <tbody>
                      {data.by_payment.map((p) => (
                        <tr key={p.method} className="border-t">
                          <td className="py-2 pr-4">{METHOD_LABEL[p.method] ?? p.method}</td>
                          <td className={num}>{p.count}</td>
                          <td className={num}>{formatRupiah(p.amount)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </Section>
                <Section title="Per kasir">
                  <table className="w-full text-[15px]">
                    <thead><tr><th className={th}>Kasir</th><th className={`${th} text-right`}>Transaksi</th><th className={`${th} text-right`}>Total</th></tr></thead>
                    <tbody>
                      {data.by_cashier.map((c) => (
                        <tr key={c.cashier_id} className="border-t">
                          <td className="py-2 pr-4">{c.name || "Tidak dikenal"}</td>
                          <td className={num}>{c.sales_count}</td>
                          <td className={num}>{formatRupiah(c.total)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </Section>
              </div>
            )}

            {data.returns_by_payment.length > 0 && (
              <Section title="Retur per metode bayar">
                <table className="w-full text-[15px]">
                  <thead><tr><th className={th}>Metode</th><th className={`${th} text-right`}>Retur</th><th className={`${th} text-right`}>Jumlah dikembalikan</th></tr></thead>
                  <tbody>
                    {data.returns_by_payment.map((p) => (
                      <tr key={p.method} className="border-t">
                        <td className="py-2 pr-4">{METHOD_LABEL[p.method] ?? p.method}</td>
                        <td className={num}>{p.count}</td>
                        <td className={num}>{formatRupiah(p.amount)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </Section>
            )}

            {data.top_products.length > 0 && (
              <Section title="Produk terlaris">
                <table className="w-full text-[15px]">
                  <thead><tr><th className={th}>Produk</th><th className={`${th} text-right`}>Terjual</th><th className={`${th} text-right`}>Pendapatan</th></tr></thead>
                  <tbody>
                    {data.top_products.map((p) => (
                      <tr key={p.product_id} className="border-t">
                        <td className="py-2 pr-4">{p.name}</td>
                        <td className={num}>{p.qty}</td>
                        <td className={num}>{formatRupiah(p.revenue)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </Section>
            )}

            <Section title="Shift">
              {data.shifts.length === 0 ? (
                <p className="text-muted-foreground">Tidak ada shift yang dibuka pada {multi ? "rentang" : "tanggal"} ini.</p>
              ) : (
                <table className="w-full text-[15px]">
                  <thead>
                    <tr>
                      <th className={th}>Kasir</th>
                      <th className={th}>Jam</th>
                      <th className={`${th} text-right`}>Modal</th>
                      <th className={`${th} text-right`}>Seharusnya</th>
                      <th className={`${th} text-right`}>Retur tunai</th>
                      <th className={`${th} text-right`}>Uang fisik</th>
                      <th className={th}>Selisih</th>
                    </tr>
                  </thead>
                  <tbody>
                    {data.shifts.map((s) => (
                      <tr key={s.id} className="border-t align-top">
                        <td className="py-2 pr-4">
                          {s.cashier_name || "Tidak dikenal"}
                          {s.note && <span className="block text-xs text-muted-foreground">{s.note}</span>}
                        </td>
                        <td className="py-2 pr-4 whitespace-nowrap">{time(s.opened_at)} – {s.closed_at ? time(s.closed_at) : "…"}</td>
                        <td className={num}>{formatRupiah(s.opening_cash)}</td>
                        <td className={num}>{s.expected_cash === null ? "-" : formatRupiah(s.expected_cash)}</td>
                        <td className={num}>{s.cash_refunds > 0 ? formatRupiah(s.cash_refunds) : "-"}</td>
                        <td className={num}>{s.counted_cash === null ? "-" : formatRupiah(s.counted_cash)}</td>
                        <td className="py-2 pl-4">
                          {s.difference === null ? (
                            <Badge variant="info">Masih terbuka</Badge>
                          ) : s.difference === 0 ? (
                            <Badge variant="success"><CircleCheck /> Pas</Badge>
                          ) : (
                            <Badge variant="warning"><CircleAlert /> {differenceLabel(s.difference)}</Badge>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </Section>
          </>
        )}
        {data && createPortal(<ReportPrint data={data} storeName={store?.name ?? "Kasirgesit"} address={store?.address ?? ""} />, document.body)}
        </>
      )}
    </div>
  )
}

/** Tata letak cetak (A4): tersembunyi di layar, satu-satunya yang tercetak saat window.print(). */
function ReportPrint({ data, storeName, address }: { data: DailyReport; storeName: string; address: string }) {
  const range = data.from === data.to ? longDate(data.from) : `${longDate(data.from)} sampai ${longDate(data.to)}`
  const printed = new Intl.DateTimeFormat("id-ID", { dateStyle: "long", timeStyle: "short" }).format(new Date())
  return (
    <div className="report-print" data-testid="report-print">
      <h1>{storeName}</h1>
      {address && <p>{address}</p>}
      <h2>Laporan penjualan</h2>
      <p>Periode: {range}</p>
      <p>Dicetak: {printed}</p>

      <h3>Ringkasan</h3>
      <table>
        <tbody>
          <tr><td>Omzet</td><td className="r">{formatRupiah(data.total)}</td></tr>
          <tr><td>Transaksi</td><td className="r">{data.sales_count}</td></tr>
          <tr><td>Diskon</td><td className="r">{formatRupiah(data.discount)}</td></tr>
          <tr><td>Harga pokok</td><td className="r">{formatRupiah(data.cost)}</td></tr>
          <tr><td><b>Laba kotor</b></td><td className="r"><b>{formatRupiah(data.gross_profit)}</b></td></tr>
          {data.returns_count > 0 && (
            <>
              <tr><td>Retur ({data.returns_count})</td><td className="r">{formatRupiah(data.returns_total)}</td></tr>
              <tr><td>Omzet bersih</td><td className="r">{formatRupiah(data.net_total)}</td></tr>
              <tr><td><b>Laba bersih</b></td><td className="r"><b>{formatRupiah(data.net_profit)}</b></td></tr>
            </>
          )}
          {data.writeoff_count > 0 && (
            <>
              <tr><td>Kerugian barang rusak ({data.writeoff_count})</td><td className="r">{formatRupiah(data.writeoff_loss)}</td></tr>
              <tr><td><b>Laba setelah kerugian</b></td><td className="r"><b>{formatRupiah(data.profit_after_writeoff)}</b></td></tr>
            </>
          )}
        </tbody>
      </table>

      {data.daily.length > 1 && (
        <>
          <h3>Per hari</h3>
          <table>
            <thead><tr><th>Tanggal</th><th className="r">Transaksi</th><th className="r">Omzet</th><th className="r">Laba kotor</th><th className="r">Retur</th><th className="r">Rusak</th></tr></thead>
            <tbody>
              {data.daily.map((d) => (
                <tr key={d.date}><td>{longDate(d.date)}</td><td className="r">{d.sales_count}</td><td className="r">{formatRupiah(d.total)}</td><td className="r">{formatRupiah(d.gross_profit)}</td><td className="r">{formatRupiah(d.returns_total)}</td><td className="r">{formatRupiah(d.writeoff_loss)}</td></tr>
              ))}
            </tbody>
          </table>
        </>
      )}

      {data.by_payment.length > 0 && (
        <>
          <h3>Per metode bayar</h3>
          <table>
            <thead><tr><th>Metode</th><th className="r">Transaksi</th><th className="r">Jumlah</th></tr></thead>
            <tbody>
              {data.by_payment.map((p) => (
                <tr key={p.method}><td>{METHOD_LABEL[p.method] ?? p.method}</td><td className="r">{p.count}</td><td className="r">{formatRupiah(p.amount)}</td></tr>
              ))}
            </tbody>
          </table>
        </>
      )}

      {data.by_cashier.length > 0 && (
        <>
          <h3>Per kasir</h3>
          <table>
            <thead><tr><th>Kasir</th><th className="r">Transaksi</th><th className="r">Total</th></tr></thead>
            <tbody>
              {data.by_cashier.map((c) => (
                <tr key={c.cashier_id}><td>{c.name || "Tidak dikenal"}</td><td className="r">{c.sales_count}</td><td className="r">{formatRupiah(c.total)}</td></tr>
              ))}
            </tbody>
          </table>
        </>
      )}

      {data.top_products.length > 0 && (
        <>
          <h3>Produk terlaris</h3>
          <table>
            <thead><tr><th>Produk</th><th className="r">Terjual</th><th className="r">Pendapatan</th></tr></thead>
            <tbody>
              {data.top_products.map((p) => (
                <tr key={p.product_id}><td>{p.name}</td><td className="r">{p.qty}</td><td className="r">{formatRupiah(p.revenue)}</td></tr>
              ))}
            </tbody>
          </table>
        </>
      )}

      {data.returns_by_payment.length > 0 && (
        <>
          <h3>Retur per metode bayar</h3>
          <table>
            <thead><tr><th>Metode</th><th className="r">Retur</th><th className="r">Jumlah dikembalikan</th></tr></thead>
            <tbody>
              {data.returns_by_payment.map((p) => (
                <tr key={p.method}><td>{METHOD_LABEL[p.method] ?? p.method}</td><td className="r">{p.count}</td><td className="r">{formatRupiah(p.amount)}</td></tr>
              ))}
            </tbody>
          </table>
        </>
      )}

      {data.shifts.length > 0 && (
        <>
          <h3>Shift</h3>
          <table>
            <thead>
              <tr><th>Tanggal</th><th>Kasir</th><th>Jam</th><th className="r">Modal</th><th className="r">Seharusnya</th><th className="r">Retur tunai</th><th className="r">Uang fisik</th><th>Selisih</th></tr>
            </thead>
            <tbody>
              {data.shifts.map((s) => (
                <tr key={s.id}>
                  <td>{longDate(s.opened_at.slice(0, 10))}</td>
                  <td>{s.cashier_name || "Tidak dikenal"}</td>
                  <td>{time(s.opened_at)} – {s.closed_at ? time(s.closed_at) : "..."}</td>
                  <td className="r">{formatRupiah(s.opening_cash)}</td>
                  <td className="r">{s.expected_cash === null ? "-" : formatRupiah(s.expected_cash)}</td>
                  <td className="r">{s.cash_refunds > 0 ? formatRupiah(s.cash_refunds) : "-"}</td>
                  <td className="r">{s.counted_cash === null ? "-" : formatRupiah(s.counted_cash)}</td>
                  <td>{s.difference === null ? "Masih terbuka" : s.difference === 0 ? "Pas" : differenceLabel(s.difference)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )}
    </div>
  )
}
