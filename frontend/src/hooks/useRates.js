import { useCallback, useEffect, useRef, useState } from 'react'

const STORAGE_KEY = 'cambio-rates-v1'
const REFRESH_MS = 60_000
const TIMEOUT_MS = 8_000
const API_BASE = (import.meta.env.VITE_API_BASE_URL || '').replace(/\/$/, '')

function readCache() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw)
    if (!parsed || !Array.isArray(parsed.rates) || parsed.rates.length === 0) {
      return null
    }
    return parsed
  } catch {
    return null
  }
}

function writeCache(snapshot) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(snapshot))
  } catch {
    /* ignore */
  }
}

/**
 * Loads the rate snapshot once, then refreshes in the background. The last
 * snapshot is painted immediately from localStorage so the phone shows numbers
 * even before the network answers.
 */
export function useRates() {
  const [snapshot, setSnapshot] = useState(readCache)
  const [status, setStatus] = useState(() => (snapshot ? 'stale' : 'loading'))
  const [error, setError] = useState(null)
  const [refreshing, setRefreshing] = useState(false)

  const snapshotRef = useRef(snapshot)
  const inFlight = useRef(null)

  useEffect(() => {
    snapshotRef.current = snapshot
  }, [snapshot])

  const load = useCallback(async () => {
    if (inFlight.current) return inFlight.current

    setRefreshing(true)
    const controller = new AbortController()
    const timer = setTimeout(() => controller.abort(), TIMEOUT_MS)

    const request = (async () => {
      try {
        const response = await fetch(`${API_BASE}/api/rates`, {
          headers: { Accept: 'application/json' },
          signal: controller.signal,
        })
        if (!response.ok) throw new Error(`HTTP ${response.status}`)

        const data = await response.json()
        if (!data || !Array.isArray(data.rates)) {
          throw new Error('Respuesta inválida')
        }

        snapshotRef.current = data
        setSnapshot(data)
        writeCache(data)
        setError(null)
        setStatus('ready')
      } catch (err) {
        const aborted = err?.name === 'AbortError'
        setError(
          aborted
            ? 'La consulta tardó demasiado.'
            : 'No se pudieron actualizar las tasas.',
        )
        setStatus(snapshotRef.current ? 'stale' : 'error')
      } finally {
        clearTimeout(timer)
        inFlight.current = null
        setRefreshing(false)
      }
    })()

    inFlight.current = request
    return request
  }, [])

  useEffect(() => {
    load()

    const interval = setInterval(load, REFRESH_MS)
    const onVisibility = () => {
      if (document.visibilityState === 'visible') load()
    }
    const onOnline = () => load()

    document.addEventListener('visibilitychange', onVisibility)
    window.addEventListener('online', onOnline)

    return () => {
      clearInterval(interval)
      document.removeEventListener('visibilitychange', onVisibility)
      window.removeEventListener('online', onOnline)
    }
  }, [load])

  return { snapshot, status, error, refreshing, refresh: load }
}
