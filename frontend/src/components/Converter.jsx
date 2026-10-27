import { CURRENCIES, sanitizeAmount, symbolFor } from '../lib/convert'
import { SwapIcon } from './Icons'

const OPTIONS = Object.values(CURRENCIES)

export default function Converter({
  amount,
  onAmountChange,
  from,
  to,
  onFromChange,
  onToChange,
  onSwap,
  inputRef,
  brecha,
}) {
  return (
    <section className="converter" aria-label="Conversión">
      <label className="field">
        <span className="field__label">Monto</span>
        <span className="field__control">
          <span className="field__prefix">{symbolFor(from)}</span>
          <input
            ref={inputRef}
            className="field__input field__input--amount"
            type="text"
            inputMode="decimal"
            autoComplete="off"
            enterKeyHint="done"
            spellCheck="false"
            placeholder="0,00"
            value={amount}
            onChange={(event) => onAmountChange(sanitizeAmount(event.target.value))}
            aria-label="Monto a convertir"
          />
        </span>
      </label>

      <div className="pair">
        <label className="pair__field">
          <span className="field__label">De · {CURRENCIES[from].name}</span>
          <select
            className="pair__select"
            value={from}
            onChange={(event) => onFromChange(event.target.value)}
            aria-label="Moneda de origen"
          >
            {OPTIONS.map((currency) => (
              <option key={currency.code} value={currency.code}>
                {currency.code}
              </option>
            ))}
          </select>
        </label>

        <button
          type="button"
          className="swap"
          onClick={onSwap}
          aria-label="Invertir monedas"
          title="Invertir monedas"
        >
          <SwapIcon />
        </button>

        <label className="pair__field">
          <span className="field__label">A · {CURRENCIES[to].name}</span>
          <select
            className="pair__select"
            value={to}
            onChange={(event) => onToChange(event.target.value)}
            aria-label="Moneda de destino"
          >
            {OPTIONS.map((currency) => (
              <option key={currency.code} value={currency.code}>
                {currency.code}
              </option>
            ))}
          </select>
        </label>
      </div>

      {brecha && (
        <p className="converter__brecha">
          <span>Brecha BCV vs paralelo</span>
          <strong>{brecha}</strong>
        </p>
      )}
    </section>
  )
}
