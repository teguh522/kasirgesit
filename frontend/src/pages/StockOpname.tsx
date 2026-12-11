import { useCallback, useEffect, useMemo, useState } from "react"
import { CircleAlert, ClipboardCheck, CloudOff, Plus } from "lucide-react"

import { Chips } from "@/components/pos/Chips"
import { OpnameSheet } from "@/components/pos/OpnameSheet"
import { OpnameStatusBadge } from "@/components/pos/OpnameStatusBadge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { api } from "@/lib/api"
import { formatRupiah } from "@/lib/format"
import { signed, type OpnameStatus, type OpnameSummary } from "@/lib/opname"
import { useSync } from "@/sync/SyncProvider"

type Filter = OpnameStatus | "all"

const th = "py-2 pr-4 text-left text-xs font-semibold text-muted-foreground"
const shortDate = (iso: string) => new Date(iso).toLocaleDateString("id-ID", { day: "numeric", month: "short", year: "numeric" })

/** Stok opname: daftar sesi dan pintu masuk ke layar hitung. Admin, online. Lihat frontend.md (tahap 10). */
export function StockOpname() {
  const { online } = useSync()
  const [list, setList] = useState<OpnameSummary[] | null>(null)
  const [filter, setFilter] = useState<Filter>("all")
  const [error, setError] = useState<string | null>(null)
  const [openId, setOpenId] = useState<string | null>(null)
  const [creating, setCreating] = useState(false)

  const load = useCallback(async () => {
    try {
      setList(await api<OpnameSummary[]>("/stock-opnames"))
      setError(null)
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat opname. Coba lagi.")
    }
  }, [])

  useEffect(() => {
    if (online) void load()
  }, [online, load])

  const draft = useMemo(() => list?.find((o) => o.status === "draft") ?? null, [list])
  const shown = useMemo(() => (list ?? []).filter((o) => filter === "all" || o.status === filter), [list, filter])

  async function start() {
    if (draft) return setOpenId(draft.id)
    setCreating(true)
    setError(null)
    try {
      const created = await api<OpnameSummary>("/stock-opnames", { method: "POST", json: {} })
      await load()
      setOpenId(created.id)
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memulai opname. Coba lagi.")
      void load()
    } finally {
      setCreating(false)
    }
  }

  // Sheet yang sedang terbuka tetap tampil saat koneksi putus (ia menampilkan pesan offline sendiri).
  if (!online && !openId) {
    return (
      <div className="mx-auto max-w-md py-16 text-center">
        <CloudOff className="mx-auto mb-3 size-8 text-muted-foreground" aria-hidden />
        <h2 className="text-xl font-bold">Stok opname butuh internet</h2>
        <p className="mt-2 text-muted-foreground">Sambungkan internet, lalu muat ulang halaman ini.</p>
      </div>
    )
  }

  return (
    <div className="mx-auto grid max-w-4xl gap-5">
      <h2 className="sr-only">Stok opname</h2>
      <div className="flex flex-wrap items-center gap-3">
        <div className="max-sm:w-full sm:mr-auto">
          <Chips<Filter>
            label="Filter status opname"
            value={filter}
            onChange={setFilter}
            options={[{ id: "all", label: "Semua" }, { id: "draft", label: "Draf" }, { id: "completed", label: "Selesai" }, { id: "cancelled", label: "Dibatalkan" }]}
          />
        </div>
        <Button className="max-sm:w-full" disabled={creating || list === null} onClick={() => void start()}>
          {draft ? <ClipboardCheck strokeWidth={1.75} /> : <Plus strokeWidth={1.75} />}
          {draft ? `Lanjutkan ${draft.number}` : creating ? "Memulai..." : "Mulai opname"}
        </Button>
      </div>

      {error && (
        <p role="alert" className="flex items-center gap-2 rounded-md bg-accent px-3 py-2 text-sm font-medium text-destructive">
          <CircleAlert className="size-4 shrink-0" aria-hidden /> {error}
        </p>
      )}

      {list === null ? (
        !error && <Skeleton className="h-40" />
      ) : shown.length === 0 ? (
        <Card className="shadow-card">
          <CardContent className="py-8 text-center text-muted-foreground">
            {filter !== "all" ? "Tidak ada opname dengan status ini." : "Belum ada stok opname. Tekan Mulai opname untuk mencocokkan stok fisik dengan sistem."}
          </CardContent>
        </Card>
      ) : (
        <Card className="shadow-card">
          <CardContent className="overflow-x-auto pt-4">
            <table className="w-full text-[15px]">
              <thead>
                <tr>
                  <th className={th}>No. opname</th>
                  <th className={th}>Status</th>
                  <th className={th}>Dibuat</th>
                  <th className={`${th} text-right`}>Dihitung</th>
                  <th className={`${th} text-right`}>Selisih qty</th>
                  <th className={`${th} text-right`}>Selisih nilai</th>
                </tr>
              </thead>
              <tbody>
                {shown.map((o) => (
                  <tr key={o.id} className="cursor-pointer border-t hover:bg-muted/50" onClick={() => setOpenId(o.id)}>
                    <td className="whitespace-nowrap py-2 pr-4">
                      <button type="button" className="font-semibold underline-offset-2 hover:underline" onClick={(e) => { e.stopPropagation(); setOpenId(o.id) }}>
                        {o.number}
                      </button>
                      {o.note && <span className="block text-xs text-muted-foreground">{o.note}</span>}
                    </td>
                    <td className="py-2 pr-4"><OpnameStatusBadge status={o.status} /></td>
                    <td className="whitespace-nowrap py-2 pr-4">{shortDate(o.created_at)}</td>
                    <td className="num whitespace-nowrap py-2 pl-4 text-right">{o.item_count} produk</td>
                    <td className="num whitespace-nowrap py-2 pl-4 text-right">{signed(o.diff_qty)}</td>
                    <td className="num whitespace-nowrap py-2 pl-4 text-right">{formatRupiah(o.diff_value)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </CardContent>
        </Card>
      )}

      {openId && <OpnameSheet id={openId} onClose={() => setOpenId(null)} onChanged={() => void load()} />}
    </div>
  )
}
