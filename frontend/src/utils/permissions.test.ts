import { describe, expect, it } from 'vitest'
import { canExportPdf } from './permissions'

describe('canExportPdf', () => {
  it('allows operation role to export', () => {
    expect(canExportPdf('operation')).toBe(true)
  })

  it('denies cs role from exporting', () => {
    expect(canExportPdf('cs')).toBe(false)
  })

  it('denies unauthenticated users', () => {
    expect(canExportPdf(null)).toBe(false)
  })
})
