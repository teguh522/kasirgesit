import { useCallback, useEffect, useState } from "react"
import { CircleAlert, CircleCheck, CircleSlash, CloudOff, PackageMinus, Plus, Search } from "lucide-react"

import { Chips } from "@/components/pos/Chips"
import { PurchaseOrderForm } from "@/components/pos/PurchaseOrderForm"
import { POStatusBadge, PurchaseOrderSheet } from "@/components/pos/PurchaseOrderSheet"
import { SupplierForm } from "@/components/pos/SupplierForm"
import { SupplierReturnForm } from "@/components/pos/SupplierReturnForm"
import { SupplierReturnSheet } from "@/components/pos/SupplierReturnSheet"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { api } from "@/lib/api"
import { formatRupiah } from "@/lib/format"
import { PO_STATUS_LABEL, type PODetail, type POStatus, type POSummary, type Supplier } from "@/lib/purchasing"
import { RESOLUTION_LABEL, type SupplierReturnSummary } from "@/lib/supplierReturn"
import { useSync } from "@/sync/SyncProvider"

type Tab = "orders" | "returns" | "suppliers"
type StatusFilter = POStatus | "all"

const th = "py-2 pr-4 text-left text-xs font-semibold text-muted-foreground"
const shortDate = (iso: string) => new Date(iso).toLocaleDateString("id-ID", { day: "numeric", month: "short", year: "numeric" })
const planDate = (v: string) => new Date(`${v}T00:00:00`).toLocaleDateString("id-ID", { day: "numeric", month: "short", year: "numeric" })

