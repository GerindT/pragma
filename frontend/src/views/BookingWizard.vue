<template>
  <div class="wizard-wrapper">
    <!-- ═══════════════ PROGRESS BAR ═══════════════ -->
    <div class="wizard-progress-bar">
      <div class="progress-steps">
        <div
          v-for="(label, idx) in stepLabels"
          :key="idx"
          class="progress-step"
          :class="stepClass(idx + 1)"
        >
          <div class="step-circle">
            <span v-if="idx + 1 < step">✓</span>
            <span v-else>{{ idx + 1 }}</span>
          </div>
          <span class="step-label">{{ label }}</span>
        </div>
      </div>
      <div class="progress-track">
        <div class="progress-fill" :style="{ width: ((step - 1) / 4) * 100 + '%' }"></div>
      </div>
    </div>

    <!-- ═══════════════ WIZARD CARD ═══════════════ -->
    <div class="wizard-card" :key="step">
      <!-- STEP 1 — Event Details -->
      <div v-if="step === 1" class="wizard-step slide-in-right">
        <h2 class="step-heading">Event Details</h2>
        <p class="step-sub">Tell us about your event</p>
        <div class="form-group">
          <label>Event Name *</label>
          <input v-model="form.eventName" placeholder="e.g. Tech Conference 2026" :class="{ 'input-err': errors.eventName }" />
          <span v-if="errors.eventName" class="field-error shake">{{ errors.eventName }}</span>
        </div>
        <div class="form-group">
          <label>Event Type *</label>
          <select v-model="form.eventType" :class="{ 'input-err': errors.eventType }">
            <option value="">Select type...</option>
            <option value="conference">Conference</option>
            <option value="workshop">Workshop</option>
            <option value="exhibition">Exhibition</option>
            <option value="performance">Performance</option>
            <option value="private">Private</option>
            <option value="community">Community</option>
          </select>
          <span v-if="errors.eventType" class="field-error shake">{{ errors.eventType }}</span>
        </div>
        <div class="form-row">
          <div class="form-group">
            <label>Event Date *</label>
            <input type="date" v-model="form.eventDate" :min="today" :class="{ 'input-err': errors.eventDate }" />
            <span v-if="errors.eventDate" class="field-error shake">{{ errors.eventDate }}</span>
          </div>
          <div class="form-group">
            <label>End Date *</label>
            <input type="date" v-model="form.endDate" :min="form.eventDate || today" :class="{ 'input-err': errors.endDate }" />
            <span v-if="errors.endDate" class="field-error shake">{{ errors.endDate }}</span>
          </div>
        </div>
        <div class="form-group">
          <label>Attendees *</label>
          <div class="stepper">
            <button class="stepper-btn" @click="decrementAttendees" :disabled="form.attendees <= 1">−</button>
            <span class="stepper-value">{{ form.attendees }}</span>
            <button class="stepper-btn" @click="form.attendees++">+</button>
          </div>
          <span v-if="errors.attendees" class="field-error shake">{{ errors.attendees }}</span>
        </div>
        <div class="form-group">
          <label>AV Equipment Required</label>
          <div class="toggle-group">
            <button class="toggle-btn" :class="{ active: form.avRequired === true }" @click="form.avRequired = true">Yes</button>
            <button class="toggle-btn" :class="{ active: form.avRequired === false }" @click="form.avRequired = false">No</button>
          </div>
        </div>
        <div class="form-group">
          <label>Catering Required</label>
          <div class="toggle-group">
            <button class="toggle-btn" :class="{ active: form.catering === true }" @click="form.catering = true">Yes</button>
            <button class="toggle-btn" :class="{ active: form.catering === false }" @click="form.catering = false">No</button>
          </div>
        </div>
        <div class="form-group">
          <label>Special Requirements <span class="optional">(optional)</span></label>
          <textarea v-model="form.specialReqs" placeholder="Any special setup, accessibility needs, etc." rows="3"></textarea>
        </div>
      </div>

      <!-- STEP 2 — Choose Space -->
      <div v-if="step === 2" class="wizard-step slide-in-right">
        <h2 class="step-heading">Choose a Space</h2>
        <p class="step-sub">Available spaces for {{ form.attendees }} attendees on {{ form.eventDate }}</p>

        <div v-if="spacesLoading" class="loading-state">
          <div class="loading-spinner"></div>
          <p>Checking availability...</p>
        </div>

        <div v-else-if="availableSpaces.length === 0 && tooSmallSpaces.length === 0" class="empty-state">
          <p class="empty-icon">📅</p>
          <p class="empty-text">No spaces available for your date.</p>
          <p class="empty-hint">Contact us for custom arrangements</p>
        </div>

        <div v-else class="spaces-grid">
          <div
            v-for="space in allDisplaySpaces"
            :key="space.id"
            class="space-card-wizard"
            :class="{
              'space-available': space.usable,
              'space-too-small': !space.usable && space.tooSmall,
              'space-selected': selectedSpace?.id === space.id,
              'space-disabled': !space.selectable
            }"
            @click="selectSpace(space)"
          >
            <div class="space-card-header">
              <h3 class="space-card-name">{{ space.name }}</h3>
              <span v-if="space.usable" class="badge badge-available">Available</span>
              <span v-else-if="space.tooSmall" class="badge badge-too-small">Too Small</span>
              <span v-else class="badge badge-unavailable">Unavailable</span>
            </div>
            <div class="space-card-meta">
              <span>🏢 Floor {{ space.floor }}</span>
              <span>👥 Capacity: {{ space.capacity }}</span>
            </div>
            <p v-if="space.tooSmall" class="space-hint">This space is too small for {{ form.attendees }} attendees.</p>
            <p v-else-if="!space.usable && !space.tooSmall" class="space-hint">Date conflict — not available.</p>
          </div>
        </div>
      </div>

      <!-- STEP 3 — Your Info -->
      <div v-if="step === 3" class="wizard-step slide-in-right">
        <h2 class="step-heading">Your Information</h2>
        <p class="step-sub">How can we reach you?</p>

        <div v-if="auth.isLoggedIn" class="saved-info-banner">
          <span>✓</span> Using saved info — {{ auth.user?.name }} ({{ auth.user?.email }})
        </div>

        <template v-else>
          <div class="form-group">
            <label>Full Name *</label>
            <input v-model="form.name" placeholder="Your name" :class="{ 'input-err': errors.name }" />
            <span v-if="errors.name" class="field-error shake">{{ errors.name }}</span>
          </div>
          <div class="form-group">
            <label>Email *</label>
            <input v-model="form.email" type="email" placeholder="you@example.com" :class="{ 'input-err': errors.email }" />
            <span v-if="errors.email" class="field-error shake">{{ errors.email }}</span>
          </div>
          <div class="form-group">
            <label>Phone *</label>
            <input v-model="form.phone" placeholder="+355 ..." :class="{ 'input-err': errors.phone }" />
            <span v-if="errors.phone" class="field-error shake">{{ errors.phone }}</span>
          </div>
          <div class="form-group">
            <label>Company <span class="optional">(optional)</span></label>
            <input v-model="form.company" placeholder="Your company" />
          </div>
          <div class="form-group">
            <label class="checkbox-label">
              <input type="checkbox" v-model="createAccount" />
              Create an account to track your request
            </label>
          </div>
          <div v-if="createAccount" class="form-group">
            <label>Password *</label>
            <input v-model="form.password" type="password" placeholder="Choose a password" :class="{ 'input-err': errors.password }" />
            <span v-if="errors.password" class="field-error shake">{{ errors.password }}</span>
          </div>
          <div v-if="createAccount" class="form-group">
            <label>Confirm Password *</label>
            <input v-model="form.confirmPassword" type="password" placeholder="Repeat password" :class="{ 'input-err': errors.confirmPassword }" />
            <span v-if="errors.confirmPassword" class="field-error shake">{{ errors.confirmPassword }}</span>
          </div>
        </template>

        <div class="form-group">
          <label>How did you hear about us?</label>
          <select v-model="form.source">
            <option value="">Select...</option>
            <option value="social_media">Social Media</option>
            <option value="search">Search Engine</option>
            <option value="friend">Friend / Colleague</option>
            <option value="event">Previous Event</option>
            <option value="press">Press / Article</option>
            <option value="other">Other</option>
          </select>
        </div>
      </div>

      <!-- STEP 4 — Review -->
      <div v-if="step === 4" class="wizard-step slide-in-right">
        <h2 class="step-heading">Review Your Request</h2>
        <p class="step-sub">Double-check everything before submitting</p>

        <div class="review-card">
          <div class="review-section">
            <div class="review-section-header">
              <h3>Event Details</h3>
              <button class="edit-link" @click="step = 1">Edit</button>
            </div>
            <div class="review-row"><span class="review-label">Event Name</span><span>{{ form.eventName }}</span></div>
            <div class="review-row"><span class="review-label">Type</span><span class="capitalize">{{ form.eventType }}</span></div>
            <div class="review-row"><span class="review-label">Date</span><span>{{ form.eventDate }} — {{ form.endDate }}</span></div>
            <div class="review-row"><span class="review-label">Attendees</span><span>{{ form.attendees }}</span></div>
            <div class="review-row"><span class="review-label">AV Required</span><span>{{ form.avRequired ? 'Yes' : 'No' }}</span></div>
            <div class="review-row"><span class="review-label">Catering</span><span>{{ form.catering ? 'Yes' : 'No' }}</span></div>
            <div v-if="form.specialReqs" class="review-row"><span class="review-label">Special Reqs</span><span>{{ form.specialReqs }}</span></div>
          </div>

          <div class="review-section">
            <div class="review-section-header">
              <h3>Space</h3>
              <button class="edit-link" @click="step = 2">Edit</button>
            </div>
            <div v-if="selectedSpace" class="review-row"><span class="review-label">Space</span><span>{{ selectedSpace.name }} (Floor {{ selectedSpace.floor }}, Cap. {{ selectedSpace.capacity }})</span></div>
            <div v-else class="review-row"><span class="review-label">Space</span><span class="text-muted">None selected</span></div>
          </div>

          <div class="review-section">
            <div class="review-section-header">
              <h3>Your Info</h3>
              <button v-if="!auth.isLoggedIn" class="edit-link" @click="step = 3">Edit</button>
            </div>
            <div class="review-row"><span class="review-label">Name</span><span>{{ auth.isLoggedIn ? auth.user?.name : form.name }}</span></div>
            <div class="review-row"><span class="review-label">Email</span><span>{{ auth.isLoggedIn ? auth.user?.email : form.email }}</span></div>
            <div v-if="!auth.isLoggedIn" class="review-row"><span class="review-label">Phone</span><span>{{ form.phone }}</span></div>
            <div v-if="!auth.isLoggedIn && form.company" class="review-row"><span class="review-label">Company</span><span>{{ form.company }}</span></div>
            <div v-if="form.source" class="review-row"><span class="review-label">Heard From</span><span class="capitalize">{{ form.source.replace('_', ' ') }}</span></div>
          </div>
        </div>

        <div class="terms-row">
          <label class="checkbox-label">
            <input type="checkbox" v-model="termsAccepted" />
            I agree to the <a href="#" @click.prevent="showTerms">terms and conditions</a>
          </label>
          <span v-if="errors.terms" class="field-error shake">{{ errors.terms }}</span>
        </div>
      </div>

      <!-- STEP 5 — Confirmation -->
      <div v-if="step === 5" class="wizard-step confirmation-step">
        <div class="checkmark-container">
          <svg class="checkmark-svg" width="120" height="120" viewBox="0 0 52 52">
            <circle class="checkmark-circle" cx="26" cy="26" r="24" fill="none" stroke="var(--color-brand)" stroke-width="3"></circle>
            <path class="checkmark-check" fill="none" stroke="var(--color-brand)" stroke-width="3" d="M14 27l7 7 16-16"></path>
          </svg>
        </div>
        <h2 class="confirm-heading">Your request submitted!</h2>
        <p class="confirm-ref">Reference: <span class="ref-box">{{ referenceNumber }}</span></p>
        <p v-if="accountCreated" class="confirm-account">Account created — check your email to verify.</p>
        <p class="confirm-note">We'll review your request and get back to you within 48 hours.</p>
        <div class="confirm-actions">
          <button class="btn-primary" @click="resetWizard">Submit Another</button>
          <router-link to="/spaces" class="btn-ghost">Browse Spaces</router-link>
        </div>
      </div>
    </div>

    <!-- ═══════════════ NAVIGATION ═══════════════ -->
    <div v-if="step < 5" class="wizard-nav">
      <button v-if="step > 1" class="btn-ghost" @click="prevStep">← Back</button>
      <div v-else></div>
      <button
        v-if="step < 4"
        class="btn-primary pulse-once"
        @click="nextStep"
      >
        Continue →
      </button>
      <button
        v-if="step === 4"
        class="btn-primary"
        :disabled="submitting"
        @click="submitRequest"
      >
        {{ submitting ? 'Submitting...' : 'Submit Request' }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch, nextTick } from 'vue'
