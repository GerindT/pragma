<template>
  <div class="public-root">
    <nav class="pubnav" :class="{ scrolled }">
      <router-link to="/" class="pubnav-logo">
        <span class="logo-main">{{ LOGO_MAIN }}</span>
        <span class="logo-x">×</span>
        <span class="logo-sub">{{ LOGO_SUB }}</span>
      </router-link>

      <div class="pubnav-center">
        <router-link to="/spaces" class="pubnav-link"> <span>{{ t('nav.browseSpaces') }}</span><span class="link-line"></span> </router-link>
        <router-link to="/#how-it-works" class="pubnav-link"> <span>{{ t('nav.howItWorks') }}</span><span class="link-line"></span> </router-link>
        <router-link to="/track" class="pubnav-link"> <span>{{ t('nav.trackRequest') }}</span><span class="link-line"></span> </router-link>
      </div>

      <div class="pubnav-right">
        <LanguageSwitcher />
        <template v-if="auth.isLoggedIn">
          <router-link v-if="auth.isCustomer" to="/customer" class="pubnav-link"><span>{{ t('nav.myDashboard') }}</span><span class="link-line"></span></router-link>
          <router-link v-if="auth.isCustomer" to="/track" class="pubnav-link"><span>{{ t('nav.myRequests') }}</span><span class="link-line"></span></router-link>
          <router-link v-if="auth.isStaff" to="/admin" class="pubnav-link"><span>{{ t('nav.adminPanel') }}</span><span class="link-line"></span></router-link>
          <router-link to="/spaces" class="brut-btn-orange brut-btn-sm">{{ t('nav.bookEvent') }}</router-link>
          <button class="pubnav-avatar" @click="auth.logout()">{{ auth.user?.name?.charAt(0) }}</button>
        </template>
        <template v-else>
          <router-link to="/register" class="pubnav-link"><span>{{ t('nav.register') }}</span><span class="link-line"></span></router-link>
          <router-link to="/login" class="pubnav-link"><span>{{ t('nav.signIn') }}</span><span class="link-line"></span></router-link>
          <router-link to="/spaces" class="brut-btn-orange brut-btn-sm">{{ t('nav.bookEvent') }}</router-link>
        </template>
      </div>

      <button class="hamburger" :class="{ open: menuOpen }" @click="menuOpen = !menuOpen"><span></span><span></span><span></span></button>
    </nav>

    <div class="menu-overlay" :class="{ open: menuOpen }" @click="menuOpen = false">
      <div class="menu-links" @click.stop>
        <LanguageSwitcher style="margin-bottom: 16px" />
        <router-link to="/spaces" class="menu-link anim-fade-up" @click="menuOpen = false">{{ t('nav.browseSpaces') }}</router-link>
        <router-link to="/#how-it-works" class="menu-link anim-fade-up anim-delay-1" @click="menuOpen = false">{{ t('nav.howItWorks') }}</router-link>
        <router-link to="/track" class="menu-link anim-fade-up anim-delay-2" @click="menuOpen = false">{{ t('nav.trackRequest') }}</router-link>
        <template v-if="!auth.isLoggedIn">
          <router-link to="/register" class="menu-link anim-fade-up anim-delay-3" @click="menuOpen = false">{{ t('nav.register') }}</router-link>
          <router-link to="/login" class="menu-link anim-fade-up anim-delay-4" @click="menuOpen = false">{{ t('nav.signIn') }}</router-link>
          <router-link to="/spaces" class="brut-btn-orange menu-cta anim-fade-up anim-delay-5" @click="menuOpen = false">{{ t('nav.bookEvent') }}</router-link>
        </template>
      </div>
    </div>

    <main class="pubmain">
      <router-view />
    </main>

    <footer v-if="showFooter" class="pubfoot">
      <div class="foot-left">
        <div class="logo-main" style="font-size: 18px; color: var(--color-white)">{{ LOGO_MAIN }}</div>
        <div class="logo-sub" style="font-size: 14px; color: var(--color-orange)">{{ LOGO_SUB }}</div>
        <p style="margin-top: 8px; font-size: 13px; color: var(--color-gray-500)">{{ t('branding.tagline') }}</p>
      </div>
      <div class="foot-links">
        <router-link to="/spaces">{{ t('nav.spaces') }}</router-link>
        <router-link to="/track">{{ t('nav.trackRequest') }}</router-link>
        <a :href="'mailto:' + CONTACT_EMAIL">{{ t('nav.contact') }}</a>
      </div>
    </footer>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from "vue";
import { useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import { useAuthStore } from "../stores/auth";
import { LOGO_MAIN, LOGO_SUB, CONTACT_EMAIL } from "../constants/branding";
import LanguageSwitcher from "../components/LanguageSwitcher.vue";

const { t } = useI18n();
const auth = useAuthStore();
const route = useRoute();
const scrolled = ref(false);
const menuOpen = ref(false);

const showFooter = computed(() => !["SpacesBook", "BookingWizard"].includes(route.name));

function onScroll() {
  scrolled.value = window.scrollY > 10;
}
onMounted(() => window.addEventListener("scroll", onScroll, { passive: true }));
onUnmounted(() => window.removeEventListener("scroll", onScroll));
</script>

<style scoped>
.public-root {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.pubnav {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 64px;
  z-index: 999;
  background: var(--color-white);
  border-bottom: 3px solid var(--color-black);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 40px;
  box-sizing: border-box;
  transition: box-shadow 200ms;
}
.pubnav.scrolled {
  box-shadow: 0 4px 0px var(--color-black);
}

.pubnav-logo {
  display: flex;
  align-items: baseline;
  gap: 6px;
  text-decoration: none;
}
.logo-main {
  font-size: 20px;
  font-weight: 900;
  color: var(--color-black);
  letter-spacing: -0.02em;
}
.logo-x {
  font-size: 18px;
  font-weight: 900;
  color: var(--color-orange);
}
.logo-sub {
  font-size: 18px;
  font-weight: 900;
  color: var(--color-orange);
}

.pubnav-center {
  display: flex;
  gap: 32px;
  position: absolute;
  left: 50%;
  transform: translateX(-50%);
}
.pubnav-link {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-black);
  text-decoration: none;
  position: relative;
  padding-bottom: 4px;
}
.link-line {
  position: absolute;
  bottom: -2px;
  left: 0;
  width: 0;
  height: 2px;
  background: var(--color-orange);
  transition: width 200ms ease;
}
.pubnav-link:hover .link-line,
.pubnav-link.router-link-active .link-line {
  width: 100%;
}

.pubnav-right {
  display: flex;
  align-items: center;
  gap: 16px;
}
.pubnav-avatar {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: var(--color-orange);
  color: var(--color-white);
  border: 2px solid var(--color-black);
  font-weight: 700;
  font-size: 14px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: var(--font-body);
}

.hamburger {
  display: none;
  background: none;
  border: none;
  cursor: pointer;
  padding: 8px;
  z-index: 1001;
}
.hamburger span {
  display: block;
  width: 24px;
  height: 2px;
  background: var(--color-black);
  margin: 5px 0;
  transition: all 300ms;
}
.hamburger.open span:nth-child(1) {
  transform: rotate(45deg) translate(5px, 5px);
}
.hamburger.open span:nth-child(2) {
  opacity: 0;
}
.hamburger.open span:nth-child(3) {
  transform: rotate(-45deg) translate(5px, -5px);
}

.menu-overlay {
  display: none;
  position: fixed;
  inset: 0;
  background: var(--color-black);
  z-index: 998;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 24px;
}
.menu-overlay.open {
  display: flex;
}
.menu-link {
  font-size: 32px;
  font-weight: 700;
  color: var(--color-white);
  text-decoration: none;
}
.menu-link:hover {
  color: var(--color-orange);
}
.menu-cta {
  font-size: 18px !important;
  padding: 14px 40px !important;
  width: 260px;
  text-align: center;
}

.pubmain {
  flex: 1;
  padding-top: 64px;
  width: 100%;
}

.pubfoot {
  background: var(--color-black);
  border-top: 3px solid var(--color-orange);
  padding: 48px 40px;
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  flex-wrap: wrap;
  gap: 32px;
  width: 100%;
  box-sizing: border-box;
}
.foot-links {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.foot-links a {
  color: var(--color-gray-300);
  font-size: 14px;
  font-weight: 600;
  text-decoration: none;
}
.foot-links a:hover {
  color: var(--color-orange);
}

@media (max-width: 768px) {
  .pubnav {
    padding: 0 16px;
  }
  .pubnav-center,
  .pubnav-right {
    display: none;
  }
  .hamburger {
    display: block;
  }
  .pubfoot {
    padding: 32px 16px;
    flex-direction: column;
  }
}
</style>
