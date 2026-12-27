<template>
  <div class="unicorn-scope">
    <header class="unicorn-header">
      <div class="unicorn-header__inner unicorn-container">
        <RouterLink to="/" class="unicorn-brand" :aria-label="brandName">
          <img v-if="brandLogo" :src="brandLogo" :alt="brandName" />
          <span v-else class="unicorn-brand__mark">U</span>
          <span class="unicorn-brand__name">{{ brandName }}</span>
        </RouterLink>
        <nav class="unicorn-nav" :aria-label="t('nav.products')">
          <RouterLink :to="productsLocation" class="unicorn-nav__link unicorn-nav__link--active">{{ t('nav.products') }}</RouterLink>
          <template v-for="item in secondaryNavItems.filter((entry) => entry.path !== '/blog')" :key="item.key">
            <RouterLink v-if="item.type === 'route'" :to="item.path" class="unicorn-nav__link">{{ item.label }}</RouterLink>
            <a v-else :href="item.path" :target="item.target" rel="noopener noreferrer" class="unicorn-nav__link">{{ item.label }}</a>
          </template>
        </nav>
        <div class="unicorn-header__actions">
          <button class="unicorn-header-action unicorn-language" type="button" :aria-label="t('navbar.selectLanguage')" @click="cycleLanguage">{{ localeLabel }}</button>
          <button class="unicorn-header-action" type="button" :aria-label="t('resellerConsole.common.toggleTheme')" @click="toggleTheme"><Sun v-if="theme === 'dark'" aria-hidden="true" /><Moon v-else aria-hidden="true" /></button>
          <RouterLink to="/cart" class="unicorn-header-action unicorn-cart" :aria-label="t('navbar.cart')"><ShoppingCart aria-hidden="true" /><span v-if="cartCount">{{ cartCount }}</span></RouterLink>
          <RouterLink v-if="userAuthStore.isAuthenticated" to="/me" class="unicorn-account">{{ t('navbar.personalCenter') }}</RouterLink>
          <RouterLink v-else to="/auth/login" class="unicorn-account">{{ t('navbar.login') }}</RouterLink>
          <button class="unicorn-header-action unicorn-menu-toggle" type="button" :aria-label="t('navbar.more')" :aria-expanded="mobileOpen" @click="mobileOpen = !mobileOpen"><Menu v-if="!mobileOpen" aria-hidden="true" /><X v-else aria-hidden="true" /></button>
        </div>
      </div>
      <div v-if="mobileOpen" class="unicorn-mobile-menu">
        <RouterLink :to="productsLocation" @click="mobileOpen = false">{{ t('nav.products') }}</RouterLink>
        <template v-for="item in secondaryNavItems.filter((entry) => entry.path !== '/blog')" :key="item.key"><RouterLink v-if="item.type === 'route'" :to="item.path" @click="mobileOpen = false">{{ item.label }}</RouterLink><a v-else :href="item.path" :target="item.target" @click="mobileOpen = false">{{ item.label }}</a></template>
        <RouterLink :to="userAuthStore.isAuthenticated ? '/me' : '/auth/login'" @click="mobileOpen = false">{{ userAuthStore.isAuthenticated ? t('navbar.personalCenter') : t('navbar.login') }}</RouterLink>
      </div>
    </header>
    <main class="unicorn-main"><slot /></main>
    <footer class="unicorn-footer">
      <div class="unicorn-container unicorn-footer__inner">
        <div><RouterLink to="/" class="unicorn-footer__brand">{{ brandName }}</RouterLink><p>{{ brandDescription || t('unicorn.footerTagline') }}</p></div>
        <div class="unicorn-footer__links"><RouterLink :to="productsLocation">{{ t('nav.products') }}</RouterLink><RouterLink to="/guest/orders">{{ t('navbar.guestOrders') }}</RouterLink><RouterLink v-for="item in secondaryNavItems.filter((entry) => entry.type === 'route' && !['/blog', '/about'].includes(entry.path))" :key="item.key" :to="item.path">{{ item.label }}</RouterLink></div>
        <div class="unicorn-footer__note">{{ t('unicorn.footerNote') }}</div>
      </div>
      <div class="unicorn-container unicorn-footer__bottom"><span>© {{ year }} {{ brandName }}</span><span>{{ t('unicorn.footerRights') }}</span></div>
    </footer>
    <RouterLink to="/cart" class="unicorn-floating-cart" :aria-label="t('navbar.cart')"><ShoppingCart aria-hidden="true" /><span v-if="cartCount">{{ cartCount }}</span></RouterLink>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { Menu, Moon, ShoppingCart, Sun, X } from 'lucide-vue-next'
import { useAppStore } from '../../../stores/app'
import { useCartStore } from '../../../stores/cart'
import { useUserAuthStore } from '../../../stores/userAuth'
import { useNavConfig } from '../../../composables/useNavConfig'
import { useTheme } from '../../../utils/theme'
import { getImageUrl } from '../../../utils/image'
import { getLocalizedText } from '../../../utils/resellerSiteConfig'
import '../styles/unicorn.css'
import './unicornFonts'

const { t } = useI18n()
const appStore = useAppStore()
const route = useRoute()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const { secondaryNavItems } = useNavConfig()
const { theme, toggleTheme } = useTheme()
const mobileOpen = ref(false)
const year = new Date().getFullYear()
const productsLocation = computed(() => ({ path: '/products', query: route.query.demo === '1' ? { demo: '1' } : {} }))
const brandName = computed(() => String(appStore.config?.brand?.site_name || '').trim() || t('unicorn.defaultBrand'))
const brandLogo = computed(() => { const value = String(appStore.config?.brand?.site_logo || '').trim(); return value ? getImageUrl(value) : '' })
const brandDescription = computed(() => getLocalizedText(appStore.config?.brand?.site_description, appStore.locale))
const cartCount = computed(() => cartStore.totalItems)
const localeLabel = computed(() => appStore.locale === 'en-US' ? 'EN' : appStore.locale === 'zh-TW' ? '繁' : '简')
const cycleLanguage = () => { const locales = ['zh-CN', 'zh-TW', 'en-US']; const next = locales[(locales.indexOf(appStore.locale) + 1) % locales.length]; if (next) appStore.setLocale(next) }
onMounted(() => document.body.classList.add('unicorn-theme'))
onUnmounted(() => document.body.classList.remove('unicorn-theme'))
</script>
