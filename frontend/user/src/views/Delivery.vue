<template>
  <main class="delivery-page">
    <div class="ambient ambient-top" aria-hidden="true" />
    <div class="ambient ambient-bottom" aria-hidden="true" />

    <section v-if="viewState === 'loading'" class="delivery-card loading-state" aria-hidden="true">
      <div class="skeleton skeleton-code" />
      <div class="skeleton skeleton-twofa" />
    </section>

    <section v-else-if="viewState === 'error'" class="delivery-card error-state" aria-live="polite">
      <div class="error-icon" aria-hidden="true">!</div>
      <h1>{{ t('delivery.invalidTitle') }}</h1>
      <p>{{ errorMessage || t('delivery.invalidHint') }}</p>
      <button class="retry-button" type="button" @click="refresh">
        {{ t('delivery.retry') }}
      </button>
    </section>

    <section v-else-if="latestCode || twofaValue" class="delivery-card" aria-live="polite">
      <div class="credentials">
        <section v-if="latestCode" class="credential-panel code-panel" :aria-label="t('delivery.codeLabel')">
          <div class="panel-heading">
            <div class="panel-icon code-icon" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none">
                <path d="M8 4.75h8A2.25 2.25 0 0 1 18.25 7v10A2.25 2.25 0 0 1 16 19.25H8A2.25 2.25 0 0 1 5.75 17V7A2.25 2.25 0 0 1 8 4.75Z" stroke="currentColor" stroke-width="1.7" />
                <path d="M9 8.25h6M9 11.25h6M10.25 16h3.5" stroke="currentColor" stroke-linecap="round" stroke-width="1.7" />
              </svg>
            </div>
            <span class="panel-label">{{ t('delivery.codeLabel') }}</span>
            <span class="refresh-badge"><span class="refresh-dot" />{{ t('delivery.autoPolling', { seconds: 3 }) }}</span>
          </div>

          <div class="credential-value-row">
            <output class="code-value" :aria-label="t('delivery.codeLabel')">{{ latestCode }}</output>
            <button class="copy-button code-copy" type="button" :aria-label="t('delivery.copy')" @click="copyText(latestCode)">
              <svg v-if="copied !== latestCode" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <rect x="8" y="8" width="11" height="12" rx="2" stroke="currentColor" stroke-width="1.7" />
                <path d="M16 8V6a2 2 0 0 0-2-2H7a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h1" stroke="currentColor" stroke-width="1.7" />
              </svg>
              <svg v-else viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <path d="m5 12.5 4.25 4.25L19 7" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2" />
              </svg>
              <span>{{ copied === latestCode ? t('delivery.copied') : t('delivery.copy') }}</span>
            </button>
          </div>
        </section>

        <section v-if="twofaValue" class="credential-panel twofa-panel" :aria-label="t('delivery.twofaLabel')">
          <div class="panel-heading">
            <div class="panel-icon twofa-icon" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none">
                <path d="M12 3.75 19 6.5v5.1c0 4.2-2.85 7.1-7 8.65-4.15-1.55-7-4.45-7-8.65V6.5l7-2.75Z" stroke="currentColor" stroke-linejoin="round" stroke-width="1.7" />
                <path d="m9 12 2 2 4-4" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="1.7" />
              </svg>
            </div>
            <span class="panel-label">{{ t('delivery.twofaLabel') }}</span>
          </div>

          <div class="credential-value-row">
            <output class="twofa-value">{{ twofaValue }}</output>
            <button class="copy-button twofa-copy" type="button" :aria-label="t('delivery.copy')" @click="copyText(twofaValue)">
              <svg v-if="copied !== twofaValue" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <rect x="8" y="8" width="11" height="12" rx="2" stroke="currentColor" stroke-width="1.7" />
                <path d="M16 8V6a2 2 0 0 0-2-2H7a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h1" stroke="currentColor" stroke-width="1.7" />
              </svg>
              <svg v-else viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <path d="m5 12.5 4.25 4.25L19 7" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2" />
              </svg>
              <span>{{ copied === twofaValue ? t('delivery.copied') : t('delivery.copy') }}</span>
            </button>
          </div>
        </section>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useHead } from '@unhead/vue'