/** Pembelian: supplier, pesanan pembelian (PO), dan retur ke supplier. Admin, online. Lihat frontend.md (tahap 8). */
export function Purchasing() {
  const { online } = useSync()
  const [tab, setTab] = useState<Tab>("orders")
  const [suppliers, setSuppliers] = useState<Supplier[] | null>(null)
  const [orders, setOrders] = useState<POSummary[] | null>(null)
  const [returns, setReturns] = useState<SupplierReturnSummary[] | null>(null)
  const [status, setStatus] = useState<StatusFilter>("all")
  const [query, setQuery] = useState("")
  const [error, setError] = useState<string | null>(null)

  const [openId, setOpenId] = useState<string | null>(null)
  const [form, setForm] = useState<{ po: PODetail | null } | null>(null)
  const [returnOpen, setReturnOpen] = useState<string | null>(null)
  const [returnForm, setReturnForm] = useState(false)
  const [supplierForm, setSupplierForm] = useState<{ supplier: Supplier | null } | null>(null)

  const loadSuppliers = useCallback(async () => {
    try {
      setSuppliers(await api<Supplier[]>("/suppliers"))
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat supplier. Coba lagi.")
    }
  }, [])

  const loadOrders = useCallback(async () => {
    try {
      const qs = new URLSearchParams()
      if (status !== "all") qs.set("status", status)
      if (tab === "orders" && query.trim()) qs.set("q", query.trim())
      setOrders(await api<POSummary[]>(`/purchase-orders?${qs}`))
      setError(null)
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat PO. Coba lagi.")
    }
  }, [status, query, tab])

  const loadReturns = useCallback(async () => {
    try {
      const qs = new URLSearchParams()
      if (query.trim()) qs.set("q", query.trim())
      setReturns(await api<SupplierReturnSummary[]>(`/supplier-returns?${qs}`))
      setError(null)
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat retur. Coba lagi.")
    }
  }, [query])

  useEffect(() => {
    if (online) void loadSuppliers()
  }, [online, loadSuppliers])
  useEffect(() => {
    if (!online || tab !== "orders") return
    const t = setTimeout(() => void loadOrders(), query ? 300 : 0)
    return () => clearTimeout(t)
  }, [online, tab, loadOrders, query])

  useEffect(() => {
    if (!online || tab !== "returns") return
    const t = setTimeout(() => void loadReturns(), query ? 300 : 0)
    return () => clearTimeout(t)
  }, [online, tab, loadReturns, query])

  if (!online) {
    return (
      <div className="mx-auto max-w-md py-16 text-center">
        <CloudOff className="mx-auto mb-3 size-8 text-muted-foreground" aria-hidden />
        <h2 className="text-xl font-bold">Pembelian butuh internet</h2>
        <p className="mt-2 text-muted-foreground">Sambungkan internet, lalu muat ulang halaman ini.</p>
      </div>
    )
  }

  const shownSuppliers = (suppliers ?? []).filter((s) => !query.trim() || s.name.toLowerCase().includes(query.trim().toLowerCase()))

  return (
    <div className="mx-auto grid max-w-4xl gap-5">
      <h2 className="sr-only">Pembelian</h2>
      <div className="flex flex-wrap items-center gap-3">
        <div className="max-sm:w-full sm:mr-auto">
          <Chips<Tab>
            label="Jenis data pembelian"
            value={tab}
            onChange={(t) => {
              setTab(t)
              setQuery("")
              setError(null)
            }}
            options={[{ id: "orders", label: "Pesanan" }, { id: "returns", label: "Retur" }, { id: "suppliers", label: "Supplier" }]}
          />
        </div>
        {tab === "orders" ? (
          <Button className="max-sm:w-full" onClick={() => setForm({ po: null })}>
            <Plus strokeWidth={1.75} /> Buat PO
          </Button>
        ) : tab === "returns" ? (
          <Button className="max-sm:w-full" onClick={() => setReturnForm(true)}>
            <PackageMinus strokeWidth={1.75} /> Retur ke supplier
          </Button>
        ) : (
          <Button className="max-sm:w-full" onClick={() => setSupplierForm({ supplier: null })}>
            <Plus strokeWidth={1.75} /> Tambah supplier
          </Button>
        )}
      </div>

      <div className="flex flex-wrap items-center gap-3">
        {tab === "orders" && (
          <Chips<StatusFilter>
            label="Filter status PO"
            value={status}
            onChange={setStatus}
            options={[{ id: "all", label: "Semua" }, ...(Object.keys(PO_STATUS_LABEL) as POStatus[]).map((s) => ({ id: s, label: PO_STATUS_LABEL[s] }))]}
          />
        )}
        <div className="relative w-full sm:ml-auto sm:max-w-xs">
          <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
          <Input
            aria-label={tab === "orders" ? "Cari nomor PO atau supplier" : tab === "returns" ? "Cari nomor retur atau referensi" : "Cari supplier"}
            placeholder={tab === "orders" ? "Cari nomor PO atau supplier" : tab === "returns" ? "Cari nomor retur atau referensi" : "Cari nama supplier"}
            className="h-control pl-9"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
        </div>
      </div>

      {error && (
        <p role="alert" className="flex items-center gap-2 rounded-md bg-accent px-3 py-2 text-sm font-medium text-destructive">
          <CircleAlert className="size-4 shrink-0" aria-hidden /> {error}
        </p>
      )}

      {tab === "orders" ? (
        orders === null ? (
          !error && <Skeleton className="h-40" />
        ) : orders.length === 0 ? (
          <Card className="shadow-card">
            <CardContent className="py-8 text-center text-muted-foreground">
              {status !== "all" || query.trim() ? "Tidak ada PO yang cocok. Ubah filter atau kata kunci Anda." : "Belum ada pesanan pembelian. Tekan Buat PO untuk memesan barang ke supplier."}
            </CardContent>
          </Card>
        ) : (
          <Card className="shadow-card">
            <CardContent className="overflow-x-auto pt-4">
              <table className="w-full text-[15px]">
                <thead>
                  <tr>
                    <th className={th}>No. PO</th>
                    <th className={th}>Supplier</th>
                    <th className={th}>Status</th>
                    <th className={th}>Dibuat</th>
                    <th className={th}>Perkiraan tiba</th>
                    <th className={`${th} text-right`}>Diterima</th>
                    <th className={`${th} text-right`}>Total</th>
                  </tr>
                </thead>
                <tbody>
                  {orders.map((o) => (
                    <tr key={o.id} className="cursor-pointer border-t hover:bg-muted/50" onClick={() => setOpenId(o.id)}>
                      <td className="whitespace-nowrap py-2 pr-4">
                        <button type="button" className="font-semibold underline-offset-2 hover:underline" onClick={(e) => { e.stopPropagation(); setOpenId(o.id) }}>
                          {o.number}
                        </button>
                      </td>
                      <td className="min-w-32 py-2 pr-4">{o.supplier_name || "Tidak dikenal"}</td>
                      <td className="py-2 pr-4"><POStatusBadge status={o.status} /></td>
                      <td className="whitespace-nowrap py-2 pr-4">{shortDate(o.created_at)}</td>
                      <td className="whitespace-nowrap py-2 pr-4">{o.expected_date ? planDate(o.expected_date) : "-"}</td>
                      <td className="num whitespace-nowrap py-2 pl-4 text-right">{o.qty_received}/{o.qty_ordered}</td>
                      <td className="num whitespace-nowrap py-2 pl-4 text-right">{formatRupiah(o.total)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </CardContent>
          </Card>
        )
      ) : tab === "returns" ? (
        returns === null ? (
          !error && <Skeleton className="h-40" />
        ) : returns.length === 0 ? (
          <Card className="shadow-card">
            <CardContent className="py-8 text-center text-muted-foreground">
              {query.trim() ? "Tidak ada retur yang cocok. Ubah kata kunci Anda." : "Belum ada retur ke supplier. Tekan Retur ke supplier untuk mencatat barang yang dikembalikan."}
            </CardContent>
          </Card>
        ) : (
          <Card className="shadow-card">
            <CardContent className="overflow-x-auto pt-4">
              <table className="w-full text-[15px]">
                <thead>
                  <tr>
                    <th className={th}>No. retur</th>
                    <th className={th}>Supplier</th>
                    <th className={th}>Penyelesaian</th>
                    <th className={th}>Dibuat</th>
                    <th className={`${th} text-right`}>Jumlah</th>
                    <th className={`${th} text-right`}>Nilai</th>
                  </tr>
                </thead>
                <tbody>
                  {returns.map((r) => (
                    <tr key={r.id} className="cursor-pointer border-t hover:bg-muted/50" onClick={() => setReturnOpen(r.id)}>
                      <td className="whitespace-nowrap py-2 pr-4">
                        <button type="button" className="font-semibold underline-offset-2 hover:underline" onClick={(e) => { e.stopPropagation(); setReturnOpen(r.id) }}>
                          {r.number}
                        </button>
                      </td>
                      <td className="min-w-32 py-2 pr-4">{r.supplier_name || "Tidak dikenal"}</td>
                      <td className="whitespace-nowrap py-2 pr-4">{RESOLUTION_LABEL[r.resolution]}</td>
                      <td className="whitespace-nowrap py-2 pr-4">{shortDate(r.created_at)}</td>
                      <td className="num whitespace-nowrap py-2 pl-4 text-right">{r.qty}</td>
                      <td className="num whitespace-nowrap py-2 pl-4 text-right">{formatRupiah(r.total)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </CardContent>
          </Card>
        )
      ) : suppliers === null ? (
        !error && <Skeleton className="h-40" />
      ) : shownSuppliers.length === 0 ? (
        <Card className="shadow-card">
          <CardContent className="py-8 text-center text-muted-foreground">
            {query.trim() ? "Supplier tidak ditemukan. Ubah kata kunci Anda." : "Belum ada supplier. Tekan Tambah supplier untuk mulai."}
          </CardContent>
        </Card>
      ) : (
        <Card className="shadow-card">
          <CardContent className="overflow-x-auto pt-4">
            <table className="w-full text-[15px]">
              <thead>
                <tr>
                  <th className={th}>Nama</th>
                  <th className={th}>Telepon</th>
                  <th className={th}>Alamat</th>
                  <th className={th}>Status</th>
                </tr>
              </thead>
              <tbody>
                {shownSuppliers.map((s) => (
                  <tr key={s.id} className="cursor-pointer border-t hover:bg-muted/50" onClick={() => setSupplierForm({ supplier: s })}>
                    <td className="min-w-32 py-2 pr-4">
                      <button type="button" className="font-semibold underline-offset-2 hover:underline" onClick={(e) => { e.stopPropagation(); setSupplierForm({ supplier: s }) }}>
                        {s.name}
                      </button>
                    </td>
                    <td className="whitespace-nowrap py-2 pr-4">{s.phone || "-"}</td>
                    <td className="min-w-40 py-2 pr-4">{s.address || "-"}</td>
                    <td className="py-2 pr-4">
                      {s.active ? <Badge variant="success"><CircleCheck /> Aktif</Badge> : <Badge variant="warning"><CircleSlash /> Nonaktif</Badge>}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </CardContent>
        </Card>
      )}

      {openId && !form && (
        <PurchaseOrderSheet
          id={openId}
          suppliers={suppliers ?? []}
          onClose={() => setOpenId(null)}
          onChanged={() => void loadOrders()}
          onEdit={(po) => {
            setOpenId(null)
            setForm({ po })
          }}
        />
      )}
      {form && (
        <PurchaseOrderForm
          po={form.po}
          suppliers={suppliers ?? []}
          onClose={() => setForm(null)}
          onSaved={(saved) => {
            setForm(null)
            void loadOrders()
            setOpenId(saved.id)
          }}
          onGoSuppliers={() => {
            setForm(null)
            setTab("suppliers")
            setSupplierForm({ supplier: null })
          }}
        />
      )}
      {returnOpen && <SupplierReturnSheet id={returnOpen} onClose={() => setReturnOpen(null)} />}
      {returnForm && (
        <SupplierReturnForm
          suppliers={suppliers ?? []}
          onClose={() => setReturnForm(false)}
          onSaved={(saved) => {
            setReturnForm(false)
            void loadReturns()
            setReturnOpen(saved.id)
          }}
          onGoSuppliers={() => {
            setReturnForm(false)
            setTab("suppliers")
            setSupplierForm({ supplier: null })
          }}
        />
      )}
      {supplierForm && (
        <SupplierForm
          supplier={supplierForm.supplier}
          onClose={() => setSupplierForm(null)}
          onSaved={() => {
            setSupplierForm(null)
            void loadSuppliers()
            void loadOrders()
          }}
        />
      )}
    </div>
  )
}
