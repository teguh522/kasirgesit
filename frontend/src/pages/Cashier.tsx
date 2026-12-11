import { useCallback, useEffect, useMemo, useRef, useState, type KeyboardEvent } from "react"
import { useLiveQuery } from "dexie-react-hooks"
import { Search, ShoppingBag, Trash2 } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Sheet, SheetContent, SheetDescription, SheetTitle } from "@/components/ui/sheet"
import { Skeleton } from "@/components/ui/skeleton"
import { CartPanel } from "@/components/pos/CartPanel"
import { ConfirmDialog } from "@/components/pos/ConfirmDialog"
import { HistorySheet } from "@/components/pos/HistorySheet"
import { HeldOrdersSheet } from "@/components/pos/HeldOrdersSheet"
import { PaymentDialog } from "@/components/pos/PaymentDialog"
import { ProductCard } from "@/components/pos/ProductCard"
import { Receipt } from "@/components/pos/Receipt"
import { db, type HeldOrder, type PaymentMethod, type Product, type Sale } from "@/db/db"
import { holdOrder, loadActiveCart, saveActiveCart, saveSale } from "@/db/sales"
import { queueReprint } from "@/sync/activity"
import { getOpenShift } from "@/db/shifts"
import { CloseShiftDialog, OpenShiftCard, ShiftBar } from "@/components/pos/ShiftControls"
import { useShortcuts } from "@/hooks/useShortcuts"
import { addToCart, calcTotals, itemCount, setQty, type CartLine } from "@/lib/cart"
import { useAuth } from "@/lib/auth"
import { formatRupiah } from "@/lib/format"
import { getPaper } from "@/lib/settings"
import { cn } from "@/lib/utils"
import { readStoreProfile, useSync } from "@/sync/SyncProvider"

