import { useCallback, useEffect, useState } from "react"
import { useLiveQuery } from "dexie-react-hooks"
import { CircleAlert, CircleCheck, CloudOff, RefreshCw } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { db } from "@/db/db"
import { api } from "@/lib/api"
import { formatRupiah } from "@/lib/format"
import { differenceLabel } from "@/lib/shift"
import { useSync } from "@/sync/SyncProvider"

interface DailyReport {
  date: string
  sales_count: number
  total: number
  discount: number
  cost: number
  gross_profit: number
  by_payment: { method: string; count: number; amount: number }[]
  by_cashier: { cashier_id: string; name: string; sales_count: number; total: number }[]
  top_products: { product_id: string; name: string; qty: number; revenue: number }[]
  shifts: {
    id: string
    cashier_name: string
    device_id: string
    opened_at: string
    closed_at: string | null
    opening_cash: number
    expected_cash: number | null
    counted_cash: number | null
    difference: number | null
    note: string
  }[]
}

const METHOD_LABEL: Record<string, string> = { cash: "Tunai", qris: "QRIS", transfer: "Transfer" }

/** Tanggal hari ini menurut jam perangkat, format TTTT-BB-HH (server memakai zona Asia/Jakarta). */
function today(): string {
  const d = new Date()
  const p = (n: number) => String(n).padStart(2, "0")
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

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
const num = "num py-2 pl-4 text-right"

export function Reports() {
  const { online } = useSync()
  const [date, setDate] = useState(today)
  const [data, setData] = useState<DailyReport | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  const unsynced = useLiveQuery(() => db.sales.where("sync_status").anyOf("pending", "failed").count(), [], 0)

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      setData(await api<DailyReport>(`/reports/daily?date=${encodeURIComponent(date)}`))
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat laporan. Coba lagi.")
    } finally {
      setLoading(false)
    }
  }, [date])

  useEffect(() => {
    if (online) void load()
  }, [online, load])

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
      <div className="flex flex-wrap items-end gap-3">
        <h2 className="mr-auto text-2xl font-bold">Laporan harian</h2>
        <div className="grid gap-1">
          <Label htmlFor="report-date">Tanggal</Label>
          <Input id="report-date" type="date" className="h-control w-44" value={date} max={today()} onChange={(e) => e.target.value && setDate(e.target.value)} />
        </div>
        <Button variant="secondary" disabled={loading} onClick={() => void load()}>
          <RefreshCw className={loading ? "animate-spin" : ""} strokeWidth={1.75} /> Muat
        </Button>
      </div>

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

          {data.sales_count === 0 && <p className="text-muted-foreground">Belum ada transaksi pada tanggal ini.</p>}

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
              <p className="text-muted-foreground">Tidak ada shift yang dibuka pada tanggal ini.</p>
            ) : (
              <table className="w-full text-[15px]">
                <thead>
                  <tr>
                    <th className={th}>Kasir</th>
                    <th className={th}>Jam</th>
                    <th className={`${th} text-right`}>Modal</th>
                    <th className={`${th} text-right`}>Seharusnya</th>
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
    </div>
  )
}
