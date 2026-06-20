<template>
  <div class="book-page">
    <div class="stepper">
      <button
        v-for="(label, i) in stepLabels"
        :key="i"
        type="button"
        class="step"
        :class="{ active: stepIndex === i, done: stepIndex > i, clickable: isMainStepClickable(i) }"
        :disabled="!isMainStepClickable(i)"
        @click="goMainStep(i)"
      >
        <span class="step-num">{{ stepIndex > i ? "✓" : i + 1 }}</span>
        <span class="step-label">{{ label }}</span>
      </button>
    </div>

    <div class="book-body">
      <!-- STEP 1a: FLOOR -->
      <section v-if="stage === 'floor'" class="panel">
        <div class="panel-head">
          <div>
            <h2>{{ t('spaces.chooseFloor') }}</h2>
            <p class="sub">{{ t('spaces.chooseFloorSub') }}</p>
          </div>
        </div>
        <div class="floor-cards">
          <button v-for="f in floors" :key="f.id" class="floor-card" @click="selectFloor(f)">
            <div class="floor-card-img" :class="{ empty: !f.image_url }">
              <img v-if="f.image_url" :src="f.image_url" :alt="f.name" />
              <span v-else>{{ t('spaces.noPlan') }}</span>
            </div>
            <div class="floor-card-name">{{ f.name }}</div>
          </button>
          <div v-if="floors.length === 0" class="empty">{{ t('spaces.noFloors') }}</div>
        </div>
      </section>

      <!-- STEP 1b: PLAN -->
      <section v-else-if="stage === 'plan'" class="panel">
        <div class="panel-head">
          <div>
            <h2>{{ floor?.name }}</h2>
            <p class="sub">{{ t('spaces.clickSpace') }}</p>
          </div>
          <button v-if="floors.length > 1" class="btn-ghost btn-sm" @click="stage = 'floor'">{{ t('spaces.floorsBack') }}</button>
        </div>
        <div v-if="!floor?.image_url" class="empty">{{ t('spaces.noFloorPlan') }}</div>
        <div v-else class="plan-stage">
          <img :src="floor.image_url" :alt="floor.name" draggable="false" />
          <PlanRegionOverlay :spaces="planSpaces" @select="selectSpace" />
        </div>
        <p class="legend muted small">{{ t('spaces.planLegend') }}</p>
      </section>

      <!-- STEP 2: ORARI + DETAJE (combined) -->
      <section v-else-if="stage === 'bookSpace'" class="panel panel-wide">
        <div class="panel-head">
          <div>
            <h2>{{ t('spaces.scheduleTitle') }}</h2>
            <p class="sub">{{ t('spaces.scheduleSub', { space: detailSpace?.name, floor: floor?.name }) }}</p>
          </div>
          <button class="btn-ghost btn-sm" @click="stage = 'plan'">{{ t('spaces.planBack') }}</button>
        </div>

        <button type="button" class="details-toggle" @click="showDetails = !showDetails">
          {{ showDetails ? "▼" : "▶" }} {{ t('spaces.spaceDetails') }}
          <span class="muted">({{ detailSpace?.capacity }} {{ t('common.people') }})</span>
        </button>
        <div v-show="showDetails" class="details-panel">
          <div class="arrangement-head">
            <h3>{{ t('spaces.spaceArrangement') }}</h3>
            <div class="arrangement-actions">
              <button v-if="!customizingLayout" type="button" class="btn-ghost btn-sm" @click="startCustomizeLayout">
                {{ t('spaces.customizeLayout') }}
              </button>
              <template v-else>
                <button type="button" class="btn-ghost btn-sm" @click="resetCustomLayout">{{ t('spaces.resetLayout') }}</button>
                <button type="button" class="btn-ghost btn-sm" @click="customizingLayout = false">{{ t('spaces.doneCustomizing') }}</button>
              </template>
            </div>
          </div>
          <SpaceArrangement
            v-if="!customizingLayout"
            :layout-json="displayLayoutJson"
            :shape="detailSpace?.shape || 'rect'"
            :name="detailSpace?.name || t('spaces.stepSpace')"
          />
          <SpaceLayoutEditor
            v-else
            :layout-json="customLayoutJson"
            :shape="detailSpace?.shape || 'rect'"
            :space-name="detailSpace?.name || t('spaces.stepSpace')"
            :assets="layoutAssets"
            @update:layout-json="onLayoutUpdate"
          />
          <div v-if="customizingLayout" class="layout-notes-field">
            <label>{{ t('spaces.additionalRequests') }}</label>
            <textarea v-model="customLayoutNotes" rows="2" :placeholder="t('spaces.additionalRequestsPh')"></textarea>
          </div>
          <p v-if="layoutWarnings.length" class="field-error block">{{ layoutWarnings.join(' · ') }}</p>
          <h3 style="margin-top: 20px">{{ t('spaces.amenitiesServices') }}</h3>
          <div v-if="spaceAmenities.length" class="amenity-list">
            <div v-for="a in spaceAmenities" :key="a.key" class="amenity-item">
              <span class="amenity-ic">{{ amenityIcon(a.key) }}</span> {{ a.label }}
            </div>
          </div>
          <p v-else class="muted">{{ t('spaces.noAmenities') }}</p>
          <template v-if="spaceImages.length">
            <h3 style="margin-top: 20px">{{ t('spaces.photos') }}</h3>
            <div class="gallery">
              <button v-for="(img, i) in spaceImages" :key="i" class="gallery-thumb" @click="lightbox = img">
                <img :src="img" alt="" />
              </button>
            </div>
          </template>
          <template v-if="spaceDocuments.length">
            <h3 style="margin-top: 20px">{{ t('spaces.documents') }}</h3>
            <ul class="doc-list">
              <li v-for="(d, i) in spaceDocuments" :key="i">
                <a :href="d.url" target="_blank" rel="noopener">📄 {{ d.name }}</a>
              </li>
            </ul>
          </template>
        </div>

        <SchedulePicker
          v-model:active-date="activeScheduleDate"
          :slots="slotDefs"
          :taken-set="takenSet"
          :min-date="windowMin"
          :max-date="windowMax"
          :selections="selections"
          @toggle="onToggleSlot"
          @remove="onRemoveSlot"
          @pick="onScheduleDatePick"
        />

        <p v-if="scheduleError" class="field-error block">{{ scheduleError }}</p>
        <p v-if="slotConflict" class="field-error block">{{ slotConflict }}</p>

        <button class="brut-btn-orange full" style="margin-top: 18px" :disabled="!hasSelection || !!slotConflict" @click="startApplication">
          {{ t('spaces.continueApplication') }}
        </button>
      </section>

      <!-- STEP 3: APPLICATION FORM -->
      <section v-else-if="stage === 'book'" class="panel panel-wide">
        <div class="panel-head">
          <div>
            <h2>{{ t('application.title') }}</h2>
            <p class="sub">{{ detailSpace?.name }} · {{ floor?.name }}</p>
          </div>
          <button class="btn-ghost btn-sm" @click="stage = 'bookSpace'">{{ t('application.scheduleBack') }}</button>
        </div>

        <div class="form-steps">
          <button
            v-for="(s, i) in formStepLabels"
            :key="i"
            type="button"
            class="form-step-tab"
            :class="{ active: wizStep === i + 1, done: wizStep > i + 1 }"
            @click="goFormStep(i + 1)"
          >
            {{ i + 1 }}. {{ s }}
          </button>
        </div>

        <div v-if="wizStep === 1" class="form-section">
          <h3>{{ t('application.section1') }}</h3>
          <div class="form-grid">
            <div class="form-field" :class="{ invalid: errors['aplikim_per.emertimi_i_ambjentit'] }">
              <label>{{ t('application.fields.emertimi_i_ambjentit') }} *</label>
              <input v-model="application.aplikim_per.emertimi_i_ambjentit" />
              <span v-if="errors['aplikim_per.emertimi_i_ambjentit']" class="field-error">{{ errors['aplikim_per.emertimi_i_ambjentit'] }}</span>
            </div>
            <div class="form-field" :class="{ invalid: errors['aplikim_per.pozicionimi'] }">
              <label>{{ t('application.fields.pozicionimi') }} *</label>
              <input v-model="application.aplikim_per.pozicionimi" />
              <span v-if="errors['aplikim_per.pozicionimi']" class="field-error">{{ errors['aplikim_per.pozicionimi'] }}</span>
            </div>
            <div class="form-field" :class="{ invalid: errors['aplikim_per.kategoria_e_sherbimit'] }">
              <label>{{ t('application.fields.kategoria_e_sherbimit') }} *</label>
              <select v-model="application.aplikim_per.kategoria_e_sherbimit">
                <option value="">{{ t('common.select') }}</option>
                <option v-for="key in SERVICE_CATEGORY_KEYS" :key="key" :value="SERVICE_CATEGORY_SQ[key]">{{ t('application.serviceCategories.' + key) }}</option>
              </select>
              <span v-if="errors['aplikim_per.kategoria_e_sherbimit']" class="field-error">{{ errors['aplikim_per.kategoria_e_sherbimit'] }}</span>
            </div>
            <div class="form-field" :class="{ invalid: errors['aplikim_per.siperfaqja'] }">
              <label>{{ t('application.fields.siperfaqja') }} *</label>
              <input v-model="application.aplikim_per.siperfaqja" type="text" inputmode="decimal" :placeholder="t('application.fields.siperfaqjaPh')" />
              <span v-if="errors['aplikim_per.siperfaqja']" class="field-error">{{ errors['aplikim_per.siperfaqja'] }}</span>
            </div>
            <div class="form-field full">
              <label>{{ t('application.fields.planimetria') }}</label>
              <input v-model="application.aplikim_per.planimetria" :placeholder="t('application.fields.planimetriaPh')" />
            </div>
          </div>
        </div>

        <div v-else-if="wizStep === 2" class="form-section">
          <h3>{{ t('application.section2') }}</h3>
          <div class="form-grid">
            <div class="form-field" :class="{ invalid: errors['informacioni_i_aplikantit.subjekti'] }">
              <label>{{ t('application.fields.subjekti') }} *</label>
              <input v-model="application.informacioni_i_aplikantit.subjekti" />
              <span v-if="errors['informacioni_i_aplikantit.subjekti']" class="field-error">{{ errors['informacioni_i_aplikantit.subjekti'] }}</span>
            </div>
            <div class="form-field" :class="{ invalid: errors['informacioni_i_aplikantit.nipt'] }">
              <label>{{ t('application.fields.nipt') }}</label>
              <input v-model="application.informacioni_i_aplikantit.nipt" placeholder="A12345678B" />
              <span v-if="errors['informacioni_i_aplikantit.nipt']" class="field-error">{{ errors['informacioni_i_aplikantit.nipt'] }}</span>
            </div>
            <div class="form-field" :class="{ invalid: errors['informacioni_i_aplikantit.adresa'] }">
              <label>{{ t('application.fields.adresa') }} *</label>
              <input v-model="application.informacioni_i_aplikantit.adresa" />
              <span v-if="errors['informacioni_i_aplikantit.adresa']" class="field-error">{{ errors['informacioni_i_aplikantit.adresa'] }}</span>
            </div>
            <div class="form-field" :class="{ invalid: errors['informacioni_i_aplikantit.qyteti'] }">
              <label>{{ t('application.fields.qyteti') }} *</label>
              <input v-model="application.informacioni_i_aplikantit.qyteti" />
              <span v-if="errors['informacioni_i_aplikantit.qyteti']" class="field-error">{{ errors['informacioni_i_aplikantit.qyteti'] }}</span>
            </div>
            <div class="form-field" :class="{ invalid: errors['informacioni_i_aplikantit.lloji_i_entitetit'] }">
              <label>{{ t('application.fields.lloji_i_entitetit') }} *</label>
              <select v-model="application.informacioni_i_aplikantit.lloji_i_entitetit">
                <option value="">{{ t('common.select') }}</option>
                <option v-for="key in ENTITY_TYPE_KEYS" :key="key" :value="ENTITY_TYPE_SQ[key]">{{ t('application.entityTypes.' + key) }}</option>
              </select>
              <span v-if="errors['informacioni_i_aplikantit.lloji_i_entitetit']" class="field-error">{{ errors['informacioni_i_aplikantit.lloji_i_entitetit'] }}</span>
            </div>
            <div class="form-field" :class="{ invalid: errors['informacioni_i_aplikantit.viti_i_themelimit'] }">
              <label>{{ t('application.fields.viti_i_themelimit') }} *</label>
              <input v-model="application.informacioni_i_aplikantit.viti_i_themelimit" type="number" min="1800" />
              <span v-if="errors['informacioni_i_aplikantit.viti_i_themelimit']" class="field-error">{{ errors['informacioni_i_aplikantit.viti_i_themelimit'] }}</span>
            </div>
            <div class="form-field" :class="{ invalid: errors['informacioni_i_aplikantit.xhiro_vjetore'] }">
              <label>{{ t('application.fields.xhiro_vjetore') }} *</label>
              <input v-model="application.informacioni_i_aplikantit.xhiro_vjetore" inputmode="decimal" />
              <span v-if="errors['informacioni_i_aplikantit.xhiro_vjetore']" class="field-error">{{ errors['informacioni_i_aplikantit.xhiro_vjetore'] }}</span>
            </div>
            <div class="form-field" :class="{ invalid: errors['informacioni_i_aplikantit.numri_i_punonjesve'] }">
              <label>{{ t('application.fields.numri_i_punonjesve') }} *</label>
              <input v-model="application.informacioni_i_aplikantit.numri_i_punonjesve" type="number" min="0" />
              <span v-if="errors['informacioni_i_aplikantit.numri_i_punonjesve']" class="field-error">{{ errors['informacioni_i_aplikantit.numri_i_punonjesve'] }}</span>
            </div>
            <div class="form-field" :class="{ invalid: errors['informacioni_i_aplikantit.email'] }">
              <label>{{ t('common.email') }} *</label>
              <input v-model="application.informacioni_i_aplikantit.email" type="email" />
              <span v-if="errors['informacioni_i_aplikantit.email']" class="field-error">{{ errors['informacioni_i_aplikantit.email'] }}</span>
            </div>
            <div class="form-field" :class="{ invalid: errors['informacioni_i_aplikantit.telefon'] }">
              <label>{{ t('application.fields.telefon') }} *</label>
              <input v-model="application.informacioni_i_aplikantit.telefon" type="tel" />
              <span v-if="errors['informacioni_i_aplikantit.telefon']" class="field-error">{{ errors['informacioni_i_aplikantit.telefon'] }}</span>
            </div>
          </div>
        </div>

        <div v-else-if="wizStep === 3" class="form-section">
          <h3>{{ t('application.section3') }}</h3>
          <div class="form-grid">
            <div class="form-field" :class="{ invalid: errors['oferta_juaj.oferta_juaj_per_m2_eur'] }">
              <label>{{ t('application.fields.oferta_juaj_per_m2_eur') }} *</label>
              <input v-model="application.oferta_juaj.oferta_juaj_per_m2_eur" inputmode="decimal" />
              <span v-if="errors['oferta_juaj.oferta_juaj_per_m2_eur']" class="field-error">{{ errors['oferta_juaj.oferta_juaj_per_m2_eur'] }}</span>
            </div>
            <div class="form-field" :class="{ invalid: errors['oferta_juaj.qira_mujore_sipas_ofertes'] }">
              <label>{{ t('application.fields.qira_mujore_sipas_ofertes') }} *</label>
              <input v-model="application.oferta_juaj.qira_mujore_sipas_ofertes" inputmode="decimal" />
              <span v-if="errors['oferta_juaj.qira_mujore_sipas_ofertes']" class="field-error">{{ errors['oferta_juaj.qira_mujore_sipas_ofertes'] }}</span>
            </div>
            <div class="form-field" :class="{ invalid: errors['oferta_juaj.kategoria_e_sherbimit'] }">
              <label>{{ t('application.fields.kategoria_e_sherbimit') }} *</label>
              <select v-model="application.oferta_juaj.kategoria_e_sherbimit">
                <option value="">{{ t('common.select') }}</option>
                <option v-for="key in SERVICE_CATEGORY_KEYS" :key="key" :value="SERVICE_CATEGORY_SQ[key]">{{ t('application.serviceCategories.' + key) }}</option>
              </select>
              <span v-if="errors['oferta_juaj.kategoria_e_sherbimit']" class="field-error">{{ errors['oferta_juaj.kategoria_e_sherbimit'] }}</span>
            </div>
          </div>
        </div>

        <div v-else-if="wizStep === 4" class="form-section">
          <h3>{{ t('application.section4') }}</h3>
          <p class="muted small" style="margin-bottom: 16px">{{ t('application.docsHint') }}</p>
          <div class="form-grid">
            <div v-for="(label, key) in docFields" :key="key" class="form-field">
              <label>{{ label }}</label>
              <input v-model="application.dokumentet_e_duhura[key]" />
            </div>
          </div>
        </div>

        <div v-else-if="wizStep === 5" class="form-section">
          <div class="review-card">
            <h4>{{ application.aplikim_per.emertimi_i_ambjentit }}</h4>
            <div>{{ application.aplikim_per.pozicionimi }} · {{ application.aplikim_per.kategoria_e_sherbimit }}</div>
            <div>{{ application.informacioni_i_aplikantit.subjekti }} · {{ application.informacioni_i_aplikantit.email }}</div>
            <ul v-if="selectionSummary.length" class="review-slots">
              <li v-for="(s, i) in selectionSummary" :key="i">{{ fmtDay(s.date) }} · {{ s.label }}<template v-if="s.start_time"> ({{ s.start_time }}–{{ s.end_time }})</template></li>
            </ul>
          </div>
          <label class="terms" :class="{ invalid: errors['pajtimi_me_kushtet_dhe_termat'] }">
            <input v-model="application.pajtimi_me_kushtet_dhe_termat" type="checkbox" />
            {{ t('application.terms') }}
          </label>
          <span v-if="errors['pajtimi_me_kushtet_dhe_termat']" class="field-error block">{{ errors['pajtimi_me_kushtet_dhe_termat'] }}</span>
          <p class="muted small">{{ t('application.reviewNote', { hours: 24 }) }}</p>
          <p v-if="submitError" class="field-error block">{{ submitError }}</p>
        </div>

        <div class="btn-row">
          <button v-if="wizStep > 1" type="button" class="btn-ghost btn-sm" @click="wizStep--">← {{ t('common.back') }}</button>
          <button v-if="wizStep < 5" type="button" class="brut-btn-orange" @click="nextFormStep">{{ t('common.continue') }} →</button>
          <button v-else type="button" class="brut-btn-orange" :disabled="submitting || !!slotConflict" @click="submitRequest">
            {{ submitting ? t('application.submitting') : t('application.submit') }}
          </button>
        </div>
      </section>

      <!-- DONE -->
      <section v-else-if="stage === 'done'" class="panel center-panel">
        <div class="confirm-icon">✓</div>
        <h2>{{ t('application.successTitle') }}</h2>
        <div class="ref-box">{{ refNum }}</div>
        <p>{{ t('application.successMsg', { email: application.informacioni_i_aplikantit.email }) }}</p>
        <router-link :to="'/track/' + refNum" class="brut-btn-orange">{{ t('application.trackApplication') }}</router-link>
        <button class="btn-ghost btn-sm" @click="resetAll">{{ t('application.newApplication') }}</button>
      </section>
    </div>

    <div v-if="lightbox" class="lightbox" @click="lightbox = null">
      <img :src="lightbox" alt="" />
    </div>

    <BookingAssistant
      v-if="stage !== 'done'"
      :booking-context="bookingContext"
      @apply-action="applyAIAction"
    />
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import axios from "axios";
import SchedulePicker from "../components/SchedulePicker.vue";
import SpaceArrangement from "../components/SpaceArrangement.vue";
import SpaceLayoutEditor from "../components/SpaceLayoutEditor.vue";
import BookingAssistant from "../components/BookingAssistant.vue";
import PlanRegionOverlay from "../components/PlanRegionOverlay.vue";
import { hasCustomLayout } from "../utils/layoutDiff";
import { buildLayoutFromTemplate } from "../constants/layoutTemplates";
import { amenityIcon, parseAmenities } from "../constants/amenities";
import {
  emptyApplication,
  ENTITY_TYPE_KEYS,
  ENTITY_TYPE_SQ,
  SERVICE_CATEGORY_KEYS,
  SERVICE_CATEGORY_SQ,
  getDocFieldKeys,
  validateStep,
  validateApplication,
} from "../constants/applicationForm";
import { formatDayShort } from "../utils/format";
import { parseRegion } from "../utils/regionGeometry";

