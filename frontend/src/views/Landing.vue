<template>
  <div class="landing-root">
    <section class="hero">
      <div class="hero-label anim-fade-down">{{ t('branding.heroLabel') }}</div>
      <h1 class="hero-h1">
        <span class="hero-line anim-fade-up anim-delay-1">{{ t('landing.heroLine1') }}</span>
        <span class="hero-line hero-line-orange anim-fade-up anim-delay-2">{{ t('landing.heroLine2') }}</span>
      </h1>
      <p class="hero-sub anim-fade-up anim-delay-3">{{ t('landing.heroSub') }}</p>
      <div class="hero-cta anim-fade-up anim-delay-4">
        <router-link to="/spaces" class="brut-btn-orange" style="padding: 16px 36px; font-size: 16px">{{ t('nav.bookEvent') }}</router-link>
        <a href="#spaces" class="brut-btn-secondary" style="padding: 16px 36px; font-size: 16px">{{ t('nav.browseSpaces') }}</a>
      </div>
      <div class="hero-stats anim-fade-up anim-delay-5">
        <div class="stat-item">
          <span class="stat-num">{{ stats.spaces || "—" }}</span>
          <span class="stat-label">{{ t('landing.uniqueSpaces') }}</span>
        </div>
        <div class="stat-sep"></div>
        <div class="stat-item">
          <span class="stat-num">{{ stats.floors || "—" }}</span>
          <span class="stat-label">{{ t('landing.venueFloors') }}</span>
        </div>
        <div class="stat-sep"></div>
        <div class="stat-item">
          <span class="stat-num">{{ stats.maxCapacity || "—" }}</span>
          <span class="stat-label">{{ t('landing.maxCapacity') }}</span>
        </div>
        <div class="stat-sep"></div>
        <div class="stat-item">
          <span class="stat-num">24h</span>
          <span class="stat-label">{{ t('landing.quoteTurnaround') }}</span>
        </div>
      </div>
      <div class="scroll-indicator">
        <span>{{ t('landing.scroll') }}</span>
        <div class="scroll-line"></div>
      </div>
    </section>

    <div class="marquee">
      <div class="marquee-inner">
        <span v-for="n in 2" :key="n"> {{ t('landing.marquee') }} </span>
      </div>
    </div>

    <section id="spaces" class="public-section section-light">
      <div class="section-header">
        <div>
          <div class="section-overline">{{ t('landing.ourSpaces') }}</div>
          <h2 class="section-heading">{{ t('landing.spacesHeading') }}</h2>
          <p class="section-desc">{{ t('landing.spacesDesc') }}</p>
        </div>
        <router-link to="/spaces" class="see-all">{{ t('landing.seeAll') }}</router-link>
      </div>
      <div class="spaces-grid">
        <router-link v-for="(s, i) in featuredSpaces" :key="s.id" to="/spaces" :class="['space-card', 'tone-' + toneFor(i)]">
          <div class="space-visual" :class="{ 'has-layout': hasLayout(s) }">
            <span class="space-index">{{ String(i + 1).padStart(2, "0") }}</span>
            <span class="space-floor">{{ t('landing.floor', { n: s.floor }) }}</span>
            <div v-if="hasLayout(s)" class="space-layout-preview">
              <SpaceArrangement
                :layout-json="s.layout_json"
                :shape="s.shape || 'rect'"
                :name="s.name"
                :width="520"
                :height="200"
                compact
              />
            </div>
            <div class="space-name-overlay">{{ s.name }}</div>
          </div>
          <div class="space-body">
            <div class="space-cap-row">
              <span class="space-cap">{{ t('landing.upToGuests', { count: s.capacity }) }}</span>
            </div>
            <span class="space-cta">{{ t('landing.bookThisSpace') }} <span class="cta-arrow">→</span></span>
          </div>
        </router-link>
      </div>
    </section>

    <section id="how-it-works" class="public-section section-cream">
      <div class="section-header center">
        <div>
          <div class="section-overline">{{ t('landing.process') }}</div>
          <h2 class="section-heading">{{ t('landing.fromInquiry') }}</h2>
          <p class="section-desc">{{ t('landing.processDesc') }}</p>
          <p class="section-desc" style="margin-top: 8px">{{ t('branding.pragmaTeam') }}</p>
        </div>
      </div>
      <div class="steps-grid">
        <div v-for="(step, i) in steps" :key="i" class="step-card">
          <div class="step-top">
            <span class="step-num">{{ i + 1 }}</span>
            <span class="step-icon">{{ step.icon }}</span>
          </div>
          <h3>{{ step.title }}</h3>
          <p>{{ step.desc }}</p>
          <span v-if="i < steps.length - 1" class="step-connector">→</span>
        </div>
      </div>
    </section>

    <section class="public-section section-dark">
      <div class="section-header center">
        <div>
          <div class="section-overline orange">{{ t('landing.features') }}</div>
          <h2 class="section-heading light">{{ t('landing.featuresTitle') }}</h2>
          <p class="section-desc light">{{ t('landing.featuresDesc') }}</p>
        </div>
      </div>
      <div class="features-grid">
        <div v-for="feat in features" :key="feat.title" class="feature-card">
          <span class="feature-icon">{{ feat.icon }}</span>
          <h3>{{ feat.title }}</h3>
          <p>{{ feat.desc }}</p>
        </div>
      </div>
    </section>

    <section class="cta-band">
      <div class="cta-inner">
        <div>
          <h2 class="cta-title">{{ t('landing.ctaTitle') }}</h2>
          <p class="cta-sub">{{ t('landing.ctaSub') }}</p>
        </div>
        <router-link to="/spaces" class="brut-btn-primary cta-btn">{{ t('landing.startBooking') }}</router-link>
      </div>
    </section>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import axios from "axios";
