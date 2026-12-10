import { db, type Shift } from "@/db/db"
import { ensureDeviceCode } from "@/db/device"
import { expectedCash } from "@/lib/shift"

/** Shift terbuka di perangkat ini (maksimal satu). */
export async function getOpenShift(): Promise<Shift | undefined> {
  return (await db.shifts.toArray()).find((s) => s.closed_at === null)
}

export function openShift(cashier: { id: string; name: string }, openingCash: number): Promise<Shift> {
  return db.transaction("rw", db.shifts, db.meta, async () => {
    if (await getOpenShift()) throw new Error("Sudah ada shift yang terbuka di perangkat ini.")
    if (!Number.isInteger(openingCash) || openingCash < 0) throw new Error("Modal awal tidak valid.")
    const shift: Shift = {
      id: crypto.randomUUID(),
      cashier_id: cashier.id,
      cashier_name: cashier.name,
      device_code: await ensureDeviceCode(),
      opened_at: new Date().toISOString(),
      closed_at: null,
      opening_cash: openingCash,
      sync_status: "pending",
    }
    await db.shifts.add(shift)
    return shift
  })
}

export interface ShiftRecap {
  shift: Shift
  salesCount: number
  total: number
  expected: number
}

/** Ringkasan shift dari transaksi lokal (tampil di dialog tutup shift). */
export async function shiftRecap(shift: Shift): Promise<ShiftRecap> {
  const sales = (await db.sales.toArray()).filter((s) => s.shift_id === shift.id)
  return {
    shift,
    salesCount: sales.length,
    total: sales.reduce((a, s) => a + s.total, 0),
    expected: expectedCash(shift.opening_cash, sales),
  }
}

/** Tutup shift: hitung kas seharusnya dari transaksi lokal, simpan, dan antre kirim. */
export function closeShift(id: string, countedCash: number, note: string): Promise<Shift> {
  return db.transaction("rw", db.shifts, db.sales, async () => {
    const shift = await db.shifts.get(id)
    if (!shift || shift.closed_at !== null) throw new Error("Shift sudah tertutup.")
    if (!Number.isInteger(countedCash) || countedCash < 0) throw new Error("Uang fisik tidak valid.")
    const sales = await db.sales.filter((s) => s.shift_id === id).toArray()
    const closed: Shift = {
      ...shift,
      closed_at: new Date().toISOString(),
      expected_cash: expectedCash(shift.opening_cash, sales),
      counted_cash: countedCash,
      note: note.trim().slice(0, 200),
      sync_status: "pending",
      sync_error: undefined,
    }
    await db.shifts.put(closed)
    return closed
  })
}