const { t, locale } = useI18n();

const stepLabels = computed(() => [
  t("spaces.stepSpace"),
  t("spaces.stepSchedule"),
  t("spaces.stepApplication"),
]);

const formStepLabels = computed(() => [
  t("application.step1"),
  t("application.step2"),
  t("application.step3"),
  t("application.step4"),
  t("application.step5"),
]);

const docFields = computed(() => {
  const out = {};
  for (const key of getDocFieldKeys()) {
    out[key] = t(`application.docs.${key}`);
  }
  return out;
});

const stage = ref("floor");
const floors = ref([]);
const floor = ref(null);
const planSpaces = ref([]);
const selectedSpace = ref(null);
const detailSpace = ref(null);
const lightbox = ref(null);
const showDetails = ref(false);
const wizStep = ref(1);
const submitting = ref(false);
const refNum = ref("");
const scheduleError = ref("");
const submitError = ref("");
const slotConflict = ref("");
const errors = reactive({});
const application = reactive(emptyApplication());

const slotDefs = ref([]);
const takenSet = ref(new Set());
const selections = reactive({});
const activeScheduleDate = ref("");
const customizingLayout = ref(false);
const customLayoutJson = ref("");
const customLayoutNotes = ref("");
const layoutAssets = ref([]);
const layoutCustomized = ref(false);
const layoutWarnings = ref([]);

