import { useEffect, useRef } from "react"

type Keys = "F2" | "F4" | "F9"

/** Pintasan keyboard kasir. Nonaktif saat `enabled` false (mis. dialog terbuka). */
export function useShortcuts(handlers: Partial<Record<Keys, () => void>>, enabled: boolean) {
  const ref = useRef(handlers)
  useEffect(() => {
    ref.current = handlers
  })

  useEffect(() => {
    if (!enabled) return
    const onKey = (e: KeyboardEvent) => {
      const fn = ref.current[e.key as Keys]
      if (!fn || e.repeat || e.ctrlKey || e.metaKey || e.altKey) return
      e.preventDefault()
      fn()
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [enabled])
}
