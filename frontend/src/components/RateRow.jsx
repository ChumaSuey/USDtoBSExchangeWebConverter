import { formatAmount } from '../lib/convert'

export default function RateRow({ row, active, onSelect }) {
  return (
    <button
      type="button"
      className={`rate-row${active ? ' is-active' : ''}`}
      onClick={() => onSelect(row.id)}
      aria-pressed={active}
    >
      <span className="rate-row__top">
        <span className="rate-row__source">{row.source}</span>
        <span className="rate-row__amount">
          {formatAmount(row.result, row.currency)}
        </span>
      </span>
      <span className="rate-row__bottom">
        <span>{row.rateText}</span>
        <span className="rate-row__meta">{row.meta}</span>
      </span>
    </button>
  )
}
