import { describe, expect, it } from 'vitest'
import {
  brechaText,
  buildRows,
  buildShareText,
  formatAmount,
  formatEffectiveDate,
  formatMarketTime,
  formatRate,
  parseAmount,
  sanitizeAmount,
} from './convert'

const snapshot = {
  fetched_at: '2026-10-26T21:00:00Z',
  stale: false,
  brecha_pct: 13.24,
  rates: [
    {
      id: 'usd_bcv',
      currency: 'USD',
      source: 'BCV',
      kind: 'official',
      value: 886.2271,
      effective_date: '2026-10-23',
      updated_at: '2026-10-23T04:00:00Z',
    },
    {
      id: 'eur_bcv',
      currency: 'EUR',
      source: 'BCV',
      kind: 'official',
      value: 993.08836371,
      effective_date: '2026-10-23',
      updated_at: '2026-10-23T04:00:00Z',
    },
    {
      id: 'usd_paralelo',
      currency: 'USD',
      source: 'Paralelo',
      kind: 'market',
      value: 1003.61365,
      updated_at: '2026-10-26T21:01:05Z',
    },
  ],
}

describe('sanitizeAmount', () => {
  it('keeps digits and separators only', () => {
    expect(sanitizeAmount('Bs. 1.234,56')).toBe('1.234,56')
    expect(sanitizeAmount('12a3')).toBe('123')
  })

  it('handles nullish input', () => {
    expect(sanitizeAmount(null)).toBe('')
    expect(sanitizeAmount(undefined)).toBe('')
  })
})

describe('parseAmount', () => {
  it('parses comma decimals', () => {
    expect(parseAmount('0,5')).toBe(0.5)
    expect(parseAmount('1234,56')).toBe(1234.56)
  })

  it('parses mixed grouping and decimals', () => {
    expect(parseAmount('1.234,56')).toBe(1234.56)
    expect(parseAmount('1,234.56')).toBe(1234.56)
  })

  it('treats a single separator as decimal', () => {
    expect(parseAmount('1.5')).toBe(1.5)
    expect(parseAmount('1,5')).toBe(1.5)
  })

  it('treats repeated separators as grouping', () => {
    expect(parseAmount('1.234.567')).toBe(1234567)
    expect(parseAmount('1,234,567')).toBe(1234567)
  })

  it('returns NaN for empty or invalid input', () => {
    expect(Number.isNaN(parseAmount(''))).toBe(true)
    expect(Number.isNaN(parseAmount(',,'))).toBe(true)
  })
})

describe('formatting', () => {
  it('formats amounts with the es-VE locale and currency symbol', () => {
    expect(formatAmount(1000, 'VES')).toContain('1.000,00')
    expect(formatAmount(1000, 'VES').startsWith('Bs. ')).toBe(true)
    expect(formatAmount(1.128, 'USD').startsWith('$ ')).toBe(true)
    expect(formatAmount(0.8924, 'EUR').startsWith('€ ')).toBe(true)
  })

  it('formats rates with up to four decimals', () => {
    expect(formatRate(886.2271)).toBe('886,2271')
    expect(formatRate(993.0883)).toBe('993,0883')
  })

  it('formats dates and market times in Caracas time', () => {
    expect(formatEffectiveDate('2026-10-23')).toBe('23/10/2026')
    expect(formatMarketTime('2026-10-26T21:01:05Z')).toBe('17:01')
  })

  it('formats the brecha percentage', () => {
    expect(brechaText(snapshot)).toBe('13,24%')
    expect(brechaText({ brecha_pct: null })).toBeNull()
  })
})

describe('buildRows', () => {
  it('returns official and market rows for VES to USD', () => {
    const rows = buildRows(snapshot, { from: 'VES', to: 'USD', amount: 1000 })

    expect(rows).toHaveLength(2)
    expect(rows[0].id).toBe('usd_bcv')
    expect(rows[0].kind).toBe('official')
    expect(rows[0].result).toBeCloseTo(1000 / 886.2271, 6)
    expect(rows[0].rateText).toBe('1 USD = 886,2271 Bs.')
    expect(rows[0].meta).toBe('Vigente desde 23/10/2026')

    expect(rows[1].id).toBe('usd_paralelo')
    expect(rows[1].meta).toContain('Actualizado')
  })

  it('multiplies when converting USD to VES', () => {
    const rows = buildRows(snapshot, { from: 'USD', to: 'VES', amount: 2 })
    expect(rows[0].result).toBeCloseTo(1772.4542, 4)
  })

  it('returns only the BCV row for EUR', () => {
    const rows = buildRows(snapshot, { from: 'VES', to: 'EUR', amount: 1000 })
    expect(rows).toHaveLength(1)
    expect(rows[0].id).toBe('eur_bcv')
    expect(rows[0].result).toBeCloseTo(1000 / 993.08836371, 6)
  })

  it('crosses USD and EUR through VES', () => {
    const toEur = buildRows(snapshot, { from: 'USD', to: 'EUR', amount: 100 })
    expect(toEur).toHaveLength(1)
    expect(toEur[0].result).toBeCloseTo((100 * 886.2271) / 993.08836371, 6)
    expect(toEur[0].rateText).toMatch(/^1 USD = 0,89\d\d EUR$/)

    const toUsd = buildRows(snapshot, { from: 'EUR', to: 'USD', amount: 100 })
    expect(toUsd[0].result).toBeCloseTo((100 * 993.08836371) / 886.2271, 6)
  })

  it('returns no rows for invalid input', () => {
    expect(buildRows(null, { from: 'VES', to: 'USD', amount: 1 })).toEqual([])
    expect(buildRows(snapshot, { from: 'USD', to: 'USD', amount: 1 })).toEqual([])
    expect(buildRows({ rates: [] }, { from: 'VES', to: 'USD', amount: 1 })).toEqual([])
  })
})

describe('buildShareText', () => {
  it('summarises the conversion', () => {
    const rows = buildRows(snapshot, { from: 'VES', to: 'USD', amount: 1000 })
    const text = buildShareText({ amount: 1000, from: 'VES', to: 'USD', row: rows[0] })
    expect(text).toContain('Bs. 1.000,00 = $ 1,13')
    expect(text).toContain('BCV')
    expect(text).toContain('vigente desde 23/10/2026')
  })

  it('returns an empty string without a row', () => {
    expect(buildShareText({ amount: 1, from: 'VES', to: 'USD', row: null })).toBe('')
  })
})