import { deliveryAPI } from '../api'
import { t } from '../api/client'

const route = useRoute()
const token = String(route.params.token || '')
useHead({ title: 'TG接码链接' })

const viewState = ref<'loading' | 'ready' | 'error'>('loading')
const loading = ref(false)
const errorMessage = ref('')
const copied = ref('')
const timer = ref<number | undefined>()
const copyTimer = ref<number | undefined>()
const state = ref({
  has_twofa: false,
  twofa: '',
  phase: '',
  seconds_left: 0,
  codes: [] as { code: string; received_at?: string }[],
  allow_downloads: false,
})

const latestCode = computed(() => {
  const codes = state.value.codes || []
  return String(codes[codes.length - 1]?.code || '').trim()
})
const twofaValue = computed(() => state.value.has_twofa ? String(state.value.twofa || '').trim() : '')

async function refresh() {
  if (loading.value) return
  if (!token) {
    viewState.value = 'error'
    errorMessage.value = t('delivery.invalidHint')
    return
  }

  loading.value = true
  try {
    const response = await deliveryAPI.getState(token)
    state.value = response.data.data
    viewState.value = 'ready'
    errorMessage.value = ''
  } catch (error: any) {
    if (viewState.value !== 'ready') {
      viewState.value = 'error'
      errorMessage.value = error?.message || t('delivery.invalidHint')
    }
  } finally {
    loading.value = false
  }
}

async function openCode() {
  try {
    await deliveryAPI.openCode(token)
    await refresh()
  } catch {
    // Keep showing the last real response; the next automatic poll will retry.
  }
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    copied.value = text
    if (copyTimer.value) window.clearTimeout(copyTimer.value)
    copyTimer.value = window.setTimeout(() => { copied.value = '' }, 1600)
  } catch {
    copied.value = ''
  }
}

onMounted(async () => {
  await refresh()
  if (viewState.value === 'ready') {
    await openCode()
    timer.value = window.setInterval(() => { void refresh() }, 3000)
  }
})

onBeforeUnmount(() => {
  if (timer.value) window.clearInterval(timer.value)
  if (copyTimer.value) window.clearTimeout(copyTimer.value)
})
</script>

<style scoped>
.delivery-page {
  position: relative;
  display: grid;
  min-height: 100vh;
  min-height: 100svh;
  overflow: hidden;
  place-items: center;
  padding: 32px 20px;
  color: #19243a;
  background: #f4f6fb;
  isolation: isolate;
}

.ambient {
  position: absolute;
  z-index: -1;
  width: 460px;
  height: 460px;
  border-radius: 50%;
  filter: blur(1px);
  pointer-events: none;
}

.ambient-top {
  top: -330px;
  right: -120px;
  background: radial-gradient(circle, rgb(120 147 255 / 16%), rgb(120 147 255 / 0%) 70%);
}

.ambient-bottom {
  bottom: -360px;
  left: -170px;
  background: radial-gradient(circle, rgb(129 167 255 / 13%), rgb(129 167 255 / 0%) 70%);
}

.delivery-card {
  width: min(100%, 560px);
  padding: 18px;
  border: 1px solid #e5eaf3;
  border-radius: 28px;
  background: rgb(255 255 255 / 92%);
  box-shadow: 0 24px 80px rgb(28 43 74 / 10%), 0 3px 10px rgb(28 43 74 / 3%);
  backdrop-filter: blur(18px);
}

.credentials {
  display: grid;
  gap: 14px;
}

.credential-panel {
  min-width: 0;
  padding: 20px 21px;
  border: 1px solid;
  border-radius: 20px;
}

