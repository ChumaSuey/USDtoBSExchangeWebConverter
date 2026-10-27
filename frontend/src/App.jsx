import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import Controls from './components/Controls'
import Converter from './components/Converter'
import Notice from './components/Notice'
import RateRow from './components/RateRow'
import RateStrip from './components/RateStrip'
import ResultBar from './components/ResultBar'
import {
  MoonIcon,
  PhoneIcon,
  RefreshIcon,
  SunIcon,
  SwapIcon,
} from './components/Icons'
import { usePersistentState } from './hooks/usePersistentState'
import { useRates } from './hooks/useRates'
import { useTheme } from './hooks/useTheme'
import { copyText } from './lib/clipboard'
import {
  buildRows,
  buildShareText,
  brechaText,
  formatRelative,
  parseAmount,
} from './lib/convert'
import './App.css'

const CURRENCY_CODES = ['VES', 'USD', 'EUR']
const PAIR_KEY = 'cambio-pair-v1'
const AMOUNT_KEY = 'cambio-amount-v1'
const PHONE_KEY = 'cambio-phone-mode'

// The Binance P2P source is not wired yet. Keep its slot visible so the layout
// is final; set VITE_P2P_PLACEHOLDER=false to hide it until then.
const SHOW_P2P_PLACEHOLDER = import.meta.env.VITE_P2P_PLACEHOLDER !== 'false'

function normalizePair(pair) {
  const from = CURRENCY_CODES.includes(pair?.from) ? pair.from : 'VES'
  let to = CURRENCY_CODES.includes(pair?.to) ? pair.to : 'USD'
  if (to === from) {
    to = from === 'VES' ? 'USD' : 'VES'
  }
  return { from, to }
}

