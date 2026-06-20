import { stageKeyFromStatus, stageKeyFromTracking, STATUS_STAGE_KEYS } from '../constants/applicationForm'

export function localizedStage(t, status) {
  const key = typeof status === 'object' ? stageKeyFromTracking(status) : stageKeyFromStatus(status)
  return t(`tracking.stages.${key}`)
}

export function localizedStageMessage(t, status) {
  const key = typeof status === 'object' ? stageKeyFromTracking(status) : stageKeyFromStatus(status)
  return t(`tracking.messages.${key}`, t('tracking.messages.default'))
}

export function localizedAdminStatus(t, status) {
  return t(`admin.statuses.${status}`, status)
}

export function timeAgo(t, iso) {
  if (!iso) return ''
  const diff = Date.now() - new Date(iso).getTime()
  const mins = Math.floor(diff / 60000)
  if (mins < 1) return t('common.justNow')
  if (mins < 60) return t('common.minutesAgo', { n: mins })
  const hrs = Math.floor(mins / 60)
  if (hrs < 24) return t('common.hoursAgo', { n: hrs })
  return t('common.daysAgo', { n: Math.floor(hrs / 24) })
}

export const TRACKING_STAGE_ORDER = ['inquiry', 'review', 'quoteSent', 'confirmed', 'inProgress', 'done']

export function trackingStages(t, currentStatus) {
  const currentKey = typeof currentStatus === 'object'
    ? stageKeyFromTracking(currentStatus)
    : (STATUS_STAGE_KEYS[currentStatus] || stageKeyFromStatus(currentStatus))
  const currentIdx = TRACKING_STAGE_ORDER.indexOf(currentKey)
  return TRACKING_STAGE_ORDER.map((key, i) => ({
    key,
    label: t(`tracking.stages.${key}`),
    done: currentIdx >= 0 ? i < currentIdx : false,
    current: i === currentIdx,
  }))
}
