import { describe, expect, it } from 'vitest'
import { elapsed, pace, today } from './pace'

const o = { status: 'activo' as const, progress: 40, period_start: '2026-01-01', period_end: '2026-01-10' }

describe('ritmo de un objetivo (spec 026, RF-21, RF-22)', () => {
  it('cuenta los días completos anteriores a hoy y no sale de 0 a 100', () => {
    expect(elapsed('2026-01-01', '2026-01-10', '2026-01-01')).toBe(0)
    expect(elapsed('2026-01-01', '2026-01-10', '2026-01-06')).toBe(50)
    expect(elapsed('2026-01-01', '2026-01-10', '2025-12-01')).toBe(0)
    expect(elapsed('2026-01-01', '2026-01-10', '2026-02-01')).toBe(100)
    expect(elapsed('2026-01-01', '2026-01-01', '2026-01-02')).toBe(100)
  })
  it('dice cuántos puntos va por detrás, solo si está activo', () => {
    expect(pace(o, '2026-01-06')).toEqual({ elapsed: 50, behind: 10 })
    expect(pace(o, '2026-01-05')).toEqual({ elapsed: 40, behind: 0 })
    expect(pace({ ...o, status: 'borrador' }, '2026-01-06')).toBeNull()
  })
  it('toma hoy de la zona horaria del navegador', () => {
    expect(today(new Date(2026, 0, 5, 23, 59))).toBe('2026-01-05')
  })
})
