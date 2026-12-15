import { useMemo, useState } from "react"
import { useLiveQuery } from "dexie-react-hooks"
import { PackagePlus, PackageX, Pencil, Plus, Search, Trash2, Upload } from "lucide-react"
import { toast } from "sonner"

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { ImportDialog } from "@/components/pos/ImportDialog"
import { ProductForm } from "@/components/pos/ProductForm"
import { RestockDialog } from "@/components/pos/RestockDialog"
import { MyWriteoffs } from "@/components/pos/MyWriteoffs"
import { StockBadge } from "@/components/pos/StatusBadge"
import { WriteoffReportForm } from "@/components/pos/WriteoffReportForm"
import { api } from "@/lib/api"
import { useAuth } from "@/lib/auth"
import { formatRupiah, initials } from "@/lib/format"
import { FEATURE } from "@/lib/features"
import { cn } from "@/lib/utils"
import { db, type Product } from "@/db/db"
import { useSync } from "@/sync/SyncProvider"

function Thumb({ name }: { name: string }) {
  return (
    <div className="grid size-10 shrink-0 place-items-center rounded-sm bg-muted text-xs font-bold text-muted-foreground" aria-hidden>
      {initials(name)}
    </div>
  )
}

export function Products() {
  const { isAdmin: admin, has } = useAuth()
  const { online, syncNow } = useSync()
  const isAdmin = admin
  const canEdit = isAdmin && online

  const products = useLiveQuery(() => db.products.orderBy("name").toArray(), [])
  const [query, setQuery] = useState("")
  const [category, setCategory] = useState("")
  const [editing, setEditing] = useState<Product | null | undefined>(undefined) // undefined = tertutup, null = baru
  const [restocking, setRestocking] = useState<Product | null>(null)
  const [importing, setImporting] = useState(false)
  const [reporting, setReporting] = useState(false)
  const [deleting, setDeleting] = useState<Product | null>(null)
  const [deleteBusy, setDeleteBusy] = useState(false)

  const categories = useMemo(
    () => [...new Set((products ?? []).map((p) => p.category).filter(Boolean))].sort((a, b) => a.localeCompare(b, "id")),
    [products],
  )

  const shown = useMemo(() => {
    const q = query.trim().toLowerCase()
    return (products ?? []).filter(
      (p) => (!category || p.category === category) && (!q || p.name.toLowerCase().includes(q) || p.barcode.includes(q)),
    )
  }, [products, query, category])

  async function confirmDelete() {
    if (!deleting) return
    setDeleteBusy(true)
    try {
      await api(`/products/${deleting.id}`, { method: "DELETE" })
      await db.products.delete(deleting.id)
      toast.success(`${deleting.name} dihapus.`)
      setDeleting(null)
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Gagal menghapus produk. Coba lagi.")
    } finally {
      setDeleteBusy(false)
    }
  }

  const rowActions = (p: Product) =>
    isAdmin && (
      <div className="flex justify-end gap-1">
        {has(FEATURE.restock) && (
          <Button variant="ghost" size="icon" aria-label={`Barang masuk ${p.name}`} title="Barang masuk" disabled={!canEdit} onClick={() => setRestocking(p)}>
            <PackagePlus strokeWidth={1.75} />
          </Button>
        )}
        <Button variant="ghost" size="icon" aria-label={`Ubah ${p.name}`} disabled={!canEdit} onClick={() => setEditing(p)}>
          <Pencil strokeWidth={1.75} />
        </Button>
        <Button variant="ghost" size="icon" aria-label={`Hapus ${p.name}`} disabled={!canEdit} onClick={() => setDeleting(p)}>
          <Trash2 strokeWidth={1.75} />
        </Button>
      </div>
    )

  return (
    <div className="mx-auto max-w-6xl">
      <div className="mb-4 flex flex-wrap items-center gap-3">
        <h2 className="mr-auto text-2xl font-bold">Produk</h2>
        <div className="relative w-full sm:w-72">
          <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
          <Input
            aria-label="Cari produk"
            placeholder="Cari nama atau barcode"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            className="pl-9"
          />
        </div>
        {has(FEATURE.writeoff) && (
          <Button variant="secondary" className="max-sm:w-full" onClick={() => setReporting(true)}>
            <PackageX strokeWidth={1.75} /> Lapor rusak/kedaluwarsa
          </Button>
        )}
        {isAdmin && has(FEATURE.import) && (
          <Button variant="secondary" onClick={() => setImporting(true)} disabled={!canEdit}>
            <Upload strokeWidth={1.75} /> Impor CSV
          </Button>
        )}
        {isAdmin && (
          <Button onClick={() => setEditing(null)} disabled={!canEdit}>
            <Plus strokeWidth={1.75} /> Tambah produk
          </Button>
        )}
      </div>

      {isAdmin && !online && (
        <p role="status" className="mb-4 rounded-md bg-warning-soft p-3 text-sm font-medium text-warning">
          Tidak ada internet. Produk tetap bisa dilihat, tetapi tambah, ubah, hapus, barang masuk, dan impor perlu internet.
        </p>
      )}

      {categories.length > 0 && (
        <div className="mb-4 flex gap-2 overflow-x-auto pb-1" role="group" aria-label="Filter kategori">
          {["", ...categories].map((c) => (
            <button
              key={c || "semua"}
              type="button"
              aria-pressed={category === c}
              onClick={() => setCategory(c)}
              className={cn(
                "h-10 shrink-0 rounded-full border px-4 text-sm font-semibold transition-colors duration-150",
                category === c
                  ? "border-primary-text bg-accent text-accent-foreground"
                  : "border-input bg-card text-foreground hover:bg-muted",
              )}
            >
              {c || "Semua"}
            </button>
          ))}
        </div>
      )}

      {products === undefined ? (
        <div className="grid gap-2">
          {[0, 1, 2, 3].map((i) => (
            <Skeleton key={i} className="h-16 w-full" />
          ))}
        </div>
      ) : shown.length === 0 ? (
        <div className="rounded-lg border bg-card p-10 text-center shadow-card">
          <p className="font-semibold">{products.length === 0 ? "Belum ada produk" : "Produk tidak ditemukan"}</p>
          <p className="mt-1 text-muted-foreground">
            {products.length === 0
              ? online
                ? isAdmin
                  ? "Tambahkan produk pertama Anda."
                  : "Minta admin menambahkan produk, lalu sinkronkan."
                : "Sambungkan internet untuk mengunduh produk."
              : "Coba kata kunci atau kategori lain."}
          </p>
          {products.length === 0 && online && (
            <Button variant="secondary" className="mt-4" onClick={() => void syncNow()}>
              Sinkronkan sekarang
            </Button>
          )}
        </div>
      ) : (
        <>
          {/* Tablet/desktop: tabel */}
          <div className="hidden overflow-hidden rounded-lg border bg-card shadow-card md:block">
            <Table>
              <TableHeader className="bg-muted">
                <TableRow>
                  <TableHead className="text-[13px] font-semibold">Produk</TableHead>
                  <TableHead className="text-[13px] font-semibold">Kategori</TableHead>
                  <TableHead className="text-right text-[13px] font-semibold">Harga jual</TableHead>
                  <TableHead className="text-[13px] font-semibold">Stok</TableHead>
                  {isAdmin && <TableHead className="w-36" />}
                </TableRow>
              </TableHeader>
              <TableBody>
                {shown.map((p) => (
                  <TableRow key={p.id}>
                    <TableCell>
                      <div className="flex items-center gap-3">
                        <Thumb name={p.name} />
                        <div className="min-w-0">
                          <div className="truncate font-semibold">{p.name}</div>
                          <div className="text-xs font-medium text-muted-foreground num">{p.barcode}</div>
                        </div>
                      </div>
                    </TableCell>
                    <TableCell className="text-muted-foreground">{p.category || "-"}</TableCell>
                    <TableCell className="text-right font-semibold num">{formatRupiah(p.sell_price)}</TableCell>
                    <TableCell>
                      <StockBadge product={p} />
                    </TableCell>
                    {isAdmin && <TableCell>{rowActions(p)}</TableCell>}
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>

          {/* HP: daftar kartu */}
          <ul className="grid gap-2 md:hidden">
            {shown.map((p) => (
              <li key={p.id} className="flex items-center gap-3 rounded-lg border bg-card p-3 shadow-card">
                <Thumb name={p.name} />
                <div className="min-w-0 flex-1">
                  <div className="truncate font-semibold">{p.name}</div>
                  <div className="text-xs font-medium text-muted-foreground">
                    {p.category || "Tanpa kategori"} · <span className="num">{p.barcode}</span>
                  </div>
                  <div className="mt-1 flex items-center gap-2">
                    <span className="font-bold num">{formatRupiah(p.sell_price)}</span>
                    <StockBadge product={p} />
                  </div>
                </div>
                {rowActions(p)}
              </li>
            ))}
          </ul>
        </>
      )}

      {editing !== undefined && (
        <ProductForm
          product={editing}
          categories={categories}
          onClose={() => setEditing(undefined)}
          onSaved={(p) => {
            toast.success(`${p.name} disimpan.`)
            setEditing(undefined)
          }}
        />
      )}

      {restocking && (
        <RestockDialog
          product={restocking}
          onClose={() => setRestocking(null)}
          onDone={() => {
            setRestocking(null)
            void syncNow()
          }}
        />
      )}
      {has(FEATURE.writeoff) && <MyWriteoffs />}
      {reporting && <WriteoffReportForm mode="report" onClose={() => setReporting(false)} onDone={() => setReporting(false)} />}
      {importing && <ImportDialog products={products ?? []} onClose={() => setImporting(false)} onImported={() => void syncNow()} />}

      <AlertDialog open={!!deleting} onOpenChange={(o) => !o && !deleteBusy && setDeleting(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Hapus produk?</AlertDialogTitle>
            <AlertDialogDescription>
              {deleting?.name} tidak akan muncul lagi di kasir. Riwayat penjualan tetap tersimpan.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={deleteBusy}>Batal</AlertDialogCancel>
            <Button variant="destructive" onClick={() => void confirmDelete()} disabled={deleteBusy}>
              <Trash2 strokeWidth={1.75} /> {deleteBusy ? "Menghapus..." : "Hapus produk"}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
