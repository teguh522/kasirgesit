import { useCallback, useEffect, useState } from "react"
import { ChevronLeft, ChevronRight, CircleAlert, CloudOff, Download } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { api, apiDownload } from "@/lib/api"
import { ACTION_LABEL, actionLabel, activityQuery, EMPTY_FILTER, exportQuery, pageCount, retentionNote, type ActivityFilter, type ActivityPage } from "@/lib/activity"
import { useAuth } from "@/lib/auth"
import { useSync } from "@/sync/SyncProvider"

const th = "py-2 pr-4 text-left text-xs font-semibold text-muted-foreground"
const selectCls = "h-control w-full min-w-0 rounded-md border border-input bg-card px-3 text-[15px] outline-none"
const roleLabel = (r: string) => (r === "owner" ? "Pemilik" : r === "admin" ? "Admin" : r === "platform" ? "Pengelola platform" : "Kasir")
/** Pelaku tanpa nama: pengelola platform (tahap 23) atau pengguna yang sudah dihapus. */
const actorName = (it: { user_name: string; role: string }) => it.user_name || (it.role === "platform" ? "Pengelola Kasirgesit" : "Pengguna dihapus")
const when = (iso: string) =>
  new Date(iso).toLocaleString("id-ID", { day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" })

interface UserBrief { id: string; name: string }

/** Log aktivitas (hanya owner, online, hanya baca). Lihat frontend.md, tahap 15. */
export function Activity() {
  const { user: me, session } = useAuth()
  const { online } = useSync()
  const [filter, setFilter] = useState<ActivityFilter>(EMPTY_FILTER)
  const [data, setData] = useState<ActivityPage | null>(null)
  const [users, setUsers] = useState<UserBrief[]>([])
  const [error, setError] = useState<string | null>(null)
  const [downloading, setDownloading] = useState(false)
  const isOwner = me?.role === "owner"

  useEffect(() => {
    if (!online || !isOwner) return
    api<UserBrief[]>("/users").then(setUsers, () => {})
  }, [online, isOwner])

  const load = useCallback(async () => {
    try {
      setData(await api<ActivityPage>(`/activity-logs?${activityQuery(filter)}`))
      setError(null)
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat log aktivitas. Coba lagi.")
    }
  }, [filter])

  useEffect(() => {
    if (online && isOwner) void load()
  }, [online, isOwner, load])

  if (!isOwner) return <p className="py-10 text-center text-muted-foreground">Halaman ini hanya untuk pemilik usaha.</p>
  if (!online) {
    return (
      <div className="mx-auto max-w-md py-16 text-center">
        <CloudOff className="mx-auto mb-3 size-8 text-muted-foreground" aria-hidden />
        <h2 className="text-xl font-bold">Anda sedang offline</h2>
        <p className="mt-2 text-muted-foreground">Log aktivitas butuh internet. Sambungkan lalu muat ulang halaman ini.</p>
      </div>
    )
  }

  async function download() {
    setDownloading(true)
    try {
      const { blob, filename } = await apiDownload(`/activity-logs/export?${exportQuery(filter)}`)
      const url = URL.createObjectURL(blob)
      const a = document.createElement("a")
      a.href = url
      a.download = filename
      a.click()
      URL.revokeObjectURL(url)
      setError(null)
      await load() // unduhan tercatat di log; segarkan daftar
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal mengunduh log. Coba lagi.")
    }
    setDownloading(false)
  }

  const set = (patch: Partial<ActivityFilter>) => setFilter({ ...filter, ...patch, page: 1 })
  const storeName = (id: number) => (id === 0 ? "Seluruh usaha" : (session?.stores.find((s) => s.id === id)?.name ?? `Toko ${id}`))
  const pages = data ? pageCount(data) : 1
  const filtered = filter.action || filter.userId || filter.storeId || filter.from || filter.to

  return (
    <div className="mx-auto grid max-w-5xl gap-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="text-xl font-bold">Log aktivitas</h2>
          {data && <p className="mt-1 max-w-xl text-sm text-muted-foreground">{retentionNote(data.retention_days)}</p>}
        </div>
        <Button variant="secondary" disabled={downloading} onClick={() => void download()}>
          <Download aria-hidden />
          {downloading ? "Menyiapkan..." : "Unduh CSV"}
        </Button>
      </div>
      <Card className="shadow-card">
        <CardContent className="grid gap-3 pt-4 sm:grid-cols-2 lg:grid-cols-5">
          <div className="grid gap-1.5">
            <Label htmlFor="a-action">Tindakan</Label>
            <select id="a-action" className={selectCls} value={filter.action} onChange={(e) => set({ action: e.target.value })}>
              <option value="">Semua tindakan</option>
              {Object.entries(ACTION_LABEL).map(([k, v]) => (
                <option key={k} value={k}>{v}</option>
              ))}
            </select>
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="a-user">Pengguna</Label>
            <select id="a-user" className={selectCls} value={filter.userId} onChange={(e) => set({ userId: e.target.value })}>
              <option value="">Semua pengguna</option>
              {users.map((u) => (
                <option key={u.id} value={u.id}>{u.name}</option>
              ))}
            </select>
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="a-store">Toko</Label>
            <select id="a-store" className={selectCls} value={filter.storeId} onChange={(e) => set({ storeId: e.target.value })}>
              <option value="">Semua toko</option>
              <option value="0">Seluruh usaha</option>
              {session?.stores.map((s) => (
                <option key={s.id} value={String(s.id)}>{s.name}</option>
              ))}
            </select>
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="a-from">Dari tanggal</Label>
            <Input id="a-from" type="date" value={filter.from} max={filter.to || undefined} onChange={(e) => set({ from: e.target.value })} />
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="a-to">Sampai tanggal</Label>
            <Input id="a-to" type="date" value={filter.to} min={filter.from || undefined} onChange={(e) => set({ to: e.target.value })} />
          </div>
          {filtered && (
            <div className="sm:col-span-2 lg:col-span-5">
              <Button variant="secondary" onClick={() => setFilter(EMPTY_FILTER)}>Hapus filter</Button>
            </div>
          )}
        </CardContent>
      </Card>

      {error && (
        <div role="alert" className="flex gap-2 rounded-md bg-accent p-3 text-sm font-medium text-destructive">
          <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
          <span>{error}</span>
        </div>
      )}

      {data === null ? (
        !error && <Skeleton className="h-40" />
      ) : data.items.length === 0 ? (
        <Card className="shadow-card">
          <CardContent className="py-8 text-center text-muted-foreground">
            {filtered ? "Tidak ada catatan yang cocok. Ubah filter Anda." : "Belum ada aktivitas tercatat."}
          </CardContent>
        </Card>
      ) : (
        <Card className="shadow-card">
          <CardContent className="pt-4">
            <table className="hidden w-full text-[15px] md:table">
              <thead>
                <tr>
                  <th className={th}>Waktu</th>
                  <th className={th}>Pengguna</th>
                  <th className={th}>Tindakan</th>
                  <th className={th}>Keterangan</th>
                </tr>
              </thead>
              <tbody>
                {data.items.map((it) => (
                  <tr key={it.id} className="border-t align-top">
                    <td className="whitespace-nowrap py-2 pr-4 text-muted-foreground">{when(it.created_at)}</td>
                    <td className="py-2 pr-4">
                      <span className="font-semibold">{actorName(it)}</span>
                      <span className="block text-xs text-muted-foreground">{roleLabel(it.role)} · {storeName(it.store_id)}</span>
                    </td>
                    <td className="whitespace-nowrap py-2 pr-4 font-semibold">{actionLabel(it.action)}</td>
                    <td className="py-2">{it.summary}</td>
                  </tr>
                ))}
              </tbody>
            </table>
            <ul className="grid gap-3 md:hidden">
              {data.items.map((it) => (
                <li key={it.id} className="rounded-md border p-3">
                  <div className="flex flex-wrap items-baseline justify-between gap-x-3">
                    <span className="font-semibold">{actionLabel(it.action)}</span>
                    <span className="text-xs text-muted-foreground">{when(it.created_at)}</span>
                  </div>
                  <p className="mt-1 text-[15px]">{it.summary}</p>
                  <p className="mt-1 text-xs text-muted-foreground">
                    {actorName(it)} ({roleLabel(it.role)}) · {storeName(it.store_id)}
                  </p>
                </li>
              ))}
            </ul>
          </CardContent>
        </Card>
      )}

      {data && data.total > data.per_page && (
        <div className="flex items-center justify-between gap-3">
          <Button variant="secondary" disabled={filter.page <= 1} onClick={() => setFilter({ ...filter, page: filter.page - 1 })}>
            <ChevronLeft aria-hidden /> Sebelumnya
          </Button>
          <span className="text-sm text-muted-foreground">Halaman {data.page} dari {pages} ({data.total} catatan)</span>
          <Button variant="secondary" disabled={filter.page >= pages} onClick={() => setFilter({ ...filter, page: filter.page + 1 })}>
            Berikutnya <ChevronRight aria-hidden />
          </Button>
        </div>
      )}
    </div>
  )
}
