/** ISO date (YYYY-MM-DD) in local timezone — avoids UTC shift from toISOString(). */
export function localIsoDate(d) {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

const STATUS_MAP = {
  draft: 'inquiry',
  pending: 'review',
  review: 'review',
  confirmed: 'confirmed',
  in_progress: 'in_progress',
  done: 'done',
  cancelled: 'done',
}

export function kanbanColumnFor(event) {
  if (!event) return 'inquiry'
  const label = (event.status_label || '').toLowerCase()
  if (label.includes('quote sent')) return 'quote_sent'
  if (event.materials_status === 'pending' || label.includes('materials')) return 'materials_review'
  return STATUS_MAP[event.status] || event.status || 'inquiry'
}

export function statusBadgeLabel(event) {
  if (!event) return ''
  const label = (event.status_label || '').trim()
  if (label) return label
  const map = {
    draft: 'Inquiry',
    pending: 'Review',
    review: 'Review',
    confirmed: 'Confirmed',
    in_progress: 'In Progress',
    done: 'Done',
    cancelled: 'Cancelled',
  }
  if (event.materials_status === 'pending') return 'Materials Review'
  return map[event.status] || event.status || ''
}

export function statusBadgeClass(event) {
  const label = statusBadgeLabel(event).toLowerCase()
  if (label.includes('quote')) return 'badge-pending'
  if (label.includes('confirm') || label.includes('progress')) return 'badge-available'
  if (label.includes('inquiry') || label.includes('draft')) return 'badge-low'
  if (label.includes('done')) return 'badge-medium'
  return 'badge-medium'
}

export function blockStatusClass(status) {
  const s = (status || '').toLowerCase()
  if (s === 'draft') return 'block-draft'
  if (s === 'pending' || s === 'review') return 'block-pending'
  if (s === 'confirmed') return 'block-confirmed'
  if (s === 'in_progress') return 'block-in_progress'
  if (s === 'done') return 'block-done'
  return 'block-draft'
}

export function formatSlotSummary(event, t) {
  if (!event) return ''
  const date = event.first_slot_date || event.start_date?.slice(0, 10)
  const label = event.first_slot_label
  if (date && label) return `${date} · ${label}`
  if (date) return date
  return ''
}

export function sortEventsBySlotDate(events) {
  return [...events].sort((a, b) => {
    const da = a.first_slot_date || a.start_date?.slice(0, 10) || '9999-99-99'
    const db = b.first_slot_date || b.start_date?.slice(0, 10) || '9999-99-99'
    if (da === db) return (a.id || 0) - (b.id || 0)
    return da.localeCompare(db)
  })
}

export function matchesEventSearch(event, query) {
  if (!query) return true
  const q = query.toLowerCase()
  return (
    (event.name || '').toLowerCase().includes(q) ||
    (event.ref_number || '').toLowerCase().includes(q) ||
    (event.client_name || '').toLowerCase().includes(q)
  )
}

export function calendarStatusGroup(block) {
  const status = (block?.status || '').toLowerCase()
  const label = (block?.status_label || '').toLowerCase()
  if (status === 'draft') return 'inquiry'
  if (status === 'pending' || status === 'review' || label.includes('quote')) return 'review'
  if (status === 'confirmed') return 'confirmed'
  if (status === 'in_progress') return 'in_progress'
  if (status === 'done') return 'done'
  return 'inquiry'
}

export function mondayWeekDays(weekOffset = 0, numDays = 6) {
  const now = new Date()
  const start = new Date(now)
  const day = start.getDay()
  const diff = day === 0 ? -6 : 1 - day
  start.setDate(start.getDate() + diff + weekOffset * 7)
  start.setHours(0, 0, 0, 0)

  const days = []
  for (let i = 0; i < numDays; i++) {
    const d = new Date(start)
    d.setDate(start.getDate() + i)
    const iso = localIsoDate(d)
    days.push({
      iso,
      date: d.getDate(),
      isToday: iso === localIsoDate(now),
    })
  }
  return days
}

/** Mon–Sat week containing the given ISO date. */
export function mondayWeekContaining(isoDate) {
  const d = new Date(isoDate + 'T12:00:00')
  const day = d.getDay()
  const diff = day === 0 ? -6 : 1 - day
  const monday = new Date(d)
  monday.setDate(d.getDate() + diff)
  const saturday = new Date(monday)
  saturday.setDate(monday.getDate() + 5)
  return {
    from: localIsoDate(monday),
    to: localIsoDate(saturday),
  }
}

/** Default visible range: current Mon + 13 days (2 weeks). */
export function defaultCalendarRange() {
  const days = mondayWeekDays(0, 14)
  return { from: days[0].iso, to: days[days.length - 1].iso }
}

/** Inclusive list of calendar day objects between from and to. */
export function calendarDays(from, to) {
  if (!from || !to || from > to) return []
  const now = new Date()
  const todayIso = localIsoDate(now)
  const days = []
  const cur = new Date(from + 'T12:00:00')
  const end = new Date(to + 'T12:00:00')
  while (cur <= end) {
    const iso = localIsoDate(cur)
    days.push({
      iso,
      date: cur.getDate(),
      isToday: iso === todayIso,
    })
    cur.setDate(cur.getDate() + 1)
  }
  return days
}

export function shiftIsoDate(iso, deltaDays) {
  const d = new Date(iso + 'T12:00:00')
  d.setDate(d.getDate() + deltaDays)
  return localIsoDate(d)
}

export function eventFirstDate(event) {
  if (!event) return ''
  return event.first_slot_date || event.start_date?.slice(0, 10) || ''
}

export function daysBetween(from, to) {
  if (!from || !to) return 0
  const a = new Date(from + 'T12:00:00')
  const b = new Date(to + 'T12:00:00')
  return Math.round((b - a) / 86400000) + 1
}
