<template>
  <div class="neon-scope">
    <header class="neon-header">
      <div class="neon-header__inner">
        <RouterLink to="/" class="neon-brand" :aria-label="brandName">
          <img v-if="brandLogo" :src="brandLogo" :alt="brandName" />
          <span v-else class="neon-brand__mark"><Sparkles aria-hidden="true" /></span>
          <span class="neon-brand__name">{{ brandName }}</span>
        </RouterLink>

        <nav class="neon-nav" :aria-label="t('nav.products')">
          <RouterLink :to="productsLocation" class="neon-nav__primary"><LayoutGrid aria-hidden="true" />{{ t('nav.products') }}</RouterLink>
          <template v-for="item in secondaryNavItems" :key="item.key">
            <RouterLink v-if="item.type === 'route'" :to="item.path" class="neon-nav__link">{{ item.label }}</RouterLink>
            <a v-else :href="item.path" :target="item.target" rel="noopener noreferrer" class="neon-nav__link">{{ item.label }}</a>
          </template>
        </nav>

        <div class="neon-header__actions">
          <button class="neon-icon-button neon-language" type="button" :aria-label="t('navbar.selectLanguage')" @click="cycleLanguage">
            <Languages aria-hidden="true" /><span>{{ localeLabel }}</span>
          </button>
          <button class="neon-icon-button neon-theme-toggle" type="button" :aria-label="t('resellerConsole.common.toggleTheme')" @click="toggleTheme">
            <Sun v-if="theme === 'dark'" aria-hidden="true" /><Moon v-else aria-hidden="true" />
          </button>
          <RouterLink to="/cart" class="neon-icon-button neon-cart" :aria-label="t('navbar.cart')">
            <ShoppingCart aria-hidden="true" /><span v-if="cartCount" class="neon-cart__count">{{ cartCount }}</span>
          </RouterLink>
          <RouterLink v-if="userAuthStore.isAuthenticated" to="/me" class="neon-account"><UserRound aria-hidden="true" /><span>{{ t('navbar.personalCenter') }}</span></RouterLink>
          <RouterLink v-else to="/auth/login" class="neon-account"><LogIn aria-hidden="true" /><span>{{ t('navbar.login') }}</span></RouterLink>
          <button class="neon-icon-button neon-menu-toggle" type="button" :aria-label="t('navbar.more')" :aria-expanded="mobileOpen" @click="mobileOpen = !mobileOpen">
            <Menu v-if="!mobileOpen" aria-hidden="true" /><X v-else aria-hidden="true" />
          </button>
        </div>
      </div>
      <div v-if="mobileOpen" class="neon-mobile-menu">
        <RouterLink :to="productsLocation" @click="mobileOpen = false">{{ t('nav.products') }}</RouterLink>
        <template v-for="item in secondaryNavItems" :key="item.key">
          <RouterLink v-if="item.type === 'route'" :to="item.path" @click="mobileOpen = false">{{ item.label }}</RouterLink>
          <a v-else :href="item.path" :target="item.target" rel="noopener noreferrer" @click="mobileOpen = false">{{ item.label }}</a>
        </template>
        <RouterLink v-if="userAuthStore.isAuthenticated" to="/me" @click="mobileOpen = false">{{ t('navbar.personalCenter') }}</RouterLink>
        <RouterLink v-else to="/auth/login" @click="mobileOpen = false">{{ t('navbar.login') }}</RouterLink>
      </div>
    </header>

    <main class="neon-main"><slot /></main>

    <footer class="neon-footer">
      <div class="neon-footer__inner">
        <div class="neon-footer__brand">
          <RouterLink to="/" class="neon-brand"><span class="neon-brand__mark"><Sparkles aria-hidden="true" /></span><span class="neon-brand__name">{{ brandName }}</span></RouterLink>
          <p>{{ brandDescription || t('neon.footerTagline') }}</p>
        </div>
        <div class="neon-footer__links">
          <RouterLink :to="productsLocation">{{ t('nav.products') }}</RouterLink>
          <RouterLink v-for="item in secondaryNavItems.filter((entry) => entry.type === 'route' && entry.path !== '/blog')" :key="item.key" :to="item.path">{{ item.label }}</RouterLink>
          <a v-for="link in footerLinks" :key="`${link.url}-${link.name}`" :href="link.url" target="_blank" rel="noopener noreferrer">{{ link.name }}</a>
        </div>
        <div class="neon-footer__note"><span class="neon-footer__orb"></span><span>{{ t('neon.footerNote') }}</span></div>
      </div>
      <div class="neon-footer__bottom"><span>© {{ year }} {{ brandName }}</span><span>{{ t('neon.footerRights') }}</span></div>
    </footer>

    <RouterLink to="/cart" class="neon-floating-cart" :aria-label="t('navbar.cart')">
      <ShoppingCart aria-hidden="true" /><span v-if="cartCount">{{ cartCount }}</span>
    </RouterLink>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { Languages, LayoutGrid, LogIn, Menu, Moon, ShoppingCart, Sparkles, Sun, UserRound, X } from 'lucide-vue-next'
import { useAppStore } from '../../../stores/app'
import { useCartStore } from '../../../stores/cart'
import { useUserAuthStore } from '../../../stores/userAuth'
import { useNavConfig } from '../../../composables/useNavConfig'
import { useTheme } from '../../../utils/theme'
import { getImageUrl } from '../../../utils/image'
import { getLocalizedText } from '../../../utils/resellerSiteConfig'
import './neonFonts'
import '../styles/neon.css'

const { t } = useI18n()
const appStore = useAppStore()
const route = useRoute()
const productsLocation = computed(() => ({ path: '/products', query: route.query.demo === '1' ? { demo: '1' } : {} }))
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const { secondaryNavItems } = useNavConfig()
const { theme, toggleTheme } = useTheme()
const mobileOpen = ref(false)
const year = new Date().getFullYear()
const brandName = computed(() => String(appStore.config?.brand?.site_name || '').trim() || t('neon.defaultBrand'))
const brandLogo = computed(() => {
  const value = String(appStore.config?.brand?.site_logo || '').trim()
  return value ? getImageUrl(value) : ''
})
const brandDescription = computed(() => getLocalizedText(appStore.config?.brand?.site_description, appStore.locale))
const footerLinks = computed(() => {
  const links = appStore.config?.footer_links
  if (!Array.isArray(links)) return []
  return links.map((item: { name?: unknown; url?: unknown }) => ({
    name: typeof item.name === 'string' ? item.name.trim() : getLocalizedText(item.name as Record<string, string>, appStore.locale),
    url: String(item.url || '').trim(),
  })).filter((item) => item.name && item.url)
})
const cartCount = computed(() => cartStore.totalItems)
const localeLabel = computed(() => t('neon.localeShort'))
const cycleLanguage = () => {
  const locales = ['zh-CN', 'zh-TW', 'en-US']
  const index = locales.indexOf(appStore.locale)
  const nextLocale = locales[(index + 1) % locales.length]
  if (nextLocale) appStore.setLocale(nextLocale)
}

onMounted(() => document.body.classList.add('neon-theme'))
onUnmounted(() => document.body.classList.remove('neon-theme'))
</script>