export default function App() {
  const { theme, toggleTheme } = useTheme()
  const [phoneMode, setPhoneMode] = usePersistentState(PHONE_KEY, false)
  const { snapshot, status, error, refreshing, refresh } = useRates()
  const [storedPair, setPair] = usePersistentState(PAIR_KEY, {
    from: 'VES',
    to: 'USD',
  })
  const [amount, setAmount] = usePersistentState(AMOUNT_KEY, '1000')

  const [primaryId, setPrimaryId] = useState(null)
  const [copyState, setCopyState] = useState(null)
  const amountRef = useRef(null)

  const { from, to } = normalizePair(storedPair)

  const parsedAmount = parseAmount(amount)
  const validAmount = Number.isFinite(parsedAmount) && parsedAmount > 0

  const rows = useMemo(
    () =>
      validAmount
        ? buildRows(snapshot, { from, to, amount: parsedAmount })
        : [],
    [snapshot, from, to, validAmount, parsedAmount],
  )

  const primary = rows.find((row) => row.id === primaryId) ?? rows[0] ?? null

  useEffect(() => {
    if (!copyState) return
    const timer = setTimeout(() => setCopyState(null), 2200)
    return () => clearTimeout(timer)
  }, [copyState])

  useEffect(() => {
    if (window.matchMedia('(min-width: 720px)').matches) {
      amountRef.current?.focus()
      amountRef.current?.select()
    }
  }, [])

  const swap = useCallback(() => {
    setPair({ from: to, to: from })
  }, [from, to, setPair])

  const changeFrom = useCallback(
    (next) => {
      if (next === to) {
        setPair({ from: next, to: from })
      } else {
        setPair({ from: next, to })
      }
    },
    [from, to, setPair],
  )

  const changeTo = useCallback(
    (next) => {
      if (next === from) {
        setPair({ from: to, to: next })
      } else {
        setPair({ from, to: next })
      }
    },
    [from, to, setPair],
  )

  const handleCopy = useCallback(async () => {
    if (!primary || !validAmount) return
    const text = buildShareText({
      amount: parsedAmount,
      from,
      to,
      row: primary,
    })
    const ok = await copyText(text)
    setCopyState({ id: primary.id, status: ok ? 'copied' : 'error' })
  }, [primary, parsedAmount, from, to, validAmount])

  const handleShare = useCallback(async () => {
    if (!primary || !validAmount) return

    const text = buildShareText({
      amount: parsedAmount,
      from,
      to,
      row: primary,
    })
    const url = window.location.origin

    if (navigator.share) {
      try {
        await navigator.share({ title: 'Conversor BCV', text, url })
        return
      } catch (err) {
        if (err?.name === 'AbortError') return
      }
    }

    window.open(
      `https://wa.me/?text=${encodeURIComponent(`${text} ${url}`)}`,
      '_blank',
      'noopener,noreferrer',
    )
  }, [primary, parsedAmount, from, to, validAmount])

  const handleReset = useCallback(() => {
    setAmount('')
    setPrimaryId(null)
    amountRef.current?.focus()
  }, [setAmount])

  useEffect(() => {
    const onKeyDown = (event) => {
      if (event.ctrlKey || event.metaKey || event.altKey) return

      const target = event.target
      const isTyping =
        target instanceof HTMLElement &&
        (target.tagName === 'INPUT' ||
          target.tagName === 'SELECT' ||
          target.tagName === 'TEXTAREA' ||
          target.isContentEditable)
      if (isTyping) return

      const key = event.key.toLowerCase()
      if (key === '/') {
        event.preventDefault()
        amountRef.current?.focus()
        amountRef.current?.select()
      } else if (key === 's') {
        event.preventDefault()
        swap()
      } else if (key === 'c') {
        event.preventDefault()
        handleCopy()
      } else if (event.key === 'Escape') {
        event.preventDefault()
        handleReset()
      }
    }

    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [swap, handleCopy, handleReset])

  const showP2P = SHOW_P2P_PLACEHOLDER && (from === 'USD' || to === 'USD')
  const showStaleNotice = status !== 'error' && (status === 'stale' || snapshot?.stale)

  let emptyMessage = 'Ingresa un monto para convertir.'
  if (!snapshot) {
    emptyMessage = 'Cargando tasas…'
  } else if (validAmount) {
    emptyMessage = 'No hay tasas disponibles para este par.'
  }

  return (
    <div className={`app${phoneMode ? ' app--phone' : ''}`}>
      <header className="app__header">
        <div className="brand">
          <span className="brand__mark" aria-hidden="true">
            <SwapIcon />
          </span>
          <div className="brand__text">
            <h1 className="brand__name">Conversor BCV</h1>
            <p className="brand__sub">Bolívares · tasas del día</p>
          </div>
        </div>

        <div className="app__actions">
          <button
            type="button"
            className={`icon-btn icon-btn--phone${phoneMode ? ' is-active' : ''}`}
            onClick={() => setPhoneMode((value) => !value)}
            aria-pressed={phoneMode}
            aria-label="Vista móvil"
            title="Vista móvil"
          >
            <PhoneIcon />
          </button>
          <button
            type="button"
            className="icon-btn"
            onClick={refresh}
            aria-label="Actualizar tasas"
            title="Actualizar tasas"
          >
            <RefreshIcon spinning={refreshing} />
          </button>
          <button
            type="button"
            className="icon-btn"
            onClick={toggleTheme}
            aria-label={
              theme === 'dark' ? 'Activar tema claro' : 'Activar tema oscuro'
            }
            title={theme === 'dark' ? 'Tema claro' : 'Tema oscuro'}
          >
            {theme === 'dark' ? <SunIcon /> : <MoonIcon />}
          </button>
        </div>
      </header>

      <main className="app__main">
        <RateStrip
          snapshot={snapshot}
          onPick={(currency) => setPair({ from: 'VES', to: currency })}
        />

        <Converter
          amount={amount}
          onAmountChange={setAmount}
          from={from}
          to={to}
          onFromChange={changeFrom}
          onToChange={changeTo}
          onSwap={swap}
          inputRef={amountRef}
          brecha={brechaText(snapshot)}
        />

        {status === 'error' && (
          <Notice
            tone="error"
            action={
              <button type="button" className="notice__action" onClick={refresh}>
                Reintentar
              </button>
            }
          >
            {error || 'No se pudieron cargar las tasas.'}
          </Notice>
        )}

        {showStaleNotice && (
          <Notice
            tone="warn"
            action={
              <button type="button" className="notice__action" onClick={refresh}>
                Reintentar
              </button>
            }
          >
            Mostrando las últimas tasas guardadas.
          </Notice>
        )}

        <section className="results" aria-label="Resultados">
          <div className="results__head">
            <h2 className="results__title">Resultados</h2>
            <span className="results__age">
              {snapshot
                ? `Actualizado ${formatRelative(snapshot.fetched_at)}`
                : 'Cargando tasas…'}
            </span>
          </div>

          {rows.length > 0 ? (
            <div className="results__list">
              {rows.map((row) => (
                <RateRow
                  key={row.id}
                  row={row}
                  active={row.id === primary?.id}
                  onSelect={setPrimaryId}
                />
              ))}

              {showP2P && (
                <div
                  className="rate-row rate-row--pending"
                  aria-disabled="true"
                >
                  <span className="rate-row__top">
                    <span className="rate-row__source">USDT P2P</span>
                    <span className="rate-row__tag">En integración</span>
                  </span>
                  <span className="rate-row__bottom">
                    <span>Binance P2P</span>
                    <span className="rate-row__meta">Próximamente</span>
                  </span>
                </div>
              )}
            </div>
          ) : (
            <p className="results__empty">{emptyMessage}</p>
          )}
        </section>

        {!phoneMode && (
          <p className="hint">
            Atajos: <kbd>/</kbd> monto · <kbd>S</kbd> invertir · <kbd>C</kbd>{' '}
            copiar · <kbd>Esc</kbd> limpiar
          </p>
        )}

        <p className="credit">by Absolute Quantum (Chuma, Nepta)</p>
      </main>

      <footer className="app__footer">
        <ResultBar
          result={primary}
          to={to}
          copyState={
            copyState && copyState.id === primary?.id ? copyState.status : 'idle'
          }
          onCopy={handleCopy}
        />
        <Controls
          canShare={Boolean(primary) && validAmount}
          onReset={handleReset}
          onShare={handleShare}
        />
      </footer>
    </div>
  )
}