const displayLayoutJson = computed(() =>
  layoutCustomized.value ? customLayoutJson.value : detailSpace.value?.layout_json || "",
);

function defaultLayoutJson() {
  const raw = detailSpace.value?.layout_json || "";
  return raw && raw !== "{}" ? raw : "[]";
}

async function loadLayoutAssets() {
  const spaceId = detailSpace.value?.id;
  if (!spaceId || layoutAssets.value.length) return;
  try {
    const { data } = await axios.get(`/api/public/spaces/${spaceId}/layout-assets`);
    layoutAssets.value = data?.data || [];
  } catch {
    layoutAssets.value = [];
  }
}

async function startCustomizeLayout() {
  if (!customLayoutJson.value) {
    customLayoutJson.value = defaultLayoutJson();
  }
  customizingLayout.value = true;
  showDetails.value = true;
  await loadLayoutAssets();
}

function resetCustomLayout() {
  customLayoutJson.value = defaultLayoutJson();
  customLayoutNotes.value = "";
  layoutCustomized.value = false;
  layoutWarnings.value = [];
}

function onLayoutUpdate(json) {
  customLayoutJson.value = json;
  layoutCustomized.value = hasCustomLayout(detailSpace.value?.layout_json || "", json);
  checkLayoutAvailability();
}

