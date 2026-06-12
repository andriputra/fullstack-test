import { describe, expect, it } from 'vitest'
import { formatCurrency, formatDate, statusLabel } from './format'

describe('format utilities', () => {
  it('formats currency in IDR', () => {
    const formatted = formatCurrency(1500000)
    expect(formatted).toMatch(/Rp|IDR/)
    expect(formatted.replace(/\D/g, '')).toContain('1500000')
  })

  it('formats date strings', () => {
    const formatted = formatDate('2024-06-01T10:30:00Z')
    expect(formatted.length).toBeGreaterThan(0)
  })

  it('capitalizes status labels', () => {
    expect(statusLabel('completed')).toBe('Completed')
    expect(statusLabel('failed')).toBe('Failed')
  })
})
