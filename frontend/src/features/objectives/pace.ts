import type { ObjectiveStatus } from '@/types/work'

const DAY = 86_400_000
const utc = (d: string) => Date.parse(`${d}T00:00:00Z`)

/** Today in the browser's time zone, as YYYY-MM-DD. */
export function today(now = new Date()) {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`
}

/** Share of a period gone by, in whole days before today: 0 to 100 (spec 026, RF-21). */
export function elapsed(start: string, end: string, day = today()) {
  const total = (utc(end) - utc(start)) / DAY + 1
  const gone = (utc(day) - utc(start)) / DAY
  return Math.round((Math.min(total, Math.max(0, gone)) / total) * 100)
}

/** Only an active objective has a pace: behind is 0 when it keeps up (RF-22). */
export function pace(o: { status: ObjectiveStatus; progress: number; period_start: string; period_end: string }, day = today()) {
  if (o.status !== 'activo') return null
  const gone = elapsed(o.period_start, o.period_end, day)
  return { elapsed: gone, behind: Math.max(0, gone - o.progress) }
}

export const formatDay = (day: string, locale: string) =>
  new Intl.DateTimeFormat(locale, { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' }).format(utc(day))

export const formatPeriod = (start: string, end: string, locale: string) => `${formatDay(start, locale)} – ${formatDay(end, locale)}`