async function checkLayoutAvailability() {
  layoutWarnings.value = [];
  if (!layoutCustomized.value || !customLayoutJson.value) return;
  const spaceId = detailSpace.value?.id;
  const slots = slotsPayload.value;
  if (!spaceId) return;
  try {
    const { data } = await axios.post(`/api/public/spaces/${spaceId}/check-layout`, {
      slots,
      layout_items: JSON.parse(customLayoutJson.value || "[]"),
    });
    const warnings = data?.data?.warnings || [];
    layoutWarnings.value = warnings.map(
      (w) => t("spaces.layoutStockWarning", { name: w.name, requested: w.requested, available: w.available }),
    );
  } catch {
    /* ignore pre-check failures */
  }
}

const stepIndex = computed(() => {
  const map = { floor: 0, plan: 0, bookSpace: 1, book: 2, done: 2 };
  return map[stage.value] ?? 0;
});

const maxMainStep = computed(() => {
  if (hasSelection.value) return 2;
  if (selectedSpace.value) return 1;
  return 0;
});

function isMainStepClickable(i) {
  if (stage.value === "done") return false;
  if (i <= stepIndex.value) return true;
  return i <= maxMainStep.value;
}

function goMainStep(i) {
  if (stage.value === "done" || !isMainStepClickable(i)) return;
  scheduleError.value = "";

  if (i < stepIndex.value) {
    if (i === 0) stage.value = floor.value ? "plan" : "floor";
    else if (i === 1) stage.value = "bookSpace";
    return;
  }

  if (i === 1) {
    if (!selectedSpace.value) return;
    stage.value = "bookSpace";
    return;
  }

  if (i === 2) {
    if (!hasSelection.value) {
      scheduleError.value = t("spaces.selectSchedule");
      if (selectedSpace.value) stage.value = "bookSpace";
      return;
    }
    prefillApplication();
    wizStep.value = 1;
    clearErrors();
    stage.value = "book";
  }
}