import axios from 'axios'
import { useAuthStore } from '../stores/auth'
import { launchConfetti } from '../animations/confetti'

const customerAuth = useAuthStore()

// ── Reactive State ──
const step = ref(1)
const stepLabels = ['Event Details', 'Choose Space', 'Your Info', 'Review', 'Done']

const form = reactive({
  eventName: '',
  eventType: '',
  eventDate: '',
  endDate: '',
  attendees: 1,
  avRequired: null,
  catering: null,
  specialReqs: '',
  name: '',
  email: '',
  phone: '',
  company: '',
  password: '',
  confirmPassword: '',
  source: '',
})

const createAccount = ref(false)
const termsAccepted = ref(false)
const errors = reactive({})
const submitting = ref(false)

// Space selection
const availableSpaces = ref([])
const tooSmallSpaces = ref([])
const unavailableSpaces = ref([])
const spacesLoading = ref(false)
const selectedSpace = ref(null)

// Confirmation
const referenceNumber = ref('')
const accountCreated = ref(false)

const today = computed(() => new Date().toISOString().split('T')[0])

// ── Space display list ──
const allDisplaySpaces = computed(() => {
  const withMeta = [
    ...availableSpaces.value.map(s => ({ ...s, usable: true, tooSmall: false, selectable: true })),
    ...tooSmallSpaces.value.map(s => ({ ...s, usable: false, tooSmall: true, selectable: false })),
    ...unavailableSpaces.value.map(s => ({ ...s, usable: false, tooSmall: false, selectable: false })),
  ]
  // Sort: available first, then too-small, then unavailable
  return withMeta.sort((a, b) => {
    if (a.selectable && !b.selectable) return -1
    if (!a.selectable && b.selectable) return 1
    return 0
  })
})