import SpaceArrangement from "../components/SpaceArrangement.vue";

const { t } = useI18n();

const spaces = ref([]);
const featuredSpaces = ref([]);
const stats = ref({ spaces: 0, floors: 0, maxCapacity: 0 });
const tones = ["blue", "orange", "green", "yellow"];

async function enrichSpaces(list) {
  const top = [...list].sort((a, b) => b.capacity - a.capacity).slice(0, 6);
  return Promise.all(
    top.map(async (s) => {
      if (s.layout_json) return s;
      try {
        const { data } = await axios.get(`/api/public/spaces/${s.id}`);
        const detail = data?.data ?? data;
        return { ...s, shape: detail.shape, layout_json: detail.layout_json };
      } catch {
        return s;
      }
    }),
  );
}

function toneFor(i) {
  return tones[i % tones.length];
}

function hasLayout(s) {
  if (!s?.layout_json || s.layout_json === "{}") return false;
  try {
    const items = JSON.parse(s.layout_json);
    return Array.isArray(items) && items.length > 0;
  } catch {
    return false;
  }
}

const steps = computed(() => [
  { icon: "🗺️", title: t('landing.step1Title'), desc: t('landing.step1Desc') },
  { icon: "🗓️", title: t('landing.step2Title'), desc: t('landing.step2Desc') },
  { icon: "📝", title: t('landing.step3Title'), desc: t('landing.step3Desc') },
  { icon: "📡", title: t('landing.step4Title'), desc: t('landing.step4Desc') },
]);

const features = computed(() => [
  { icon: "🗺️", title: t('landing.feat1Title'), desc: t('landing.feat1Desc') },
  { icon: "📅", title: t('landing.feat2Title'), desc: t('landing.feat2Desc') },
  { icon: "🪑", title: t('landing.feat3Title'), desc: t('landing.feat3Desc') },
  { icon: "🔍", title: t('landing.feat4Title'), desc: t('landing.feat4Desc') },
]);

onMounted(async () => {
  try {
    const [spacesRes, floorsRes] = await Promise.all([
      axios.get("/api/public/spaces"),
      axios.get("/api/public/floors"),
    ]);
    const list = spacesRes.data?.data ?? [];
    spaces.value = list;
    featuredSpaces.value = await enrichSpaces(list);
    const floors = floorsRes.data?.data ?? [];
    stats.value = {
      spaces: spacesRes.data?.total ?? list.length,
      floors: floorsRes.data?.total ?? floors.length,
      maxCapacity: list.reduce((max, s) => Math.max(max, s.capacity || 0), 0),
    };
  } catch {}
});
</script>