export function Cashier() {
  const { user } = useAuth()
  const { syncNow } = useSync()
  const products = useLiveQuery(() => db.products.orderBy("name").toArray(), [])
  // undefined = masih dimuat; null = tidak ada shift terbuka.
  const shift = useLiveQuery(async () => (await getOpenShift()) ?? null, [])
  const [closingShift, setClosingShift] = useState(false)
  const held = useLiveQuery(() => db.heldOrders.orderBy("held_at").toArray(), [], [] as HeldOrder[])
  const store = useLiveQuery(readStoreProfile, [], undefined)

  const [lines, setLines] = useState<CartLine[]>([])
  const [discount, setDiscount] = useState(0)
  const [query, setQuery] = useState("")
  const [category, setCategory] = useState("")
  const [payTotal, setPayTotal] = useState<number | null>(null)
  const [cartOpen, setCartOpen] = useState(false)
  const [heldOpen, setHeldOpen] = useState(false)
  const [confirmClear, setConfirmClear] = useState(false)
  const [deleteHeld, setDeleteHeld] = useState<HeldOrder | null>(null)
  const [printing, setPrinting] = useState<{ sale: Sale; key: number; copy?: boolean } | null>(null)
  const [historyOpen, setHistoryOpen] = useState(false)
  const searchRef = useRef<HTMLInputElement>(null)
  const [autoFocus] = useState(() => window.matchMedia("(pointer: fine)").matches)

  const active = useMemo(() => (products ?? []).filter((p) => p.active), [products])
  const categories = useMemo(
    () => [...new Set(active.map((p) => p.category).filter(Boolean))].sort((a, b) => a.localeCompare(b, "id")),
    [active],
  )
  const shown = useMemo(() => {
    const q = query.trim().toLowerCase()
    return active.filter(
      (p) => (!category || p.category === category) && (!q || p.name.toLowerCase().includes(q) || p.barcode.includes(q)),
    )
  }, [active, query, category])
  const inCart = useMemo(() => new Map(lines.map((l) => [l.product_id, l.qty])), [lines])
  const totals = calcTotals(lines, discount)
  const count = itemCount(lines)

  const addProduct = useCallback((p: Product) => {
    setLines((cur) => {
      const next = (cur.find((l) => l.product_id === p.id)?.qty ?? 0) + 1
      // Peringatan sekali saat jumlah melewati stok tercatat. Penjualan tidak diblokir.
      if (next === Math.max(p.stock, 0) + 1) {
        queueMicrotask(() => toast.warning(`Stok ${p.name} tercatat ${Math.max(p.stock, 0)}. Transaksi tetap dilanjutkan.`))
      }
      return addToCart(cur, p)
    })
  }, [])

  function onSearchKey(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key !== "Enter") return
    const q = query.trim()
    if (!q) return
    const exact = active.find((p) => p.barcode === q)
    const target = exact ?? (shown.length === 1 ? shown[0] : undefined)
    if (target) {
      addProduct(target)
      setQuery("")
    } else if (shown.length === 0) {
      toast.error(`Produk dengan kode "${q}" tidak ditemukan. Periksa kodenya atau cari dengan nama.`)
    }
  }

  // Pulihkan keranjang yang tersimpan (mati lampu/muat ulang) sekali, setelah produk siap; lalu simpan tiap perubahan.
  const [restored, setRestored] = useState(false)
  useEffect(() => {
    if (restored || products === undefined) return
    let cancelled = false
    void loadActiveCart().then((saved) => {
      if (cancelled) return
      if (saved) {
        const byId = new Map(active.map((p) => [p.id, p]))
        const back: CartLine[] = []
        const dropped: string[] = []
        for (const it of saved.lines) {
          const p = byId.get(it.product_id)
          if (!p) dropped.push(it.name)
          else back.push({ ...it, name: p.name, barcode: p.barcode, unit_price: p.sell_price, cost_price: p.cost_price })
        }
        if (back.length) {
          setLines((cur) => (cur.length ? cur : back))
          setDiscount((d) => (d ? d : saved.discount))
          toast.success("Keranjang sebelumnya dipulihkan.")
        }
        if (dropped.length) toast.warning(`${dropped.join(", ")} sudah tidak dijual dan dibuang dari keranjang.`)
      }
      setRestored(true)
    })
    return () => {
      cancelled = true
    }
  }, [restored, products, active])
  useEffect(() => {
    if (restored) void saveActiveCart(lines, discount)
  }, [restored, lines, discount])

  function resetCart() {
    setLines([])
    setDiscount(0)
  }

  async function hold() {
    if (lines.length === 0) return
    await holdOrder(lines, totals.discount)
    resetCart()
    setCartOpen(false)
    toast.success("Pesanan ditahan.")
  }

  async function resume(order: HeldOrder) {
    const byId = new Map(active.map((p) => [p.id, p]))
    const resumed: CartLine[] = []
    const dropped: string[] = []
    for (const it of order.items) {
      const p = byId.get(it.product_id)
      if (!p) dropped.push(it.name)
      else resumed.push({ ...it, name: p.name, barcode: p.barcode, unit_price: p.sell_price, cost_price: p.cost_price })
    }
    await db.heldOrders.delete(order.id)
    setLines(resumed)
    setDiscount(order.discount)
    setHeldOpen(false)
    toast.success("Pesanan dilanjutkan. Harga mengikuti harga terbaru.")
    if (dropped.length) toast.warning(`${dropped.join(", ")} sudah tidak dijual dan dibuang dari pesanan.`)
  }

  function openPay() {
    if (lines.length === 0) return
    setCartOpen(false)
    setPayTotal(totals.total)
  }

  async function pay(method: PaymentMethod, paid: number): Promise<Sale> {
    if (!user) throw new Error("Sesi berakhir. Silakan masuk lagi.")
    const sale = await saveSale({ lines, discount, method, paid, cashier: { id: user.id, name: user.name } })
    resetCart()
    void syncNow() // kirim di latar belakang; tidak menunggu dan tidak menghalangi struk
    return sale
  }

  const anyDialog = payTotal !== null || cartOpen || heldOpen || historyOpen || confirmClear || deleteHeld !== null
  useShortcuts(
    {
      F2: () => searchRef.current?.focus(),
      F4: () => void hold(),
      F9: openPay,
    },
    !anyDialog,
  )

  // Cetak: render struk di <body>, lalu window.print(). Struk dilepas setelah dialog cetak ditutup.
  useEffect(() => {
    if (!printing) return
    const done = () => setPrinting(null)
    window.addEventListener("afterprint", done, { once: true })
    const id = requestAnimationFrame(() => window.print())
    return () => {
      cancelAnimationFrame(id)
      window.removeEventListener("afterprint", done)
    }
  }, [printing])

  const cartPanel = (
    <CartPanel
      lines={lines}
      discount={discount}
      heldCount={held.length}
      onQty={(id, q) => setLines((cur) => setQty(cur, id, q))}
      onDiscount={setDiscount}
      onClear={() => setConfirmClear(true)}
      onPay={openPay}
      onHold={() => void hold()}
      onOpenHeld={() => setHeldOpen(true)}
    />
  )

  if (shift === undefined) return <Skeleton className="mx-auto mt-6 h-64 max-w-md" />
  if (shift === null) {
    if (!user) return null
    return <OpenShiftCard cashier={{ id: user.id, name: user.name }} onOpened={() => undefined} />
  }

  return (
    <div className="mx-auto max-w-[1500px] lg:grid lg:grid-cols-[minmax(0,1fr)_360px] lg:gap-5 max-lg:pb-20">
      <section aria-label="Katalog produk" className="min-w-0">
        <ShiftBar shift={shift} onClose={() => setClosingShift(true)} onHistory={() => setHistoryOpen(true)} />
        <div className="relative mb-4">
          <Search className="pointer-events-none absolute left-3 top-1/2 size-5 -translate-y-1/2 text-muted-foreground" aria-hidden />
          <Input
            ref={searchRef}
            aria-label="Cari produk"
            placeholder="Pindai atau cari produk (F2)"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={onSearchKey}
            autoFocus={autoFocus}
            enterKeyHint="search"
            className="h-touch pl-10 text-base"
          />
        </div>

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
                  category === c ? "border-primary-text bg-accent text-accent-foreground" : "border-input bg-card hover:bg-muted",
                )}
              >
                {c || "Semua"}
              </button>
            ))}
          </div>
        )}

        {products === undefined ? (
          <div className="grid grid-cols-[repeat(auto-fill,minmax(150px,1fr))] gap-3">
            {[0, 1, 2, 3, 4, 5].map((i) => (
              <Skeleton key={i} className="h-40" />
            ))}
          </div>
        ) : shown.length === 0 ? (
          <div className="rounded-lg border bg-card p-10 text-center shadow-card">
            <p className="font-semibold">{active.length === 0 ? "Belum ada produk" : "Produk tidak ditemukan"}</p>
            <p className="mt-1 text-muted-foreground">
              {active.length === 0
                ? "Minta admin menambahkan produk, lalu sambungkan internet untuk mengunduhnya."
                : "Coba kata kunci atau kategori lain."}
            </p>
          </div>
        ) : (
          <ul className="grid grid-cols-[repeat(auto-fill,minmax(150px,1fr))] gap-3">
            {shown.map((p) => (
              <li key={p.id} className="contents">
                <ProductCard product={p} inCart={inCart.get(p.id) ?? 0} onAdd={addProduct} />
              </li>
            ))}
          </ul>
        )}
      </section>

      <aside
        aria-label="Pesanan"
        className="hidden rounded-lg border bg-card p-4 shadow-card lg:sticky lg:top-[85px] lg:block lg:h-[calc(100dvh-105px)]"
      >
        {cartPanel}
      </aside>

      {/* Tablet/HP: ringkasan tetap terlihat di atas bar navigasi */}
      {lines.length > 0 && (
        <div className="fixed inset-x-0 bottom-[calc(3.75rem+env(safe-area-inset-bottom))] z-20 flex items-center gap-3 border-t bg-card p-3 shadow-pop lg:hidden">
          <button
            type="button"
            onClick={() => setCartOpen(true)}
            className="flex min-h-touch min-w-0 flex-1 items-center gap-3 rounded-md px-2 text-left hover:bg-muted"
            aria-label="Lihat pesanan"
          >
            <ShoppingBag className="size-5 shrink-0" strokeWidth={1.75} aria-hidden />
            <span className="min-w-0">
              <span className="block text-xs font-medium text-muted-foreground">{count} item · Lihat pesanan</span>
              <span className="block font-extrabold num">{formatRupiah(totals.total)}</span>
            </span>
          </button>
          <Button size="lg" onClick={openPay}>
            Bayar
          </Button>
        </div>
      )}

      <Sheet open={cartOpen} onOpenChange={setCartOpen}>
        <SheetContent side="bottom" className="h-[85dvh] gap-0 p-4 pt-12">
          <SheetTitle className="sr-only">Pesanan</SheetTitle>
          <SheetDescription className="sr-only">Isi keranjang dan pembayaran</SheetDescription>
          {cartPanel}
        </SheetContent>
      </Sheet>

      <HeldOrdersSheet
        open={heldOpen}
        orders={held}
        canResume={lines.length === 0}
        onClose={() => setHeldOpen(false)}
        onResume={(o) => void resume(o)}
        onDelete={setDeleteHeld}
      />

      {payTotal !== null && (
        <PaymentDialog
          total={payTotal}
          onClose={() => setPayTotal(null)}
          onPay={pay}
          onPrint={(sale) => setPrinting({ sale, key: Date.now() })}
          onFinish={() => {
            setPayTotal(null)
            searchRef.current?.focus()
          }}
        />
      )}

      <ConfirmDialog
        open={confirmClear}
        title="Kosongkan pesanan?"
        description="Semua item pada pesanan ini akan dihapus. Gunakan Tahan pesanan bila ingin menyimpannya."
        confirmLabel="Kosongkan pesanan"
        icon={<Trash2 strokeWidth={1.75} />}
        onConfirm={() => {
          resetCart()
          setConfirmClear(false)
          setCartOpen(false)
        }}
        onCancel={() => setConfirmClear(false)}
      />
      <ConfirmDialog
        open={deleteHeld !== null}
        title="Hapus pesanan tertahan?"
        description="Pesanan ini tidak bisa dikembalikan setelah dihapus."
        confirmLabel="Hapus pesanan"
        icon={<Trash2 strokeWidth={1.75} />}
        onConfirm={() => {
          if (deleteHeld) void db.heldOrders.delete(deleteHeld.id)
          setDeleteHeld(null)
        }}
        onCancel={() => setDeleteHeld(null)}
      />

      {closingShift && (
        <CloseShiftDialog
          shift={shift}
          onClose={() => setClosingShift(false)}
          onClosed={() => {
            setClosingShift(false)
            resetCart()
            void syncNow()
          }}
        />
      )}

      <HistorySheet
        open={historyOpen}
        onClose={() => setHistoryOpen(false)}
        onReprint={(sale) => {
          // Jejak cetak ulang masuk antrean lebih dulu (offline pun bisa), lalu dialog cetak dibuka.
          if (user) void queueReprint(sale.receipt_no, user.id).catch(() => {})
          setPrinting({ sale, key: Date.now(), copy: true })
        }}
      />

      {printing && <Receipt key={printing.key} sale={printing.sale} store={store} paper={getPaper()} copy={printing.copy} />}
    </div>
  )
}