const spaceAmenities = computed(() => parseAmenities(detailSpace.value?.amenities));

function parseList(raw) {
  if (Array.isArray(raw)) return raw;
  if (typeof raw === "string" && raw.trim()) {
    try {
      const v = JSON.parse(raw);
      return Array.isArray(v) ? v : [];
    } catch {
      return [];
    }
  }
  return [];
}
const spaceImages = computed(() => parseList(detailSpace.value?.images));
const spaceDocuments = computed(() => parseList(detailSpace.value?.documents));
const windowMin = computed(() => detailSpace.value?.available_from || todayIso());
const windowMax = computed(() => detailSpace.value?.available_to || "");

const hasSelection = computed(() =>
  Object.entries(selections).some(([, sel]) => sel && Object.values(sel).some(Boolean)),
);

const slotsPayload = computed(() => {
  const out = [];
  for (const [date, sel] of Object.entries(selections)) {
    if (sel?.__allday) continue;
    for (const sl of slotDefs.value) {
      if (sel?.[sl.label]) out.push({ date, start_time: sl.start_time, end_time: sl.end_time, label: sl.label });
    }
  }
  return out.sort((a, b) => a.date.localeCompare(b.date));
});

const selectionSummary = computed(() => {
  const out = [];
  const fullDayLabel = t("common.fullDay");
  for (const [date, sel] of Object.entries(selections)) {
    if (sel?.__allday) {
      out.push({ date, label: fullDayLabel, start_time: "", end_time: "" });
      continue;
    }
    for (const sl of slotDefs.value) {
      if (sel?.[sl.label]) out.push({ date, label: sl.label, start_time: sl.start_time, end_time: sl.end_time });
    }
  }
  return out.sort((a, b) => a.date.localeCompare(b.date));
});

const bookingContext = computed(() => ({
  locale: locale.value,
  stage: stage.value,
  spaceId: detailSpace.value?.id || selectedSpace.value?.id || 0,
  spaceName: detailSpace.value?.name || selectedSpace.value?.name || "",
  floorId: floor.value?.id || 0,
  floorName: floor.value?.name || "",
  attendeeCount: parseInt(application.informacioni_i_aplikantit?.numri_i_punonjesve, 10) || 0,
  selectedDates: bookingDates(),
  selectedSlots: selectionSummary.value,
  partialApplication: JSON.parse(JSON.stringify(application)),
}));

function setNestedField(obj, path, value) {
  const parts = path.split(".");
  let cur = obj;
  for (let i = 0; i < parts.length - 1; i++) {
    if (!cur[parts[i]] || typeof cur[parts[i]] !== "object") cur[parts[i]] = {};
    cur = cur[parts[i]];
  }
  cur[parts[parts.length - 1]] = value;
}

