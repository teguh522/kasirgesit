import { useCallback, useEffect, useState, type FormEvent } from "react"
import { Link, Route, Routes, useNavigate, useParams } from "react-router-dom"
import { ArrowLeft, CalendarClock, CircleAlert, CircleCheck, CirclePause, Copy, KeyRound, LogOut, PauseCircle, Plus, Save } from "lucide-react"
import { toast } from "sonner"

import {
  AlertDialog, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import { Badge } from "@/components/ui/badge"
import { Button, buttonVariants } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { DatePicker } from "@/components/pos/DatePicker"
import { Chips } from "@/components/pos/Chips"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"
import { LogoWordmark } from "@/components/pos/Logo"
import { useOnline } from "@/hooks/useOnline"
import { limitText, platformApi, platformToken, type PlatformFeature, type ResetResult, type TenantDetail, type TenantRow, type TenantUser } from "@/lib/platformApi"
import { PLAN_LABEL, endOfPeriod, extend, formatDate, remainingText, todayLocal, type Plan } from "@/lib/subscription"
import { activeByRole, resetWarning, userRoleText } from "@/lib/platformUsers"

const ERR = "Terjadi gangguan. Coba lagi sebentar."

function StatusBadge({ status }: { status: TenantRow["status"] }) {
  return status === "active" ? (
    <Badge variant="success"><CircleCheck aria-hidden /> Aktif</Badge>
  ) : (
    <Badge variant="warning"><CirclePause aria-hidden /> Ditangguhkan</Badge>
  )
}

/** Penanda langganan dengan kata dan ikon (tidak hanya warna). Kosong bila tanpa batas atau masih panjang. */
function SubscriptionBadge({ t }: { t: Pick<TenantRow, "subscription_state" | "days_left" | "subscription_end"> }) {
  switch (t.subscription_state) {
    case "expiring":
      return <Badge variant="warning"><CalendarClock aria-hidden /> Berakhir {remainingText(t.days_left ?? 0)}</Badge>
    case "grace":
      return <Badge variant="danger"><CalendarClock aria-hidden /> Masa tenggang</Badge>
    case "expired":
      return <Badge variant="danger"><CalendarClock aria-hidden /> Langganan habis</Badge>
    default:
      return null
  }
}

function Err({ text }: { text: string | null }) {
  if (!text) return null
  return (
    <p role="alert" className="flex items-center gap-2 text-sm font-medium text-destructive">
      <CircleAlert className="size-4 shrink-0" aria-hidden /> {text}
    </p>
  )
}

function PlatformLogin({ onDone }: { onDone: () => void }) {
  const [username, setUsername] = useState("")
  const [password, setPassword] = useState("")
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  async function submit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setBusy(true)
    try {
      const res = await platformApi<{ token: string }>("/auth/login", { method: "POST", json: { username, password } })
      platformToken.set(res.token)
      onDone()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal masuk. Coba lagi.")
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="grid min-h-dvh place-items-center bg-background p-4">
      <div className="w-full max-w-sm">
        <h1 className="mb-6 flex flex-col items-center gap-2">
          <LogoWordmark className="h-10" />
          <span className="text-lg font-bold">Konsol platform</span>
        </h1>
        <Card className="shadow-card">
          <CardContent>
            <form onSubmit={submit} className="grid gap-4" noValidate>
              <div className="grid gap-1.5">
                <Label htmlFor="pl-user">Nama pengguna</Label>
                <Input id="pl-user" autoCapitalize="none" autoFocus value={username} onChange={(e) => setUsername(e.target.value)} />
              </div>
              <div className="grid gap-1.5">
                <Label htmlFor="pl-pass">Kata sandi</Label>
                <Input id="pl-pass" type="password" value={password} onChange={(e) => setPassword(e.target.value)} />
              </div>
              <Err text={error} />
              <Button type="submit" size="lg" disabled={busy || !username || !password}>{busy ? "Memeriksa..." : "Masuk"}</Button>
            </form>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}

function CreateDialog({ onClose, onCreated }: { onClose: () => void; onCreated: (t: TenantRow) => void }) {
  const [f, setF] = useState({ code: "", name: "", store_name: "", owner_username: "", owner_name: "", owner_password: "", max_stores: "1", max_users: "5" })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value })
  const num = (v: string) => (/^\d+$/.test(v) ? Number(v) : NaN)

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (Number.isNaN(num(f.max_stores)) || Number.isNaN(num(f.max_users))) return setError("Batas toko dan pengguna harus berupa angka (0 = tanpa batas).")
    setBusy(true)
    setError(null)
    try {
      const t = await platformApi<TenantRow>("/tenants", {
        method: "POST",
        json: { ...f, code: f.code.trim().toLowerCase(), business_type: "retail", max_stores: num(f.max_stores), max_users: num(f.max_users) },
      })
      toast.success(`Usaha ${t.name} dibuat. Berikan kode usaha "${t.code}" dan sandi awal kepada pemiliknya.`)
      onCreated(t)
    } catch (err) {
      setError(err instanceof Error ? err.message : ERR)
      setBusy(false)
    }
  }

  const field = (id: keyof typeof f, label: string, extra: { type?: string; hint?: string; placeholder?: string } = {}) => (
    <div className="grid gap-1.5">
      <Label htmlFor={`c-${id}`}>{label}</Label>
      <Input id={`c-${id}`} type={extra.type} placeholder={extra.placeholder} autoCapitalize="none" value={f[id]} onChange={set(id)} />
      {extra.hint && <p className="text-xs text-muted-foreground">{extra.hint}</p>}
    </div>
  )

  return (
    <Dialog open onOpenChange={(o) => !o && !busy && onClose()}>
      <DialogContent className="max-h-dvh overflow-y-auto sm:max-w-lg">
        <form onSubmit={submit} className="grid gap-4" noValidate>
          <DialogHeader>
            <DialogTitle>Buat usaha</DialogTitle>
            <DialogDescription>Jenis usaha: retail. Modul bawaan retail langsung aktif; bisa diubah setelahnya.</DialogDescription>
          </DialogHeader>
          {field("code", "Kode usaha", { hint: "3 sampai 30 karakter: huruf kecil, angka, atau tanda hubung. Dipakai pemilik saat masuk.", placeholder: "hasnamart" })}
          {field("name", "Nama usaha")}
          {field("store_name", "Nama toko pertama", { hint: "Kosongkan untuk memakai nama usaha." })}
          {field("owner_name", "Nama lengkap pemilik")}
          {field("owner_username", "Nama pengguna pemilik")}
          {field("owner_password", "Kata sandi awal pemilik", { type: "password", hint: "Minimal 8 karakter." })}
          <div className="grid grid-cols-2 gap-3">
            {field("max_stores", "Batas toko", { hint: "0 = tanpa batas." })}
            {field("max_users", "Batas pengguna", { hint: "0 = tanpa batas." })}
          </div>
          <Err text={error} />
          <DialogFooter>
            <Button type="button" variant="secondary" onClick={onClose} disabled={busy}>Batal</Button>
            <Button type="submit" disabled={busy}><Plus strokeWidth={1.75} /> {busy ? "Membuat..." : "Buat usaha"}</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

function TenantList({ onExpired }: { onExpired: () => void }) {
  const [rows, setRows] = useState<TenantRow[] | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [creating, setCreating] = useState(false)
  const nav = useNavigate()

  useEffect(() => {
    platformApi<TenantRow[]>("/tenants", { onExpired }).then(setRows, (e) => setError(e instanceof Error ? e.message : ERR))
  }, [onExpired])

  return (
    <div className="grid gap-4">
      <div className="flex items-center gap-3">
        <h2 className="flex-1 text-2xl font-bold">Usaha</h2>
        <Button onClick={() => setCreating(true)}><Plus strokeWidth={1.75} /> Buat usaha</Button>
      </div>
      <Err text={error} />
      {rows?.length === 0 && <p className="text-muted-foreground">Belum ada usaha. Buat usaha pertama dengan tombol di atas.</p>}
      <ul className="grid gap-3" aria-label="Daftar usaha">
        {rows?.map((t) => (
          <li key={t.id}>
            <Link to={`/platform/usaha/${t.id}`} className="block rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50">
              <Card className="shadow-card transition-colors hover:bg-muted">
                <CardContent className="flex flex-wrap items-center gap-3">
                  <div className="min-w-0 flex-1">
                    <p className="truncate font-semibold">{t.name}</p>
                    <p className="truncate text-sm text-muted-foreground">
                      <span className="num">{t.code}</span> · {t.business_type} · {t.store_count} toko · {t.active_user_count} pengguna aktif
                    </p>
                  </div>
                  <SubscriptionBadge t={t} />
                  <StatusBadge status={t.status} />
                </CardContent>
              </Card>
            </Link>
          </li>
        ))}
      </ul>
      {creating && <CreateDialog onClose={() => setCreating(false)} onCreated={(t) => nav(`/platform/usaha/${t.id}`)} />}
    </div>
  )
}

/** Daftar pengguna tenant dan reset sandi bagi yang lupa. Sandi sementara dibuat server dan tampil sekali. */
function UsersCard({ t, onExpired }: { t: TenantDetail; onExpired: () => void }) {
  const [target, setTarget] = useState<TenantUser | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [result, setResult] = useState<ResetResult | null>(null)

  async function reset() {
    if (!target) return
    setBusy(true)
    setError(null)
    try {
      setResult(await platformApi<ResetResult>(`/tenants/${t.id}/users/${target.id}/reset-password`, { method: "POST", onExpired }))
      setTarget(null)
    } catch (e) {
      setTarget(null)
      setError(e instanceof Error ? e.message : ERR)
    } finally {
      setBusy(false)
    }
  }

  async function copy(text: string) {
    try {
      await navigator.clipboard.writeText(text)
      toast.success("Sandi sementara disalin.")
    } catch {
      toast.error("Tidak bisa menyalin otomatis. Salin dengan menyorot sandinya.")
    }
  }

  return (
    <>
      <Card className="shadow-card">
        <CardHeader><CardTitle className="text-lg font-bold">Pengguna</CardTitle></CardHeader>
        <CardContent className="grid gap-3">
          <Err text={error} />
          {t.users.length === 0 ? (
            <p className="text-muted-foreground">Belum ada pengguna.</p>
          ) : (
            <ul className="grid gap-2" aria-label="Daftar pengguna usaha">
              {t.users.map((u) => (
                <li key={u.id} className="flex flex-wrap items-center gap-3 rounded-md border p-3">
                  <div className="min-w-0 flex-1">
                    <p className="truncate font-semibold">{u.name}</p>
                    <p className="truncate text-sm text-muted-foreground"><span className="num">{u.username}</span> · {userRoleText(u.role)}</p>
                  </div>
                  {u.active ? <Badge variant="success"><CircleCheck aria-hidden /> Aktif</Badge> : <Badge variant="warning"><CirclePause aria-hidden /> Nonaktif</Badge>}
                  <Button variant="secondary" disabled={!u.active || busy} title={u.active ? undefined : "Pengguna nonaktif. Aktifkan dulu lewat halaman Pengguna milik pemilik usaha."} onClick={() => setTarget(u)}>
                    <KeyRound strokeWidth={1.75} /> Reset sandi
                  </Button>
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>

      <AlertDialog open={target !== null} onOpenChange={(o) => !o && !busy && setTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Atur ulang {target?.role === "cashier" ? "PIN" : "sandi"} {target?.name}?</AlertDialogTitle>
            <AlertDialogDescription>{target ? resetWarning(target) : ""}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={busy}>Batal</AlertDialogCancel>
            <Button variant="destructive" disabled={busy} onClick={() => void reset()}><KeyRound strokeWidth={1.75} /> {busy ? "Mengatur ulang..." : "Reset sandi"}</Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog open={result !== null} onOpenChange={() => {}}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{result?.role === "cashier" ? "PIN" : "Sandi"} sementara untuk {result?.name}</AlertDialogTitle>
            <AlertDialogDescription>
              Nama pengguna <span className="num font-semibold text-foreground">{result?.username}</span> ({result ? userRoleText(result.role) : ""}). Sandi ini hanya tampil sekali. Berikan ke pengguna lewat jalur yang aman, lalu minta mereka menggantinya di Pengaturan setelah masuk.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <p className="num rounded-md border bg-muted px-4 py-3 text-center text-2xl font-extrabold tracking-wider select-all" data-testid="temp-password">{result?.password}</p>
          <AlertDialogFooter>
            <Button variant="secondary" onClick={() => result && void copy(result.password)}><Copy strokeWidth={1.75} /> Salin</Button>
            <Button onClick={() => setResult(null)}>Sudah saya catat, tutup</Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}

function SubscriptionCard({ t, onExpired, onSaved }: { t: TenantDetail; onExpired: () => void; onSaved: (d: TenantDetail) => void }) {
  const [plan, setPlan] = useState<Plan>(t.plan)
  const [start, setStart] = useState(t.subscription_start)
  const [end, setEnd] = useState(t.subscription_end)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    setPlan(t.plan)
    setStart(t.subscription_start)
    setEnd(t.subscription_end)
  }, [t.plan, t.subscription_start, t.subscription_end])

  function changePlan(p: Plan) {
    setPlan(p)
    if (!p) {
      setStart("")
      setEnd("")
      return
    }
    const s = start || todayLocal()
    setStart(s)
    setEnd(endOfPeriod(s, p))
  }
  function changeStart(s: string) {
    setStart(s)
    if (plan && s) setEnd(endOfPeriod(s, plan))
  }
  function renew() {
    const r = extend(plan, start, end, todayLocal())
    setStart(r.start)
    setEnd(r.end)
  }
  async function save() {
    setBusy(true)
    setError(null)
    try {
      const d = await platformApi<TenantDetail>(`/tenants/${t.id}`, {
        method: "PUT",
        onExpired,
        json: { name: t.name, status: t.status, max_stores: t.max_stores, max_users: t.max_users, plan, subscription_start: start, subscription_end: end },
      })
      onSaved(d)
      toast.success("Langganan disimpan.")
    } catch (e) {
      setError(e instanceof Error ? e.message : ERR)
    } finally {
      setBusy(false)
    }
  }

  const dirty = plan !== t.plan || start !== t.subscription_start || end !== t.subscription_end
  return (
    <Card className="shadow-card">
      <CardHeader>
        <div className="flex flex-wrap items-center gap-2">
          <CardTitle className="text-lg font-bold">Langganan</CardTitle>
          <SubscriptionBadge t={t} />
        </div>
      </CardHeader>
      <CardContent className="grid gap-4">
        <Err text={error} />
        {t.subscription_end && t.days_left !== null && (
          <p className="text-sm text-muted-foreground">
            {t.days_left >= 0
              ? `Berakhir ${formatDate(t.subscription_end)} (${t.days_left === 0 ? "hari ini" : `${t.days_left} hari lagi`}).`
              : `Berakhir ${formatDate(t.subscription_end)} (${-t.days_left} hari lalu). Masa tenggang 3 hari, setelah itu usaha tidak bisa dipakai.`}
          </p>
        )}
        <div className="grid gap-1.5">
          <Label>Paket</Label>
          <Chips<Plan>
            label="Paket langganan"
            value={plan}
            onChange={changePlan}
            options={(["", "monthly", "yearly"] as Plan[]).map((p) => ({ id: p, label: PLAN_LABEL[p] }))}
          />
        </div>
        {plan && (
          <>
            <div className="grid grid-cols-2 gap-3">
              <div className="grid gap-1.5">
                <Label htmlFor="sub-start">Mulai</Label>
                <DatePicker className="w-full" id="sub-start" value={start} onChange={changeStart} />
              </div>
              <div className="grid gap-1.5">
                <Label htmlFor="sub-end">Berakhir</Label>
                <DatePicker className="w-full" id="sub-end" value={end} min={start || undefined} onChange={setEnd} />
              </div>
            </div>
            <p className="text-xs text-muted-foreground">Tanggal berakhir terisi otomatis dari paket dan tanggal mulai; bisa diubah. Hari berakhir masih termasuk masa berlaku.</p>
          </>
        )}
        <div className="flex flex-wrap gap-2">
          <Button disabled={busy || !dirty} onClick={() => void save()}><Save strokeWidth={1.75} /> {busy ? "Menyimpan..." : "Simpan langganan"}</Button>
          {plan && (
            <Button variant="secondary" disabled={busy} onClick={renew}><CalendarClock strokeWidth={1.75} /> Perpanjang 1 {plan === "yearly" ? "tahun" : "bulan"}</Button>
          )}
        </div>
      </CardContent>
    </Card>
  )
}

function TenantPage({ onExpired }: { onExpired: () => void }) {
  const { id } = useParams()
  const [t, setT] = useState<TenantDetail | null>(null)
  const [catalog, setCatalog] = useState<PlatformFeature[]>([])
  const [form, setForm] = useState({ name: "", max_stores: "0", max_users: "0" })
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [suspending, setSuspending] = useState(false)

  const apply = useCallback((d: TenantDetail) => {
    setT(d)
    setForm({ name: d.name, max_stores: String(d.max_stores), max_users: String(d.max_users) })
  }, [])
  useEffect(() => {
    Promise.all([platformApi<TenantDetail>(`/tenants/${id}`, { onExpired }), platformApi<{ features: PlatformFeature[] }>("/features", { onExpired })]).then(
      ([d, c]) => {
        apply(d)
        setCatalog(c.features)
      },
      (e) => setError(e instanceof Error ? e.message : ERR),
    )
  }, [id, onExpired, apply])

  async function save(status: TenantRow["status"]) {
    if (!t) return
    if (!/^\d+$/.test(form.max_stores) || !/^\d+$/.test(form.max_users)) return setError("Batas toko dan pengguna harus berupa angka (0 = tanpa batas).")
    setBusy(true)
    setError(null)
    try {
      apply(await platformApi<TenantDetail>(`/tenants/${t.id}`, { method: "PUT", onExpired, json: { name: form.name, status, max_stores: Number(form.max_stores), max_users: Number(form.max_users) } }))
      toast.success(status === "suspended" ? "Usaha ditangguhkan." : "Perubahan disimpan.")
    } catch (err) {
      setError(err instanceof Error ? err.message : ERR)
    } finally {
      setBusy(false)
      setSuspending(false)
    }
  }

  async function toggle(key: string, on: boolean) {
    if (!t) return
    const next = on ? [...t.features, key] : t.features.filter((k) => k !== key)
    setError(null)
    try {
      const res = await platformApi<{ features: string[] }>(`/tenants/${t.id}/features`, { method: "PUT", onExpired, json: { features: next } })
      setT({ ...t, features: res.features })
      toast.success(on ? "Modul dinyalakan." : "Modul dimatikan. Data tetap tersimpan.")
    } catch (err) {
      setError(err instanceof Error ? err.message : ERR)
    }
  }

  if (!t) return <div className="grid gap-4"><BackLink /><Err text={error} /></div>
  const groups = [...new Set(catalog.map((f) => f.group))]

  return (
    <div className="grid gap-5">
      <BackLink />
      <div className="flex flex-wrap items-center gap-3">
        <h2 className="min-w-0 flex-1 truncate text-2xl font-bold">{t.name}</h2>
        <StatusBadge status={t.status} />
      </div>
      <p className="text-sm text-muted-foreground">
        Kode usaha <span className="num font-semibold text-foreground">{t.code}</span> · jenis {t.business_type} · {limitText(t.store_count, t.max_stores)} toko · {limitText(t.active_user_count, t.max_users)} pengguna aktif
      </p>
      <p className="text-sm text-muted-foreground">{activeByRole(t.users)}. Total akun {t.user_count}, termasuk yang nonaktif.</p>
      <Err text={error} />

      <Card className="shadow-card">
        <CardHeader><CardTitle className="text-lg font-bold">Data usaha</CardTitle></CardHeader>
        <CardContent className="grid gap-4">
          <div className="grid gap-1.5">
            <Label htmlFor="t-name">Nama usaha</Label>
            <Input id="t-name" maxLength={100} value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div className="grid gap-1.5">
              <Label htmlFor="t-ms">Batas toko</Label>
              <Input id="t-ms" inputMode="numeric" value={form.max_stores} onChange={(e) => setForm({ ...form, max_stores: e.target.value })} />
              <p className="text-xs text-muted-foreground">0 = tanpa batas.</p>
            </div>
            <div className="grid gap-1.5">
              <Label htmlFor="t-mu">Batas pengguna</Label>
              <Input id="t-mu" inputMode="numeric" value={form.max_users} onChange={(e) => setForm({ ...form, max_users: e.target.value })} />
              <p className="text-xs text-muted-foreground">0 = tanpa batas.</p>
            </div>
          </div>
          <div className="flex flex-wrap gap-2">
            <Button disabled={busy} onClick={() => void save(t.status)}><Save strokeWidth={1.75} /> {busy ? "Menyimpan..." : "Simpan"}</Button>
            {t.status === "active" ? (
              <Button variant="destructive" disabled={busy} onClick={() => setSuspending(true)}><PauseCircle strokeWidth={1.75} /> Tangguhkan usaha</Button>
            ) : (
              <Button variant="secondary" disabled={busy} onClick={() => void save("active")}><CircleCheck strokeWidth={1.75} /> Aktifkan kembali</Button>
            )}
          </div>
        </CardContent>
      </Card>

      <SubscriptionCard t={t} onExpired={onExpired} onSaved={apply} />

      <Card className="shadow-card">
        <CardHeader><CardTitle className="text-lg font-bold">Modul</CardTitle></CardHeader>
        <CardContent className="grid gap-5">
          {groups.map((g) => (
            <div key={g} className="grid gap-2">
              <h3 className="text-sm font-semibold text-muted-foreground">{g}</h3>
              <ul className="grid gap-2">
                {catalog.filter((f) => f.group === g).map((f) => {
                  const on = f.core || t.features.includes(f.key)
                  return (
                    <li key={f.key} className="flex items-center gap-3 rounded-md border p-3">
                      <div className="min-w-0 flex-1">
                        <Label htmlFor={`f-${f.key}`} className="font-semibold">{f.label}</Label>
                        <p className="text-sm text-muted-foreground">{f.description}</p>
                      </div>
                      <span className="w-14 text-right text-sm font-semibold">{f.core ? "Selalu" : on ? "Aktif" : "Mati"}</span>
                      <Switch id={`f-${f.key}`} checked={on} disabled={f.core} onCheckedChange={(v) => void toggle(f.key, v)} />
                    </li>
                  )
                })}
              </ul>
            </div>
          ))}
        </CardContent>
      </Card>

      <UsersCard t={t} onExpired={onExpired} />

      <Card className="shadow-card">
        <CardHeader><CardTitle className="text-lg font-bold">Toko</CardTitle></CardHeader>
        <CardContent>
          <ul className="grid gap-2">
            {t.stores.map((s) => (
              <li key={s.id} className="flex items-center gap-3">
                <span className="flex-1">{s.name}</span>
                {s.active ? <Badge variant="success"><CircleCheck aria-hidden /> Aktif</Badge> : <Badge variant="warning"><CirclePause aria-hidden /> Nonaktif</Badge>}
              </li>
            ))}
          </ul>
        </CardContent>
      </Card>

      <AlertDialog open={suspending} onOpenChange={(o) => !o && !busy && setSuspending(false)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Tangguhkan {t.name}?</AlertDialogTitle>
            <AlertDialogDescription>
              Semua pengguna usaha ini tidak bisa masuk atau mengirim transaksi, paling lambat 30 detik dari sekarang. Data tidak dihapus dan usaha bisa diaktifkan kembali.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={busy}>Batal</AlertDialogCancel>
            <Button variant="destructive" disabled={busy} onClick={() => void save("suspended")}><PauseCircle strokeWidth={1.75} /> Tangguhkan usaha</Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

function BackLink() {
  return (
    <Link to="/platform" className={buttonVariants({ variant: "ghost", className: "w-fit" })}>
      <ArrowLeft strokeWidth={1.75} /> Semua usaha
    </Link>
  )
}

/** Konsol platform: hanya online, token sendiri (kg.platformToken), tanpa Dexie. Lihat frontend.md. */
export function Platform() {
  const [authed, setAuthed] = useState(() => !!platformToken.get())
  const online = useOnline()
  const logout = useCallback(() => {
    platformToken.clear()
    setAuthed(false)
  }, [])

  if (!authed) return <PlatformLogin onDone={() => setAuthed(true)} />
  return (
    <div className="min-h-dvh bg-background">
      <header className="sticky top-0 z-20 flex items-center gap-3 border-b bg-card px-4 py-3 lg:px-6">
        <LogoWordmark className="h-8" />
        <span className="flex-1 font-bold">Konsol platform</span>
        <Button variant="secondary" onClick={logout}><LogOut strokeWidth={1.75} /> Keluar</Button>
      </header>
      <main className="mx-auto max-w-3xl p-4 lg:p-6">
        {!online && (
          <p role="status" className="mb-4 rounded-md bg-warning-soft p-3 text-sm font-medium text-warning">
            Tidak ada internet. Konsol platform hanya bisa dipakai saat online.
          </p>
        )}
        <Routes>
          <Route path="/platform" element={<TenantList onExpired={logout} />} />
          <Route path="/platform/usaha/:id" element={<TenantPage onExpired={logout} />} />
          <Route path="*" element={<TenantList onExpired={logout} />} />
        </Routes>
      </main>
    </div>
  )
}
