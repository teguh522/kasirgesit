import { useSyncExternalStore } from "react"

export type Theme = "light" | "dark"
const KEY = "kg.theme"
const listeners = new Set<() => void>()

function read(): Theme {
  const saved = localStorage.getItem(KEY)
  if (saved === "light" || saved === "dark") return saved
  return "light" // Terang adalah bawaan
}

export function applyTheme(t: Theme) {
  const root = document.documentElement
  root.dataset.theme = t
  root.classList.toggle("dark", t === "dark")
  root.style.colorScheme = t
  document.querySelector('meta[name="theme-color"]')?.setAttribute("content", t === "dark" ? "#161112" : "#b4141e")
}

export function setTheme(t: Theme) {
  localStorage.setItem(KEY, t)
  applyTheme(t)
  listeners.forEach((l) => l())
}

export function initTheme() {
  applyTheme(read())
}

export function useTheme(): [Theme, (t: Theme) => void] {
  const theme = useSyncExternalStore(
    (cb) => {
      listeners.add(cb)
      return () => listeners.delete(cb)
    },
    read,
    () => "light" as Theme,
  )
  return [theme, setTheme]
}