<style scoped>
.hero {
  width: 100vw;
  min-height: 100vh;
  background: var(--color-cream);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 64px 40px 80px;
  position: relative;
  text-align: center;
  box-sizing: border-box;
}
.hero-label {
  font-size: var(--text-xs);
  font-weight: 700;
  color: var(--color-orange);
  letter-spacing: 0.15em;
  margin-bottom: 24px;
}
.hero-h1 {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0;
}
.hero-line {
  font-size: var(--text-5xl);
  font-weight: 900;
  color: var(--color-black);
  letter-spacing: -0.03em;
  line-height: 1;
}
.hero-line-orange {
  color: var(--color-orange);
}
.hero-sub {
  max-width: 520px;
  font-size: var(--text-base);
  color: var(--color-gray-500);
  margin: 24px 0 32px;
  line-height: 1.6;
}
.hero-cta {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
  justify-content: center;
}
.hero-stats {
  display: flex;
  align-items: center;
  gap: 32px;
  margin-top: 60px;
}
.stat-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}
.stat-num {
  font-size: var(--text-3xl);
  font-weight: 900;
  color: var(--color-black);
}
.stat-label {
  font-size: var(--text-xs);
  font-weight: 700;
  color: var(--color-gray-500);
  letter-spacing: 0.1em;
}
.stat-sep {
  width: 2px;
  height: 48px;
  background: var(--color-black);
}
.scroll-indicator {
  position: absolute;
  bottom: 32px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}
.scroll-indicator span {
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.2em;
  color: var(--color-gray-500);
}
.scroll-line {
  width: 2px;
  height: 40px;
  background: var(--color-black);
  animation: bounceArrow 1.5s infinite;
}

.marquee {
  width: 100vw;
  background: var(--color-black);
  height: 52px;
  display: flex;
  align-items: center;
  overflow: hidden;
  border-top: 3px solid var(--color-orange);
  border-bottom: 3px solid var(--color-orange);
}
.marquee-inner {
  display: flex;
  white-space: nowrap;
  color: var(--color-white);
  font-size: var(--text-base);
  font-weight: 800;
  letter-spacing: 0.08em;
  animation: marquee 32s linear infinite;
}

.section-light { background: var(--color-white); }
.section-cream { background: var(--color-cream); }
.section-dark { background: var(--color-black); }
.section-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  margin-bottom: 56px;
  flex-wrap: wrap;
  gap: 16px;
}
.section-header.center {
  justify-content: center;
  text-align: center;
}
.section-overline {
  font-size: var(--text-xs);
  font-weight: 700;
  color: var(--color-orange);
  letter-spacing: 0.15em;
  margin-bottom: 8px;
}
.section-heading {
  font-size: var(--text-3xl);
  font-weight: 900;
  color: var(--color-black);
  letter-spacing: -0.02em;
}
.section-heading.light { color: var(--color-white); }
.section-desc {
  font-size: var(--text-base);
  color: var(--color-gray-500);
  margin-top: 12px;
  max-width: 480px;
  line-height: 1.6;
}
.section-desc.light {
  color: var(--color-gray-300);
}
.section-header.center .section-desc {
  margin-left: auto;
  margin-right: auto;
}
.see-all {
  font-size: var(--text-base);
  font-weight: 700;
  color: var(--color-black);
  white-space: nowrap;
}
.see-all:hover { color: var(--color-orange); }