async function applyAIAction(action) {
  if (!action?.type) return;

  if (action.type === "set_dates" && Array.isArray(action.dates)) {
    for (const date of action.dates) {
      if (slotDefs.value.length) {
        ensureDay(date);
      } else {
        selections[date] = { __allday: true };
      }
    }
    if (action.dates.length) activeScheduleDate.value = action.dates[0];
    await validateSelectedSlots();
    return;
  }

  if (action.type === "set_slots" && Array.isArray(action.slots)) {
    for (const slot of action.slots) {
      if (!slot?.date) continue;
      if (takenSet.value.has(`${slot.date}|${slot.label}`)) continue;
      ensureDay(slot.date);
      if (slot.label) {
        selections[slot.date][slot.label] = true;
        delete selections[slot.date].__allday;
      } else {
        selections[slot.date] = { __allday: true };
      }
      activeScheduleDate.value = slot.date;
    }
    await validateSelectedSlots();
    return;
  }

  if (action.type === "fill_form" && action.fields && typeof action.fields === "object") {
    for (const [path, value] of Object.entries(action.fields)) {
      if (value != null && value !== "") setNestedField(application, path, value);
    }
    return;
  }

  if (action.type === "suggest_space" && action.spaceId) {
    const space = planSpaces.value.find((s) => s.id === action.spaceId);
    if (space) await selectSpace(space);
    return;
  }

  if (action.type === "suggest_layout" && action.template) {
    if (!detailSpace.value?.id) return;
    await loadLayoutAssets();
    const { layout, skipped } = buildLayoutFromTemplate(action.template, layoutAssets.value);
    customLayoutJson.value = layout;
    layoutCustomized.value = hasCustomLayout(detailSpace.value?.layout_json || "", layout);
    customizingLayout.value = true;
    showDetails.value = true;
    if (skipped.length) {
      layoutWarnings.value = skipped.map((name) =>
        t("spaces.layoutStockWarning", { name, requested: 1, available: 0 }),
      );
    }
    await checkLayoutAvailability();
  }
}

function todayIso() {
  return new Date().toISOString().slice(0, 10);
}
function fmtDay(iso) {
  return formatDayShort(iso);
}

function bookingDates() {
  const fromSlots = slotsPayload.value.map((s) => s.date);
  const fromAllday = Object.entries(selections)
    .filter(([, sel]) => sel?.__allday)
    .map(([d]) => d);
  return [...fromSlots, ...fromAllday];
}

async function loadFloors() {
  try {
    const { data } = await axios.get("/api/public/floors");
    floors.value = data?.data || [];
    if (floors.value.length === 1) {
      await selectFloor(floors.value[0]);
    }
  } catch {
    floors.value = [];
  }
}

async function selectFloor(f) {
  floor.value = f;
  stage.value = "plan";
  try {
    const { data } = await axios.get(`/api/public/floors/${f.id}`);
    planSpaces.value = (data?.data?.spaces || []).filter((s) => parseRegion(s.region_json));
  } catch {
    planSpaces.value = [];
  }
}

async function selectSpace(s) {
  selectedSpace.value = s;
  detailSpace.value = s;
  scheduleError.value = "";
  showDetails.value = false;
  customizingLayout.value = false;
  customLayoutJson.value = "";
  customLayoutNotes.value = "";
  layoutCustomized.value = false;
  layoutAssets.value = [];
  layoutWarnings.value = [];
  Object.keys(selections).forEach((k) => delete selections[k]);
  slotDefs.value = [];
  takenSet.value = new Set();

  try {
    const { data } = await axios.get(`/api/public/spaces/${s.id}`);
    detailSpace.value = data?.data || s;
  } catch {
    detailSpace.value = s;
  }

  slotDefs.value = detailSpace.value?.slots || [];
  const min = detailSpace.value?.available_from || todayIso();
  const max = detailSpace.value?.available_to || new Date(Date.now() + 90 * 864e5).toISOString().slice(0, 10);
  activeScheduleDate.value = min >= todayIso() ? min : todayIso();

  try {
    const { data } = await axios.get(`/api/public/spaces/${detailSpace.value.id}/slots`, { params: { from: min, to: max } });
    slotDefs.value = data?.data?.slots || slotDefs.value;
    takenSet.value = new Set((data?.data?.taken || []).map((t) => `${t.date}|${t.label}`));
  } catch {
    /* ignore */
  }

  stage.value = "bookSpace";
}

function ensureDay(date) {
  if (!selections[date]) selections[date] = {};
}

function onToggleSlot({ date, slot }) {
  if (takenSet.value.has(`${date}|${slot.label}`)) return;
  ensureDay(date);
  selections[date][slot.label] = !selections[date][slot.label];
  if (!selections[date][slot.label]) {
    const empty = !Object.values(selections[date]).some(Boolean);
    if (empty) delete selections[date];
  }
  validateSelectedSlots();
}

function onRemoveSlot({ date, label, allday }) {
  if (allday || label === t("common.fullDay")) {
    delete selections[date];
    validateSelectedSlots();
    return;
  }
  if (selections[date]) {
    selections[date][label] = false;
    if (!Object.values(selections[date]).some(Boolean)) delete selections[date];
  }
  validateSelectedSlots();
}

function onScheduleDatePick(iso) {
  if (slotDefs.value.length) return;
  if (selections[iso]) delete selections[iso];
  else selections[iso] = { __allday: true };
  validateSelectedSlots();
}

async function validateSelectedSlots() {
  slotConflict.value = "";
  const spaceId = detailSpace.value?.id || selectedSpace.value?.id;
  const slots = slotsPayload.value;
  if (!spaceId || !slots.length) return;
  try {
    const { data } = await axios.post(`/api/public/spaces/${spaceId}/check-slots`, { slots });
    if (!data?.data?.free) {
      const names = (data?.data?.conflicts || []).flatMap((c) => c.event_names || []).filter(Boolean);
      slotConflict.value = names.length
        ? t("spaces.slotConflictNamed", { names: names.join(", ") })
        : t("spaces.slotConflict");
    }
  } catch {
    /* ignore pre-check failures */
  }
}

