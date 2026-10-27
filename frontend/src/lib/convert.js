export const CURRENCIES = {
  VES: { code: 'VES', symbol: 'Bs.', name: 'Bolívar' },
  USD: { code: 'USD', symbol: '$', name: 'Dólar' },
  EUR: { code: 'EUR', symbol: '€', name: 'Euro' },
}

const amountFormat = new Intl.NumberFormat('es-VE', {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})

const rateFormat = new Intl.NumberFormat('es-VE', {
  minimumFractionDigits: 2,
  maximumFractionDigits: 4,
})

const shortRateFormat = new Intl.NumberFormat('es-VE', {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})

const caracasTime = new Intl.DateTimeFormat('es-VE', {
  hour: '2-digit',
  minute: '2-digit',
  hour12: false,
  timeZone: 'America/Caracas',
})

export function symbolFor(currency) {
  return CURRENCIES[currency]?.symbol ?? currency
}

/** Keeps digits and decimal separators only, so paste/typing stays predictable. */
export function sanitizeAmount(raw) {
  const input = String(raw ?? '')
  let result = ''

  for (let i = 0; i < input.length; i += 1) {
    const char = input[i]
    if (char >= '0' && char <= '9') {
      result += char
      continue
    }
    if (char === '.' || char === ',') {
      // Drop separators that belong to a symbol prefix (e.g. "Bs. 1.234").
      const previous = input[i - 1]
      const previousIsDigit = previous >= '0' && previous <= '9'
      const previousIsSeparator = previous === '.' || previous === ','
      if (i === 0 || previousIsDigit || previousIsSeparator) {
        result += char
      }
    }
  }

  return result.slice(0, 18)
}

/**
 * Parses Venezuelan-style input. With one separator it is treated as decimal;
 * with a repeated separator, the last one is decimal and the rest is grouping.
 * Examples: "1.234,56" -> 1234.56, "1.234.567" -> 1234567, "0,5" -> 0.5.
 */
export function parseAmount(raw) {
  const input = sanitizeAmount(raw)
  if (!input) return NaN

  const lastComma = input.lastIndexOf(',')
  const lastDot = input.lastIndexOf('.')
  let normalized = input

  if (lastComma !== -1 && lastDot !== -1) {
    const decimal = lastComma > lastDot ? ',' : '.'
    const grouping = decimal === ',' ? '.' : ','
    normalized = input.split(grouping).join('').replace(decimal, '.')
  } else if (lastComma !== -1) {
    const parts = input.split(',')
    normalized = parts.length > 2 ? parts.join('') : input.replace(',', '.')
  } else if (lastDot !== -1) {
    const parts = input.split('.')
    normalized = parts.length > 2 ? parts.join('') : input
  }

  if (!normalized || normalized === '.') return NaN

  const value = Number(normalized)
  return Number.isFinite(value) ? value : NaN
}

export function formatAmount(value, currency) {
  if (!Number.isFinite(value)) return '—'
  return `${symbolFor(currency)} ${amountFormat.format(value)}`
}

export function formatRate(value) {
  if (!Number.isFinite(value)) return '—'
  return rateFormat.format(value)
}

export function formatPercent(value) {
  if (!Number.isFinite(value)) return '—'
  return `${shortRateFormat.format(value)}%`
}

export function formatEffectiveDate(value) {
  if (!value) return ''
  const [year, month, day] = String(value).split('-')
  if (!year || !month || !day) return value
  return `${day}/${month}/${year}`
}

export function formatMarketTime(iso) {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  return caracasTime.format(date)
}

export function formatRelative(iso) {
  if (!iso) return 'ahora'
  const then = new Date(iso).getTime()
  if (Number.isNaN(then)) return 'ahora'

  const minutes = Math.floor(Math.max(0, Date.now() - then) / 60000)
  if (minutes < 1) return 'hace unos segundos'
  if (minutes < 60) return `hace ${minutes} min`

  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `hace ${hours} h`

  return `hace ${Math.floor(hours / 24)} d`
}

export function brechaText(snapshot) {
  const value = snapshot?.brecha_pct
  if (!Number.isFinite(value)) return null
  return formatPercent(value)
}

function rateMeta(rate) {
  if (rate.kind === 'official' && rate.effective_date) {
    return `Vigente desde ${formatEffectiveDate(rate.effective_date)}`
  }
  if (rate.updated_at) {
    return `Actualizado ${formatMarketTime(rate.updated_at)}`
  }
  return ''
}

function rowFromRate(rate, result, currency, rateText) {
  return {
    id: rate.id,
    source: rate.source,
    kind: rate.kind,
    currency,
    value: rate.value,
    result,
    rateText,
    meta: rateMeta(rate),
  }
}

/**
 * Builds one row per applicable rate source for the selected pair.
 * Cross rates (USD <-> EUR) go through VES using the official BCV rates.
 */
export function buildRows(snapshot, { from, to, amount }) {
  if (!snapshot || !Array.isArray(snapshot.rates) || from === to) return []

  const rates = snapshot.rates.filter(
    (rate) => Number.isFinite(rate.value) && rate.value > 0,
  )
  const value = Number.isFinite(amount) ? amount : 0

  if (from === 'VES' || to === 'VES') {
    const foreign = from === 'VES' ? to : from
    return rates
      .filter((rate) => rate.currency === foreign)
      .map((rate) =>
        rowFromRate(
          rate,
          from === 'VES' ? value / rate.value : value * rate.value,
          to,
          `1 ${foreign} = ${formatRate(rate.value)} Bs.`,
        ),
      )
  }

  const usd = rates.find((rate) => rate.id === 'usd_bcv')
  const eur = rates.find((rate) => rate.id === 'eur_bcv')
  if (!usd || !eur) return []

  if (from === 'USD' && to === 'EUR') {
    const cross = usd.value / eur.value
    return [
      {
        id: 'cross_bcv',
        source: 'BCV (vía Bs.)',
        kind: 'official',
        currency: 'EUR',
        value: cross,
        result: value * cross,
        rateText: `1 USD = ${formatRate(cross)} EUR`,
        meta: rateMeta(usd),
      },
    ]
  }

  if (from === 'EUR' && to === 'USD') {
    const cross = eur.value / usd.value
    return [
      {
        id: 'cross_bcv',
        source: 'BCV (vía Bs.)',
        kind: 'official',
        currency: 'USD',
        value: cross,
        result: value * cross,
        rateText: `1 EUR = ${formatRate(cross)} USD`,
        meta: rateMeta(eur),
      },
    ]
  }

  return []
}

export function buildShareText({ amount, from, to, row }) {
  if (!row || !Number.isFinite(row.result)) return ''
  const meta = row.meta ? `, ${row.meta.toLowerCase()}` : ''
  return `${formatAmount(amount, from)} = ${formatAmount(row.result, to)} (${row.source}${meta})`
}
