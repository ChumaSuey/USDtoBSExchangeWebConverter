import {
  formatEffectiveDate,
  formatMarketTime,
  formatRate,
} from '../lib/convert'

function rateChipMeta(rate) {
  if (rate.kind === 'official' && rate.effective_date) {
    return `Vigente ${formatEffectiveDate(rate.effective_date).slice(0, 5)}`
  }
  if (rate.updated_at) {
    return `Act. ${formatMarketTime(rate.updated_at)}`
  }
  return ''
}

export default function RateStrip({ snapshot, onPick }) {
  if (!snapshot) {
    return (
      <div className="rate-strip rate-strip--loading" aria-hidden="true">
        <span className="rate-chip rate-chip--skeleton" />
        <span className="rate-chip rate-chip--skeleton" />
        <span className="rate-chip rate-chip--skeleton" />
      </div>
    )
  }

  const official = snapshot.rates.filter((rate) => rate.kind === 'official')
  const market = snapshot.rates.filter(
    (rate) => rate.kind === 'market' && rate.currency === 'USD',
  )

  return (
    <section className="rate-strip" aria-label="Tasas del día">
      {[...official, ...market].map((rate) => (
        <button
          key={rate.id}
          type="button"
          className="rate-chip"
          onClick={() => onPick(rate.currency)}
          aria-label={`Convertir de VES a ${rate.currency} con la tasa ${rate.source}`}
        >
          <span className="rate-chip__label">
            {rate.source} {rate.currency}
          </span>
          <span className="rate-chip__value">{formatRate(rate.value)}</span>
          <span className="rate-chip__meta">{rateChipMeta(rate)}</span>
        </button>
      ))}
    </section>
  )
}
