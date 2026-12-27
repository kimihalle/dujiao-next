<template>
  <div class="unicorn-home">
    <section class="unicorn-intro unicorn-container">
      <div class="unicorn-intro__body">
        <div>
          <p class="unicorn-overline">{{ t('unicorn.heroEyebrow') }}</p>
          <h1>{{ t('unicorn.heroTitleLead') }}<em>{{ t('unicorn.heroTitleAccent') }}</em></h1>
          <p class="unicorn-intro__description">{{ t('unicorn.heroDescription') }}</p>
        </div>
        <form class="unicorn-search" @submit.prevent="submitSearch">
          <Search aria-hidden="true" />
          <label class="sr-only" for="unicorn-home-search">{{ t('products.searchLabel') }}</label>
          <input id="unicorn-home-search" v-model="searchTerm" :placeholder="t('products.searchBoxPlaceholder')" />
          <button type="submit">{{ t('unicorn.searchButton') }}</button>
        </form>
      </div>
    </section>

    <section class="unicorn-catalog unicorn-container">
      <aside class="unicorn-catalog__aside">
        <div class="unicorn-aside-title">{{ t('unicorn.categoryEyebrow') }}</div>
        <h2>{{ t('unicorn.categoriesTitle') }}</h2>
        <nav class="unicorn-category-list" :aria-label="t('products.categories')">
          <RouterLink :to="productsLocation" class="unicorn-category-link unicorn-category-link--all">
            <span>{{ t('unicorn.allProducts') }}</span><ArrowUpRight aria-hidden="true" />
          </RouterLink>
          <RouterLink
            v-for="(category, index) in categories"
            :key="category.id"
            :to="demoMode ? { path: '/products', query: { demo: '1', category: String(category.id) } } : `/categories/${category.slug}`"
            class="unicorn-category-link"
          >
            <span class="unicorn-category-link__index">{{ String(index + 1).padStart(2, '0') }}</span>
            <span>{{ categoryName(category) }}</span>
            <ArrowRight aria-hidden="true" />
          </RouterLink>
        </nav>
        <p class="unicorn-aside-note">{{ t('unicorn.trustSecure') }}</p>
      </aside>

      <main class="unicorn-catalog__main">
        <div class="unicorn-list-heading">
          <div><p class="unicorn-overline">{{ t('unicorn.featuredEyebrow') }}</p><h2>{{ t('unicorn.featuredTitle') }}</h2></div>
          <RouterLink :to="productsLocation" class="unicorn-small-link">{{ t('unicorn.allProducts') }}<ArrowRight aria-hidden="true" /></RouterLink>
        </div>
        <div v-if="demoMode" class="unicorn-demo-line">{{ t('unicorn.demoNotice') }}</div>
        <div v-if="loading" class="unicorn-product-grid" aria-hidden="true">
          <div v-for="index in 8" :key="index" class="unicorn-product-skeleton"></div>
        </div>
        <div v-else-if="products.length" class="unicorn-product-grid">
          <UnicornProductCard v-for="(product, index) in products" :key="product.id" :product="product" :index="index" />
        </div>
        <div v-else class="unicorn-empty"><PackageOpen aria-hidden="true" /><p>{{ t('home.featured.empty') }}</p></div>
      </main>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowRight, ArrowUpRight, PackageOpen, Search } from 'lucide-vue-next'
import { categoryAPI, productAPI } from '../../api'
import { usePageSeo } from '../../composables/usePageSeo'
import { useLocalized } from '../../composables/useProduct'
import { useAppStore } from '../../stores/app'
import type { PublicCategory } from '../../utils/category'
import UnicornProductCard from './components/UnicornProductCard.vue'
import { UNICORN_DEMO_CATEGORIES, UNICORN_DEMO_PRODUCTS, isUnicornDemoQuery } from './demoData'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const appStore = useAppStore()
const { getLocalizedText } = useLocalized()
const loading = ref(true)
const products = ref<any[]>([])
const categories = ref<PublicCategory[]>([])
const automaticDemoPreview = ref(false)
const demoMode = computed(() => isUnicornDemoQuery(route.query) || automaticDemoPreview.value)
const productsLocation = computed(() => ({ path: '/products', query: demoMode.value ? { demo: '1' } : {} }))
const searchTerm = ref('')
const categoryName = (category: PublicCategory) => getLocalizedText(category.name) || category.slug
const submitSearch = () => {
  const q = searchTerm.value.trim()
  void router.push({ path: '/products', query: { ...(demoMode.value ? { demo: '1' } : {}), ...(q ? { q } : {}) } })
}

usePageSeo({ canonicalPath: () => '/', title: () => undefined })
onMounted(async () => {
  await appStore.loadConfig()
  if (demoMode.value) {
    products.value = UNICORN_DEMO_PRODUCTS.slice(0, 8)
    categories.value = UNICORN_DEMO_CATEGORIES
    loading.value = false
    return
  }
  await Promise.all([
    productAPI.list({ page: 1, page_size: 8 }).then((res) => { products.value = res.data.data || [] }).catch((error) => console.error('Failed to load unicorn products:', error)),
    categoryAPI.list().then((res) => { categories.value = (res.data.data || []).slice(0, 6) }).catch((error) => console.error('Failed to load unicorn categories:', error)),
  ])
  if (import.meta.env.DEV && products.value.length < 4) {
    automaticDemoPreview.value = true
    products.value = UNICORN_DEMO_PRODUCTS.slice(0, 8)
    categories.value = UNICORN_DEMO_CATEGORIES
  }
  loading.value = false
})
</script>
