import {
  emptyApplication,
  ENTITY_TYPE_SQ,
  SERVICE_CATEGORY_SQ,
  getDocFieldKeys,
} from '../constants/applicationForm.js'

const SECTION_KEYS = [
  { key: 'aplikim_per', titleKey: 'application.section1', fields: Object.keys(emptyApplication().aplikim_per) },
  { key: 'informacioni_i_aplikantit', titleKey: 'application.section2', fields: Object.keys(emptyApplication().informacioni_i_aplikantit) },
  { key: 'oferta_juaj', titleKey: 'application.section3', fields: ['oferta_juaj_per_m2_eur', 'qira_mujore_sipas_ofertes', 'kategoria_e_sherbimit'] },
]

/** @returns {{ type: 'rental_application', data: object } | { type: 'plain_text', text: string }} */
export function parseApplication(specialRequirements) {
  const raw = (specialRequirements || '').trim()
  if (!raw.startsWith('{')) {
    return { type: 'plain_text', text: raw }
  }
  try {
    const data = JSON.parse(raw)
    if (data?.aplikim_per && data?.informacioni_i_aplikantit) {
      return { type: 'rental_application', data }
    }
  } catch {
    /* fall through */
  }
  return { type: 'plain_text', text: raw }
}

export function applicationFieldLabel(fieldKey, t) {
  const ofertaKey = fieldKey === 'kategoria_e_sherbimit' ? 'kategoria_e_sherbimit_oferte' : fieldKey
  const label = t(`application.fields.${ofertaKey}`, fieldKey.replace(/_/g, ' '))
  return label
}

export function formatEntityType(val) {
  return ENTITY_TYPE_SQ[val] || val || '—'
}

export function formatServiceCategory(val) {
  return SERVICE_CATEGORY_SQ[val] || val || '—'
}

export function formatFieldValue(fieldKey, val) {
  if (val == null || String(val).trim() === '') return '—'
  if (fieldKey === 'lloji_i_entitetit') return formatEntityType(val)
  if (fieldKey === 'kategoria_e_sherbimit') return formatServiceCategory(val)
  if (fieldKey === 'pajtimi_me_kushtet_dhe_termat') return val ? '✓' : '—'
  return String(val)
}

export function applicationSections(data, t) {
  const sections = SECTION_KEYS.map(({ key, titleKey, fields }) => ({
    id: key,
    title: t(titleKey),
    rows: fields
      .map((f) => ({
        key: f,
        label: applicationFieldLabel(f, t),
        value: formatFieldValue(f, data[key]?.[f]),
      }))
      .filter((r) => r.value !== '—'),
  })).filter((s) => s.rows.length > 0)

  const docs = data.dokumentet_e_duhura || {}
  const docRows = getDocFieldKeys()
    .map((k) => ({
      key: k,
      label: t(`application.docs.${k}`, k.replace(/_/g, ' ')),
      value: docs[k] ? String(docs[k]) : '',
    }))
    .filter((r) => r.value)

  if (docRows.length) {
    sections.push({ id: 'dokumentet_e_duhura', title: t('application.section4'), rows: docRows })
  }

  return sections
}

export function applicantFromApplication(data) {
  const i = data?.informacioni_i_aplikantit || {}
  return {
    name: i.subjekti || '',
    email: i.email || '',
    phone: i.telefon || '',
    nipt: i.nipt || '',
    address: i.adresa || '',
    city: i.qyteti || '',
    entityType: i.lloji_i_entitetit || '',
    employees: i.numri_i_punonjesve || '',
  }
}
