/** Status code → tracking stage key */
export const STATUS_STAGE_KEYS = {
  draft: 'inquiry',
  pending: 'review',
  review: 'review',
  quote_sent: 'quoteSent',
  confirmed: 'confirmed',
  in_progress: 'inProgress',
  done: 'done',
  cancelled: 'cancelled',
}

export function stageKeyFromStatus(status) {
  return STATUS_STAGE_KEYS[status] || 'inquiry'
}

/** Resolve stage from API payload (status + status_label / stage). */
export function stageKeyFromTracking(data) {
  if (!data) return 'inquiry'
  const label = String(data.status_label || data.stage || '').toLowerCase()
  if (label.includes('quote sent')) return 'quoteSent'
  return stageKeyFromStatus(data.status)
}

/** Entity type keys — Albanian values stored in DB */
export const ENTITY_TYPE_KEYS = ['shpk', 'sha', 'individual', 'nonprofit', 'public', 'other']

export const ENTITY_TYPE_SQ = {
  shpk: 'Shoqëri me përgjegjësi të kufizuar (SHPK)',
  sha: 'Shoqëri aksionare (SHA)',
  individual: 'Biznes individual',
  nonprofit: 'Organizatë jo-fitimprurëse',
  public: 'Institucion publik',
  other: 'Tjetër',
}

export const SERVICE_CATEGORY_KEYS = ['event', 'office', 'exhibition', 'retail', 'longterm', 'other']

export const SERVICE_CATEGORY_SQ = {
  event: 'Qira hapësire (event)',
  office: 'Qira hapësire (zyre)',
  exhibition: 'Qira hapësire (shfaqje/exhibition)',
  retail: 'Qira hapësire (retail)',
  longterm: 'Qira afatgjatë',
  other: 'Tjetër',
}

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
const NIPT_RE = /^[A-Z]\d{8}[A-Z]$/i

function req(val, label, t) {
  if (val == null || String(val).trim() === '') return t('application.validation.required', { field: label })
  return ''
}

function num(val, label, t) {
  if (val == null || String(val).trim() === '') return t('application.validation.required', { field: label })
  const n = Number(String(val).replace(',', '.'))
  if (Number.isNaN(n) || n < 0) return t('application.validation.invalidNumber', { field: label })
  return ''
}

function year(val, label, t) {
  const err = req(val, label, t)
  if (err) return err
  const y = parseInt(String(val), 10)
  const now = new Date().getFullYear()
  if (Number.isNaN(y) || y < 1800 || y > now) return t('application.validation.invalidYear', { field: label })
  return ''
}

/** Default Albanian rental application payload (stored in event special_requirements). */
export function emptyApplication() {
  return {
    aplikim_per: {
      emertimi_i_ambjentit: '',
      pozicionimi: '',
      kategoria_e_sherbimit: '',
      siperfaqja: '',
      planimetria: '',
    },
    informacioni_i_aplikantit: {
      subjekti: '',
      nipt: '',
      adresa: '',
      qyteti: '',
      lloji_i_entitetit: '',
      viti_i_themelimit: '',
      xhiro_vjetore: '',
      numri_i_punonjesve: '',
      email: '',
      telefon: '',
    },
    oferta_juaj: {
      oferta_juaj_per_m2_eur: '',
      qira_mujore_sipas_ofertes: '',
      kategoria_e_sherbimit: '',
    },
    dokumentet_e_duhura: {
      profili_i_kompanise: '',
      ekstrakt_qkb: '',
      certifikate_e_nr_te_punonjesve: '',
      vertetim_i_mosdenimit: '',
      vertetim_per_mungese_padish: '',
      vertetim_qe_kompania_nuk_eshte_proces_likujdimi: '',
      vertetim_qe_kompania_s_ka_detyrime_taksash: '',
      pasqyrat_financiare: '',
      oferta_financiare: '',
      koncepti: '',
      dokumente_te_tjera: '',
    },
    pajtimi_me_kushtet_dhe_termat: false,
  }
}