function prefillApplication() {
  const app = emptyApplication();
  app.aplikim_per.emertimi_i_ambjentit = detailSpace.value?.name || "";
  app.aplikim_per.pozicionimi = [floor.value?.name, detailSpace.value?.location].filter(Boolean).join(" · ");
  if (layoutCustomized.value) {
    app.aplikim_per.planimetria = t("application.customLayoutSubmitted");
  } else if (customLayoutNotes.value.trim()) {
    app.aplikim_per.planimetria = t("application.customLayoutNotesSubmitted");
  } else {
    app.aplikim_per.planimetria =
      detailSpace.value?.layout_json && detailSpace.value.layout_json !== "{}" ? t("application.planLoaded") : "";
  }
  Object.assign(application, app);
}

function startApplication() {
  if (!hasSelection.value) {
    scheduleError.value = t("spaces.selectSchedule");
    return;
  }
  scheduleError.value = "";
  prefillApplication();
  wizStep.value = 1;
  clearErrors();
  stage.value = "book";
}

function clearErrors() {
  Object.keys(errors).forEach((k) => delete errors[k]);
}

function applyErrors(errMap) {
  clearErrors();
  Object.assign(errors, errMap);
}

function goFormStep(step) {
  if (step < wizStep.value) {
    wizStep.value = step;
    return;
  }
  for (let s = wizStep.value; s < step; s++) {
    const { valid, errors: e } = validateStep(application, s, t);
    if (!valid) {
      applyErrors(e);
      wizStep.value = s;
      return;
    }
  }
  wizStep.value = step;
  clearErrors();
}

function nextFormStep() {
  const { valid, errors: e } = validateStep(application, wizStep.value, t);
  if (!valid) {
    applyErrors(e);
    return;
  }
  clearErrors();
  wizStep.value++;
}

async function submitRequest() {
  const { valid, errors: e } = validateApplication(application, t);
  if (!valid) {
    applyErrors(e);
    wizStep.value = 5;
    return;
  }

  await validateSelectedSlots();
  if (slotConflict.value) {
    submitError.value = slotConflict.value;
    wizStep.value = 5;
    return;
  }

  submitting.value = true;
  submitError.value = "";
  const slots = slotsPayload.value;
  const dates = bookingDates();
  const startDate = dates.length ? dates.reduce((a, b) => (a < b ? a : b)) : todayIso();
  const endDate = dates.length ? dates.reduce((a, b) => (a > b ? a : b)) : startDate;
  const info = application.informacioni_i_aplikantit;

  try {
    const payload = {
      name: application.aplikim_per.emertimi_i_ambjentit,
      event_type: application.aplikim_per.kategoria_e_sherbimit,
      start_date: startDate,
      end_date: endDate,
      attendee_count: parseInt(info.numri_i_punonjesve, 10) || 1,
      av_required: false,
      catering_required: false,
      contact_name: info.subjekti,
      contact_email: info.email,
      contact_phone: info.telefon,
      space_id: selectedSpace.value?.id,
      slots,
      application_data: application,
    };
    if (layoutCustomized.value && customLayoutJson.value) {
      payload.custom_layout_json = JSON.parse(customLayoutJson.value);
    }
    if (customLayoutNotes.value.trim()) {
      payload.custom_layout_notes = customLayoutNotes.value.trim();
    }
    const { data: resp } = await axios.post("/api/public/requests", payload);
    refNum.value = resp.data?.ref_number || resp.ref_number || "PYR-2026-00000";
    stage.value = "done";
  } catch (err) {
    if (err.response?.status === 409) {
      const conflicts = err.response?.data?.conflicts || [];
      const names = conflicts.flatMap((c) => c.event_names || []).filter(Boolean);
      submitError.value = names.length
        ? t("spaces.slotConflictNamed", { names: names.join(", ") })
        : err.response?.data?.error || t("spaces.slotConflict");
      slotConflict.value = submitError.value;
    } else {
      submitError.value = err.response?.data?.error || t("application.submitFailed");
    }
    wizStep.value = 5;
  } finally {
    submitting.value = false;
  }
}

function resetAll() {
  Object.assign(application, emptyApplication());
  selectedSpace.value = null;
  detailSpace.value = null;
  floor.value = null;
  planSpaces.value = [];
  Object.keys(selections).forEach((k) => delete selections[k]);
  slotDefs.value = [];
  takenSet.value = new Set();
  slotConflict.value = "";
  submitError.value = "";
  activeScheduleDate.value = "";
  showDetails.value = false;
  customizingLayout.value = false;
  customLayoutJson.value = "";
  customLayoutNotes.value = "";
  layoutCustomized.value = false;
  layoutAssets.value = [];
  layoutWarnings.value = [];
  wizStep.value = 1;
  clearErrors();
  stage.value = "floor";
  loadFloors();
}

onMounted(() => {
  loadFloors();
});
</script>

<style scoped>
.book-page {
  max-width: 1100px;
  margin: 0 auto;
  padding: 28px 20px 60px;
}
.stepper {
  display: flex;
  gap: 8px;
  margin-bottom: 28px;
  flex-wrap: wrap;
}
.step {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 14px;
  border: 2px solid #000;
  background: #fff;
  font-size: 13px;
  font-weight: 700;
  opacity: 0.5;
  font-family: inherit;
}
.step.clickable:not(:disabled) {
  cursor: pointer;
  opacity: 1;
}
.step.clickable:not(:disabled):not(.active):hover {
  background: #fff5ef;
}
.step:disabled {
  cursor: default;
}
.step.active {
  opacity: 1;
  background: #ff6b35;
  color: #fff;
}
.step.done {
  opacity: 1;
}
.step-num {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border: 2px solid currentColor;
  border-radius: 50%;
  font-size: 11px;
}
.panel {
  background: #fff;
  border: 2px solid #000;
  box-shadow: 6px 6px 0 #000;
  padding: 28px;
}
.panel-wide {
  max-width: 100%;
}
.center-panel {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 18px;
  text-align: center;
}
.panel-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 20px;
  gap: 16px;
}
h2 {
  font-size: 24px;
  font-weight: 800;
}
.sub {
  color: #666;
  font-size: 14px;
  margin-top: 4px;
}
.muted {
  color: #888;
}
.small {
  font-size: 13px;
}