.spaces-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 28px;
}
.space-card {
  display: block;
  border: 2px solid var(--color-black);
  box-shadow: 6px 6px 0 var(--color-black);
  background: var(--color-white);
  transition: transform 150ms ease, box-shadow 150ms ease;
  overflow: hidden;
}
.space-card:hover {
  box-shadow: 10px 10px 0 var(--color-orange);
  transform: translate(-3px, -3px);
}
.space-visual {
  position: relative;
  height: 200px;
  display: flex;
  align-items: flex-end;
  padding: 18px;
  border-bottom: 2px solid var(--color-black);
  overflow: hidden;
}
.space-visual.has-layout {
  padding: 0;
  align-items: stretch;
}
.space-layout-preview {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #faf7f1;
}
.space-layout-preview :deep(.arrangement) {
  width: 100%;
  height: 100%;
}
.space-layout-preview :deep(canvas) {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.space-visual.has-layout .space-index {
  z-index: 2;
  top: 10px;
  left: 12px;
  font-size: 32px;
  opacity: 0.25;
}
.space-visual.has-layout .space-floor {
  z-index: 2;
}
.space-visual.has-layout .space-name-overlay {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  z-index: 2;
  padding: 10px 14px;
  font-size: 18px;
  background: linear-gradient(transparent, rgba(255, 255, 255, 0.95) 40%);
}
.tone-blue .space-visual { background: linear-gradient(135deg, #1f6feb33, #1f6feb0d); }
.tone-orange .space-visual { background: linear-gradient(135deg, #ff5c0033, #ff5c000d); }
.tone-green .space-visual { background: linear-gradient(135deg, #00c85333, #00c8530d); }
.tone-yellow .space-visual { background: linear-gradient(135deg, #ffd60044, #ffd6000d); }
.space-index {
  position: absolute;
  top: 14px;
  left: 18px;
  font-size: 40px;
  font-weight: 900;
  color: var(--color-black);
  opacity: 0.12;
  line-height: 1;
}
.space-floor {
  position: absolute;
  top: 16px;
  right: 16px;
  background: var(--color-black);
  color: var(--color-white);
  font-size: 11px;
  font-weight: 700;
  padding: 4px 10px;
  letter-spacing: 0.04em;
}
.space-name-overlay {
  font-size: 28px;
  font-weight: 900;
  color: var(--color-black);
  letter-spacing: -0.02em;
}
.space-body {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.space-cap {
  font-size: var(--text-sm);
  font-weight: 700;
  color: var(--color-gray-900);
}
.space-cta {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-weight: 800;
  font-size: var(--text-sm);
  color: var(--color-orange);
  margin-top: 2px;
}
.space-card:hover .cta-arrow { transform: translateX(4px); }
.cta-arrow { transition: transform 150ms ease; }

.steps-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
}
.step-card {
  position: relative;
  background: var(--color-white);
  border: 2px solid var(--color-black);
  box-shadow: 4px 4px 0 var(--color-black);
  padding: 24px 20px;
}
.step-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.step-num {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-orange);
  color: var(--color-white);
  border: 2px solid var(--color-black);
  font-size: 18px;
  font-weight: 900;
}
.step-icon { font-size: 26px; }
.step-card h3 {
  font-size: var(--text-lg);
  font-weight: 800;
  margin-bottom: 8px;
}
.step-card p {
  font-size: var(--text-sm);
  color: var(--color-gray-500);
  line-height: 1.55;
}
.step-connector {
  position: absolute;
  top: 50%;
  right: -16px;
  transform: translateY(-50%);
  font-size: 22px;
  font-weight: 900;
  color: var(--color-orange);
  z-index: 2;
}

.features-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
}
.feature-card {
  background: var(--color-gray-900);
  border: 2px solid #333;
  box-shadow: 4px 4px 0 var(--color-orange);
  padding: 24px 20px;
}
.feature-icon {
  font-size: 28px;
  display: block;
  margin-bottom: 12px;
}
.feature-card h3 {
  font-size: var(--text-lg);
  font-weight: 800;
  color: var(--color-white);
  margin-bottom: 8px;
}
.feature-card p {
  font-size: var(--text-sm);
  color: var(--color-gray-300);
  line-height: 1.55;
}

.cta-band {
  width: 100vw;
  background: var(--color-orange);
  border-top: 3px solid var(--color-black);
  padding: 64px 40px;
  box-sizing: border-box;
}
.cta-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 32px;
  flex-wrap: wrap;
}
.cta-title {
  font-size: var(--text-2xl);
  font-weight: 900;
  color: var(--color-white);
  letter-spacing: -0.02em;
}
.cta-sub {
  font-size: var(--text-base);
  color: rgba(255, 255, 255, 0.9);
  margin-top: 8px;
  max-width: 520px;
  line-height: 1.5;
}
.cta-btn {
  padding: 16px 36px;
  font-size: 16px;
  box-shadow: 4px 4px 0 var(--color-black);
}

@media (max-width: 900px) {
  .steps-grid { grid-template-columns: repeat(2, 1fr); }
  .step-connector { display: none; }
  .features-grid { grid-template-columns: repeat(2, 1fr); }
}
@media (max-width: 768px) {
  .hero { padding: 80px 16px 60px; }
  .hero-line { font-size: var(--text-3xl); }
  .hero-stats { flex-wrap: wrap; justify-content: center; gap: 20px 32px; }
  .stat-sep { width: 48px; height: 2px; }
  .spaces-grid { grid-template-columns: 1fr; }
  .section-heading { font-size: var(--text-2xl); }
  .cta-inner { flex-direction: column; align-items: flex-start; }
}
@media (max-width: 560px) {
  .steps-grid { grid-template-columns: 1fr; }
  .features-grid { grid-template-columns: 1fr; }
}
</style>
