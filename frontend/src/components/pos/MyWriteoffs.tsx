import { useState } from "react"
import { useLiveQuery } from "dexie-react-hooks"
import { CircleAlert, CircleCheck, Clock, Trash2 } from "lucide-react"

import { ConfirmDialog } from "@/components/pos/ConfirmDialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { db, type QueuedWriteoff } from "@/db/db"
import { formatDateTime } from "@/lib/format"
import { REASON_LABEL, SYNC_LABEL } from "@/lib/writeoff"

function SyncBadge({ status }: { status: QueuedWriteoff["sync_status"] }) {
  if (status === "synced") return <Badge variant="success"><CircleCheck /> {SYNC_LABEL.synced}</Badge>
  if (status === "failed") return <Badge variant="danger"><CircleAlert /> {SYNC_LABEL.failed}</Badge>
  return <Badge variant="warning"><Clock /> {SYNC_LABEL.pending}</Badge>
}

/** Laporan barang rusak dari perangkat ini (antrean lokal). Keputusan admin hanya terlihat di halaman admin. */
export function MyWriteoffs() {
  const rows = useLiveQuery(() => db.writeoffQueue.orderBy("created_at").reverse().limit(30).toArray(), [])
  const [removing, setRemoving] = useState<QueuedWriteoff | null>(null)
  if (!rows || rows.length === 0) return null
  return (
    <section aria-label="Laporan barang rusak dari perangkat ini" className="mt-6 rounded-lg border bg-card p-4 shadow-card">
      <h3 className="mb-2 text-base font-bold">Laporan barang rusak dari perangkat ini</h3>
      <ul className="grid gap-2">
        {rows.map((q) => (
          <li key={q.id} className="flex flex-wrap items-start justify-between gap-2 border-t pt-2 first:border-t-0 first:pt-0">
            <span className="min-w-0">
              <span className="font-medium">{q.name}</span>
              <span className="block text-sm text-muted-foreground">
                {q.qty} {q.unit} · {REASON_LABEL[q.reason]} · {formatDateTime(q.reported_at)}{q.number ? ` · ${q.number}` : ""}
              </span>
              {q.sync_status === "failed" && q.sync_error && <span className="block text-sm font-medium text-destructive">{q.sync_error}</span>}
            </span>
            <span className="flex items-center gap-2">
              <SyncBadge status={q.sync_status} />
              {q.sync_status !== "pending" && (
                <Button variant="destructive" size="icon-sm" aria-label={`Hapus laporan ${q.name} dari daftar`} onClick={() => setRemoving(q)}>
                  <Trash2 strokeWidth={1.75} />
                </Button>
              )}
            </span>
          </li>
        ))}
      </ul>
      <ConfirmDialog
        open={removing !== null}
        title="Hapus dari daftar ini?"
        description="Laporan hanya dihapus dari daftar di perangkat ini. Laporan yang sudah diterima admin tidak ikut terhapus."
        confirmLabel="Hapus dari daftar"
        icon={<Trash2 strokeWidth={1.75} />}
        onConfirm={() => {
          if (removing) void db.writeoffQueue.delete(removing.id)
          setRemoving(null)
        }}
        onCancel={() => setRemoving(null)}
      />
    </section>
  )
}
