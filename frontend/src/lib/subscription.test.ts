import { describe, expect, it } from "vitest"
import { addDays, bannerInfo, daysLeft, endOfPeriod, extend, formatDate, subscriptionState } from "./subscription"

describe("subscription", () => {
  it("status menurut sisa hari", () => {
    const t = "2026-12-20"
    expect(subscriptionState("", t)).toBe("none")
    expect(subscriptionState("2026-12-28", t)).toBe("active")
    expect(subscriptionState("2026-12-27", t)).toBe("expiring")
    expect(subscriptionState("2026-12-20", t)).toBe("expiring")
    expect(subscriptionState("2026-12-19", t)).toBe("grace")
    expect(subscriptionState("2026-12-17", t)).toBe("grace")
    expect(subscriptionState("2026-12-16", t)).toBe("expired")
    expect(daysLeft("2026-12-27", t)).toBe(7)
  })

  it("akhir periode: mulai + periode - 1 hari", () => {
    expect(endOfPeriod("2026-01-01", "monthly")).toBe("2026-01-31")
    expect(endOfPeriod("2026-12-16", "monthly")).toBe("2027-01-15")
    expect(endOfPeriod("2026-01-31", "monthly")).toBe("2026-02-27")
    expect(endOfPeriod("2028-01-31", "monthly")).toBe("2028-02-28")
    expect(endOfPeriod("2026-12-16", "yearly")).toBe("2027-12-15")
    expect(endOfPeriod("2028-02-29", "yearly")).toBe("2029-02-27")
    expect(endOfPeriod("2026-01-01", "")).toBe("")
  })

  it("perpanjang", () => {
    // masih berlaku: mulai tetap, sambung dari hari setelah akhir
    expect(extend("monthly", "2026-12-01", "2026-12-31", "2026-12-25")).toEqual({ start: "2026-12-01", end: "2027-01-31" })
    // sudah lewat: mulai hari ini
    expect(extend("monthly", "2026-10-01", "2026-10-31", "2026-12-25")).toEqual({ start: "2026-12-25", end: "2027-01-24" })
    expect(extend("yearly", "", "", "2026-12-25")).toEqual({ start: "2026-12-25", end: "2027-12-24" })
  })

  it("banner kuning H-7 sampai hari berakhir, merah saat tenggang", () => {
    const sub = (end: string) => ({ plan: "monthly" as const, start: "2026-11-01", end })
    const t = "2026-12-20"
    expect(bannerInfo(sub("2026-12-28"), t)).toBeNull()
    expect(bannerInfo(sub("2026-12-27"), t)?.tone).toBe("warning")
    expect(bannerInfo(sub("2026-12-27"), t)?.text).toContain("H-7")
    expect(bannerInfo(sub("2026-12-21"), t)?.text).toContain("besok")
    expect(bannerInfo(sub("2026-12-20"), t)?.text).toContain("hari ini")
    const g = bannerInfo(sub("2026-12-19"), t)
    expect(g?.tone).toBe("danger")
    expect(g?.text).toContain("22 Des 2026")
    expect(bannerInfo(sub("2026-12-16"), t)).toBeNull() // diblokir server; klien akan keluar
    expect(bannerInfo(undefined, t)).toBeNull()
    expect(bannerInfo({ plan: "", start: "", end: "" }, t)).toBeNull()
  })

  it("format dan tambah hari", () => {
    expect(formatDate("2026-12-31")).toBe("31 Des 2026")
    expect(addDays("2026-12-31", 1)).toBe("2027-01-01")
  })
})
