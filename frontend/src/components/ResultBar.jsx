import { formatAmount } from '../lib/convert'
import { CheckIcon, CopyIcon } from './Icons'

export default function ResultBar({ result, to, copyState, onCopy }) {
  const hasResult = Boolean(result) && Number.isFinite(result.result)

  let meta = 'Ingresa un monto para convertir'
  if (hasResult) {
    meta = result.meta
  }
  if (copyState === 'copied') {
    meta = 'Copiado al portapapeles'
  } else if (copyState === 'error') {
    meta = 'No se pudo copiar'
  }

  return (
    <div className={`result${hasResult ? '' : ' result--empty'}`}>
      <div className="result__text" role="status" aria-live="polite" aria-atomic="true">
        <span className="result__label">
          {hasResult ? result.source : 'Resultado'}
        </span>
        <span className="result__value">
          {hasResult ? formatAmount(result.result, to) : '—'}
        </span>
        <span className="result__meta">{meta}</span>
      </div>

      <button
        type="button"
        className="icon-btn result__copy"
        onClick={onCopy}
        disabled={!hasResult}
        aria-label={copyState === 'copied' ? 'Resultado copiado' : 'Copiar resultado'}
        title="Copiar resultado"
      >
        {copyState === 'copied' ? <CheckIcon /> : <CopyIcon />}
      </button>
    </div>
  )
}