// ── Step class for progress circles ──
function stepClass(n) {
  if (n < step.value) return 'step-done'
  if (n === step.value) return 'step-current'
  return 'step-future'
}

// ── Attendees stepper ──
function decrementAttendees() {
  if (form.attendees > 1) form.attendees--
}

// ── Space selection ──
function selectSpace(space) {
  if (!space.selectable) return
  selectedSpace.value = space
}

// ── Validation ──
function validateStep1() {
  clearErrors()
  let valid = true
  if (!form.eventName.trim()) { errors.eventName = 'Event name is required'; valid = false }
  if (!form.eventType) { errors.eventType = 'Select an event type'; valid = false }
  if (!form.eventDate) { errors.eventDate = 'Select a date'; valid = false }
  else if (form.eventDate < today.value) { errors.eventDate = 'Date must be in the future'; valid = false }
  if (!form.endDate) { errors.endDate = 'Select an end date'; valid = false }
  else if (form.endDate < form.eventDate) { errors.endDate = 'End date must be after start date'; valid = false }
  if (!form.attendees || form.attendees < 1) { errors.attendees = 'At least 1 attendee required'; valid = false }
  if (form.avRequired === null) { errors.avRequired = 'Select Yes or No'; valid = false }
  if (form.catering === null) { errors.catering = 'Select Yes or No'; valid = false }
  return valid
}