.floor-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 20px;
}
.floor-card {
  border: 2px solid #000;
  background: #fff;
  box-shadow: 4px 4px 0 #000;
  padding: 0;
  cursor: pointer;
  text-align: left;
}
.floor-card-img {
  height: 150px;
  background: #f5f0e8;
  display: flex;
  align-items: center;
  justify-content: center;
  border-bottom: 2px solid #000;
  color: #999;
}
.floor-card-img img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.floor-card-name {
  padding: 12px 16px;
  font-weight: 800;
}

.plan-stage {
  position: relative;
  border: 2px solid #000;
  background: #f5f0e8;
}
.plan-stage img {
  display: block;
  width: 100%;
  height: auto;
}
.legend {
  margin-top: 14px;
}

.details-toggle {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  text-align: left;
  border: 2px solid #000;
  background: #f5f0e8;
  padding: 12px 16px;
  font-size: 14px;
  font-weight: 800;
  cursor: pointer;
  margin-bottom: 16px;
  font-family: inherit;
}
.details-panel {
  border: 2px solid #000;
  padding: 20px;
  margin-bottom: 20px;
  background: #fff;
}
.details-panel h3 {
  font-size: 15px;
  font-weight: 800;
  margin-bottom: 12px;
}
.arrangement-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.arrangement-head h3 {
  margin-bottom: 0;
}
.arrangement-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.layout-notes-field {
  margin-top: 16px;
}
.layout-notes-field label {
  display: block;
  font-size: 13px;
  font-weight: 700;
  margin-bottom: 6px;
}
.layout-notes-field textarea {
  width: 100%;
  padding: 10px;
  border: 2px solid #000;
  font-family: inherit;
  font-size: 14px;
  min-height: 72px;
}
.amenity-list {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}
.amenity-item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 600;
  background: #f5f0e8;
  border: 1px solid #000;
  padding: 8px 10px;
}
.gallery {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.gallery-thumb {
  width: 96px;
  height: 72px;
  border: 2px solid #000;
  padding: 0;
  cursor: pointer;
  overflow: hidden;
}
.gallery-thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.doc-list {
  list-style: none;
  padding: 0;
  margin: 0;
  font-size: 14px;
}
.doc-list a {
  color: #ff6b35;
  font-weight: 600;
}

.form-steps {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 24px;
}
.form-step-tab {
  border: 2px solid #000;
  background: #fff;
  padding: 8px 12px;
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
}
.form-step-tab.active {
  background: #ff6b35;
  color: #fff;
}
.form-step-tab.done {
  background: #f5f0e8;
}
.form-section h3 {
  font-size: 18px;
  font-weight: 800;
  margin-bottom: 16px;
}
.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}
.form-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.form-field.full {
  grid-column: 1 / -1;
}
.form-field label {
  font-size: 12px;
  font-weight: 700;
  text-transform: uppercase;
}
.form-field input,
.form-field select {
  width: 100%;
  padding: 10px 12px;
  border: 2px solid #000;
  font-family: inherit;
  font-size: 14px;
  box-sizing: border-box;
}
.form-field.invalid input,
.form-field.invalid select {
  border-color: #c0392b;
}
.field-error {
  font-size: 11px;
  color: #c0392b;
  font-weight: 600;
}
.field-error.block {
  display: block;
  margin-top: 8px;
}

.btn-row {
  display: flex;
  gap: 12px;
  margin-top: 24px;
  align-items: center;
}
.review-card {
  border: 2px solid #000;
  padding: 16px;
  margin-bottom: 14px;
  font-size: 14px;
}
.review-card h4 {
  font-size: 16px;
  margin-bottom: 4px;
}
.review-slots {
  margin: 8px 0 0;
  padding-left: 18px;
  font-size: 13px;
}
.terms {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  margin: 14px 0;
  cursor: pointer;
}
.terms.invalid {
  color: #c0392b;
}
.terms input {
  width: auto;
}

.brut-btn-orange {
  background: #ff6b35;
  color: #fff;
  border: 2px solid #000;
  box-shadow: 4px 4px 0 #000;
  padding: 12px 28px;
  font-weight: 800;
  font-size: 15px;
  cursor: pointer;
  font-family: "Inter", sans-serif;
  text-decoration: none;
  display: inline-block;
  text-align: center;
}
.brut-btn-orange.full {
  width: 100%;
}
.brut-btn-orange:disabled {
  opacity: 0.4;
  cursor: default;
}
.confirm-icon {
  width: 64px;
  height: 64px;
  border-radius: 50%;
  background: #06d6a0;
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32px;
  border: 2px solid #000;
}
.ref-box {
  font-family: monospace;
  font-size: 18px;
  font-weight: 700;
  color: #ff6b35;
  border: 2px solid #000;
  padding: 8px 20px;
}
.empty {
  padding: 40px;
  text-align: center;
  color: #999;
  font-weight: 600;
}
.lightbox {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.85);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 500;
  cursor: zoom-out;
}
.lightbox img {
  max-width: 90vw;
  max-height: 90vh;
  border: 3px solid #fff;
}
@media (max-width: 768px) {
  .form-grid,
  .amenity-list {
    grid-template-columns: 1fr;
  }
}
</style>