.code-panel {
  border-color: #e0e7f8;
  background: linear-gradient(145deg, #f8faff 0%, #f3f6ff 100%);
}

.twofa-panel {
  border-color: #eee4d1;
  background: linear-gradient(145deg, #fffdf8 0%, #fff8ec 100%);
}

.panel-heading,
.credential-value-row {
  display: flex;
  align-items: center;
}

.panel-heading {
  min-height: 30px;
  gap: 10px;
}

.panel-icon {
  display: grid;
  width: 30px;
  height: 30px;
  flex: 0 0 30px;
  place-items: center;
  border-radius: 10px;
}

.panel-icon svg,
.copy-button svg {
  width: 18px;
  height: 18px;
}

.code-icon {
  color: #455fc2;
  background: #e9eeff;
}

.twofa-icon {
  color: #9a7541;
  background: #f6ecd9;
}

.panel-label {
  color: #66748f;
  font-size: 13px;
  font-weight: 700;
  letter-spacing: 0.04em;
}

.refresh-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-left: auto;
  color: #72809a;
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;
}

.refresh-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #41b889;
  box-shadow: 0 0 0 3px rgb(65 184 137 / 12%);
}

.credential-value-row {
  min-height: 60px;
  justify-content: space-between;
  gap: 12px;
  margin-top: 12px;
}

.code-value,
.twofa-value {
  min-width: 0;
  color: #263d83;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', monospace;
  font-weight: 750;
  line-height: 1.2;
  overflow-wrap: anywhere;
}

.code-value {
  font-size: clamp(32px, 8vw, 48px);
  letter-spacing: 0.14em;
}

.twofa-value {
  color: #624b28;
  font-size: clamp(21px, 5vw, 29px);
  letter-spacing: 0.055em;
}

.copy-button {
  display: inline-flex;
  min-height: 40px;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  gap: 7px;
  padding: 0 12px;
  border: 1px solid;
  border-radius: 12px;
  background: rgb(255 255 255 / 70%);
  font: inherit;
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
  transition: background 140ms ease, transform 140ms ease, box-shadow 140ms ease;
}

.copy-button:hover {
  transform: translateY(-1px);
  background: #fff;
  box-shadow: 0 5px 12px rgb(27 42 73 / 7%);
}

.copy-button:focus-visible,
.retry-button:focus-visible {
  outline: 3px solid rgb(76 112 224 / 28%);
  outline-offset: 3px;
}

.code-copy {
  border-color: #dbe3f5;
  color: #53638b;
}

.twofa-copy {
  border-color: #e9dcc2;
  color: #82683e;
}

.loading-state {
  display: grid;
  gap: 14px;
}

.skeleton {
  border: 1px solid #edf0f5;
  border-radius: 20px;
  background: linear-gradient(100deg, #f5f7fb 25%, #edf1f8 40%, #f5f7fb 60%);
  background-size: 200% 100%;
  animation: shimmer 1.3s ease-in-out infinite;
}

.skeleton-code {
  height: 126px;
}

.skeleton-twofa {
  height: 98px;
}

.error-state {
  padding: 24px 12px 20px;
  text-align: center;
}

.error-icon {
  display: grid;
  width: 44px;
  height: 44px;
  margin: 0 auto 14px;
  place-items: center;
  border-radius: 15px;
  color: #bd5360;
  background: #fff0f1;
  font-size: 22px;
  font-weight: 700;
}

.error-state h1 {
  margin: 0;
  color: #27334a;
  font-size: 17px;
}

.error-state p {
  margin: 8px 0 0;
  color: #78849a;
  font-size: 13px;
  line-height: 1.6;
}

.retry-button {
  min-height: 40px;
  margin-top: 18px;
  padding: 0 16px;
  border: 0;
  border-radius: 12px;
  color: #fff;
  background: #405eb8;
  font: inherit;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
}

@keyframes shimmer {
  to { background-position-x: -200%; }
}

@media (max-width: 480px) {
  .delivery-page {
    padding: 18px 12px;
  }

  .delivery-card {
    padding: 11px;
    border-radius: 24px;
  }

  .credential-panel {
    padding: 17px 15px;
    border-radius: 17px;
  }

  .panel-heading {
    gap: 8px;
  }

  .refresh-badge {
    font-size: 10px;
  }

  .copy-button {
    min-height: 36px;
    gap: 5px;
    padding: 0 9px;
    font-size: 11px;
  }
}

@media (prefers-reduced-motion: reduce) {
  *,
  *::before,
  *::after {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
  }
}
</style>