export function getDocFieldKeys() {
  return Object.keys(emptyApplication().dokumentet_e_duhura)
}

/** Returns { valid, errors: { 'section.field': message } } */
export function validateApplication(app, t) {
  const errors = {}
  const set = (path, msg) => {
    if (msg) errors[path] = msg
  }

  const a = app.aplikim_per
  set('aplikim_per.emertimi_i_ambjentit', req(a.emertimi_i_ambjentit, t('application.fields.emertimi_i_ambjentit'), t))
  set('aplikim_per.pozicionimi', req(a.pozicionimi, t('application.fields.pozicionimi'), t))
  set('aplikim_per.kategoria_e_sherbimit', req(a.kategoria_e_sherbimit, t('application.fields.kategoria_e_sherbimit'), t))
  set('aplikim_per.siperfaqja', num(a.siperfaqja, t('application.fields.siperfaqja'), t))

  const i = app.informacioni_i_aplikantit
  set('informacioni_i_aplikantit.subjekti', req(i.subjekti, t('application.fields.subjekti'), t))
  if (i.nipt && !NIPT_RE.test(String(i.nipt).trim())) {
    set('informacioni_i_aplikantit.nipt', t('application.validation.invalidNipt'))
  }
  set('informacioni_i_aplikantit.adresa', req(i.adresa, t('application.fields.adresa'), t))
  set('informacioni_i_aplikantit.qyteti', req(i.qyteti, t('application.fields.qyteti'), t))
  set('informacioni_i_aplikantit.lloji_i_entitetit', req(i.lloji_i_entitetit, t('application.fields.lloji_i_entitetit'), t))
  set('informacioni_i_aplikantit.viti_i_themelimit', year(i.viti_i_themelimit, t('application.fields.viti_i_themelimit'), t))
  set('informacioni_i_aplikantit.xhiro_vjetore', num(i.xhiro_vjetore, t('application.fields.xhiro_vjetore'), t))
  set('informacioni_i_aplikantit.numri_i_punonjesve', num(i.numri_i_punonjesve, t('application.fields.numri_i_punonjesve'), t))
  set('informacioni_i_aplikantit.email', req(i.email, t('common.email'), t))
  if (i.email && !EMAIL_RE.test(String(i.email).trim())) {
    set('informacioni_i_aplikantit.email', t('application.validation.invalidEmail'))
  }
  set('informacioni_i_aplikantit.telefon', req(i.telefon, t('application.fields.telefon'), t))

  const o = app.oferta_juaj
  set('oferta_juaj.oferta_juaj_per_m2_eur', num(o.oferta_juaj_per_m2_eur, t('application.fields.oferta_juaj_per_m2_eur'), t))
  set('oferta_juaj.qira_mujore_sipas_ofertes', num(o.qira_mujore_sipas_ofertes, t('application.fields.qira_mujore_sipas_ofertes'), t))
  set('oferta_juaj.kategoria_e_sherbimit', req(o.kategoria_e_sherbimit, t('application.fields.kategoria_e_sherbimit_oferte'), t))

  if (!app.pajtimi_me_kushtet_dhe_termat) {
    set('pajtimi_me_kushtet_dhe_termat', t('application.validation.termsRequired'))
  }

  return { valid: Object.keys(errors).length === 0, errors }
}

export function validateStep(app, step, t) {
  const all = validateApplication(app, t).errors
  const prefixes = {
    1: 'aplikim_per.',
    2: 'informacioni_i_aplikantit.',
    3: 'oferta_juaj.',
    4: 'dokumentet_e_duhura.',
    5: 'pajtimi',
  }
  const prefix = prefixes[step]
  if (!prefix) return { valid: true, errors: {} }
  const errors = {}
  for (const [k, v] of Object.entries(all)) {
    if (k.startsWith(prefix) || (step === 5 && k === 'pajtimi_me_kushtet_dhe_termat')) errors[k] = v
  }
  return { valid: Object.keys(errors).length === 0, errors }
}