function validateStep3() {
  if (auth.isLoggedIn) return true
  clearErrors()
  let valid = true
  if (!form.name.trim()) { errors.name = 'Name is required'; valid = false }
  if (!form.email.trim()) { errors.email = 'Email is required'; valid = false }
  else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) { errors.email = 'Invalid email'; valid = false }
  if (!form.phone.trim()) { errors.phone = 'Phone is required'; valid = false }
  if (createAccount.value) {
    if (!form.password) { errors.password = 'Password is required'; valid = false }
    else if (form.password.length < 6) { errors.password = 'Min 6 characters'; valid = false }
    if (form.password !== form.confirmPassword) { errors.confirmPassword = 'Passwords do not match'; valid = false }
  }
  return valid
}

function clearErrors() {
  Object.keys(errors).forEach(k => delete errors[k])
}

// ── Navigation ──
async function nextStep() {
  if (step.value === 1) {
    if (!validateStep1()) return
    await fetchSpaces()
    step.value = 2
  } else if (step.value === 2) {
    step.value = 3
  } else if (step.value === 3) {
    if (!validateStep3()) return
    step.value = 4
  }
}

function prevStep() {
  clearErrors()
  if (step.value > 1) step.value--
}

// ── API: Fetch available spaces ──
async function fetchSpaces() {
  spacesLoading.value = true
  availableSpaces.value = []
  tooSmallSpaces.value = []
  unavailableSpaces.value = []
  selectedSpace.value = null

  try {
    const { data } = await axios.get('/api/public/spaces/available', {
      params: { date: form.eventDate, attendees: form.attendees }
    })
    const items = data?.data ?? (Array.isArray(data) ? data : [])
    availableSpaces.value = items.filter((s) => s.available !== false)
    unavailableSpaces.value = items.filter((s) => s.available === false)
  } catch (e) {
    // On error, try to load all spaces and mark them
    try {
      const { data: allData } = await axios.get('/api/public/spaces')
      const all = allData?.data ?? (Array.isArray(allData) ? allData : [])
      // Assume all are available if we can't check
      availableSpaces.value = all.filter(s => s.capacity >= form.attendees)
      tooSmallSpaces.value = all.filter(s => s.capacity < form.attendees)
    } catch (_) {
      // silent
    }
  } finally {
    spacesLoading.value = false
  }
}

// ── Submit ──
async function submitRequest() {
  if (!termsAccepted.value) {
    errors.terms = 'Please accept the terms and conditions'
    return
  }
  if (!selectedSpace.value) {
    errors.space = 'Please select a space'
    return
  }
  clearErrors()
  submitting.value = true

  const payload = {
    event_name: form.eventName,
    event_type: form.eventType,
    event_date: form.eventDate,
    end_date: form.endDate,
    attendees: form.attendees,
    av_required: form.avRequired,
    catering: form.catering,
    special_requirements: form.specialReqs || null,
    space_id: selectedSpace.value.id,
    source: form.source || null,
  }

  if (!auth.isLoggedIn) {
    payload.name = form.name
    payload.email = form.email
    payload.phone = form.phone
    payload.company = form.company || null
  }

  try {
    // If creating an account, register first
    if (createAccount.value && !auth.isLoggedIn) {
      await auth.register({
        name: form.name,
