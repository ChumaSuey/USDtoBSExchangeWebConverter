import { useEffect, useState } from 'react'

/** useState backed by localStorage, so the phone keeps the last choices. */
export function usePersistentState(key, initialValue) {
  const [value, setValue] = useState(() => {
    try {
      const raw = localStorage.getItem(key)
      if (raw == null) return initialValue
      return JSON.parse(raw)
    } catch {
      return initialValue
    }
  })

  useEffect(() => {
    try {
      localStorage.setItem(key, JSON.stringify(value))
    } catch {
      /* ignore (private mode / quota) */
    }
  }, [key, value])

  return [value, setValue]
}
