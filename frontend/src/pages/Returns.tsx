import { useCallback, useEffect, useState } from "react"
import { CircleAlert, CloudOff, Plus, Search } from "lucide-react"

import { ReturnForm } from "@/components/pos/ReturnForm"
import { ReturnSheet } from "@/components/pos/ReturnSheet"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { api } from "@/lib/api"
import { formatRupiah } from "@/lib/format"
import { METHOD_LABEL } from "@/lib/reportCsv"
import type { ReturnDetail, ReturnSummary } from "@/lib/returns"
import { useSync } from "@/sync/SyncProvider"

const th = "py-2 pr-4 text-left text-xs font-semibold text-muted-foreground"
const shortDate = (iso: string) => new Date(iso).toLocaleDateString("id-ID", { day: "numeric", month: "short", year: "numeric" })

/** Retur penjualan: daftar retur dan pintu masuk membuat retur. Admin, online. Lihat frontend.md (tahap 11). */
export function Returns() {
  const { online } = useSync()
  const [list, setList] = useState<ReturnSummary[] | null>(null)
  const [query, setQuery] = useState("")
  const [error, setError] = useState<string | null>(null)
  const [creating, setCreating] = useState(false)
  const [open, setOpen] = useState<{ id: string; initial?: ReturnDetail } | null>(null)

  const load = useCallback(async () => {
    try {
      const qs = new URLSearchParams()
      if (query.trim()) qs.set("q", query.trim())
      setList(await api<ReturnSummary[]>(`/returns?${qs}`))
      setError(null)
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat retur. Coba lagi.")
    }
  }, [query])

  useEffect(() => {
    if (!online) return
    const t = setTimeout(() => void load(), query ? 300 : 0)
    return () => clearTimeout(t)
  }, [online, load, query])

  // Formulir atau detail yang sedang terbuka tetap tampil bila koneksi putus.
  if (!online && !creating && !open) {
    return (
      <div className="mx-auto max-w-md py-16 text-center">
        <CloudOff className="mx-auto mb-3 size-8 text-muted-foreground" aria-hidden />
        <h2 className="text-xl font-bold">Retur butuh internet</h2>
        <p className="mt-2 text-muted-foreground">Sambungkan internet, lalu muat ulang halaman ini.</p>
      </div>
    )
  }

  return (
    <div className="mx-auto grid max-w-4xl gap-5">
      <h2 className="sr-only">Retur penjualan</h2>
      <div className="flex flex-wrap items-center gap-3">
        <div className="relative w-full sm:mr-auto sm:max-w-xs">
          <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
          <Input aria-label="Cari nomor retur atau struk" placeholder="Cari nomor retur atau struk" className="h-control pl-9" value={query} onChange={(e) => setQuery(e.target.value)} />
        </div>
        <Button className="max-sm:w-full" onClick={() => setCreating(true)}>
          <Plus strokeWidth={1.75} /> Buat retur
        </Button>
      </div>

      {error && (
        <p role="alert" className="flex items-center gap-2 rounded-md bg-accent px-3 py-2 text-sm font-medium text-destructive">
          <CircleAlert className="size-4 shrink-0" aria-hidden /> {error}
        </p>
      )}

      {list === null ? (
        !error && <Skeleton className="h-40" />
      ) : list.length === 0 ? (
        <Card className="shadow-card">
          <CardContent className="py-8 text-center text-muted-foreground">
            {query.trim() ? "Tidak ada retur yang cocok. Ubah kata kunci Anda." : "Belum ada retur. Tekan Buat retur untuk mengembalikan barang dari sebuah struk."}
          </CardContent>
        </Card>
      ) : (
        <Card className="shadow-card">
          <CardContent className="overflow-x-auto pt-4">
            <table className="w-full text-[15px]">
              <thead>
                <tr>
                  <th className={th}>No. retur</th>
                  <th className={th}>Struk asal</th>
                  <th className={th}>Tanggal</th>
                  <th className={th}>Metode</th>
                  <th className={`${th} text-right`}>Barang</th>
                  <th className={`${th} text-right`}>Nilai</th>
                </tr>
              </thead>
              <tbody>
                {list.map((r) => (
                  <tr key={r.id} className="cursor-pointer border-t hover:bg-muted/50" onClick={() => setOpen({ id: r.id })}>
                    <td className="whitespace-nowrap py-2 pr-4">
                      <button type="button" className="font-semibold underline-offset-2 hover:underline" onClick={(e) => { e.stopPropagation(); setOpen({ id: r.id }) }}>
                        {r.number}
                      </button>
                      {r.reason && <span className="block max-w-48 truncate text-xs text-muted-foreground">{r.reason}</span>}
                    </td>
                    <td className="whitespace-nowrap py-2 pr-4">{r.receipt_no}</td>
                    <td className="whitespace-nowrap py-2 pr-4">{shortDate(r.created_at)}</td>
                    <td className="whitespace-nowrap py-2 pr-4">{METHOD_LABEL[r.method] ?? r.method}</td>
                    <td className="num whitespace-nowrap py-2 pl-4 text-right">{r.qty}</td>
                    <td className="num whitespace-nowrap py-2 pl-4 text-right">{formatRupiah(r.total)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </CardContent>
        </Card>
      )}

      {creating && (
        <ReturnForm
          onClose={() => setCreating(false)}
          onDone={(saved) => {
            setCreating(false)
            setOpen({ id: saved.id, initial: saved })
            void load()
          }}
        />
      )}
      {open && <ReturnSheet id={open.id} initial={open.initial} onClose={() => setOpen(null)} />}
    </div>
  )
}
