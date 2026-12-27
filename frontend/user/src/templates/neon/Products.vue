<template>
  <div class="neon-catalog neon-container">
    <div class="neon-catalog__intro">
      <span class="neon-eyebrow">{{ t('neon.catalogEyebrow') }}</span>
      <h1>{{ pageTitle }}</h1>
      <p>{{ t('neon.catalogDescription') }}</p>
    </div>

    <div v-if="demoMode" class="neon-demo-note neon-demo-note--catalog"><Sparkles aria-hidden="true" />{{ t('neon.demoNotice') }}</div>

    <div class="neon-catalog__toolbar">
      <div class="neon-catalog__search">
        <Search aria-hidden="true" />
        <label class="sr-only" for="neon-catalog-search">{{ t('products.searchLabel') }}</label>
        <input id="neon-catalog-search" v-model="visibleSearchQuery" :placeholder="t('products.searchBoxPlaceholder')" />
        <button v-if="visibleSearchQuery" type="button" :aria-label="t('blog.searchClear')" @click="clearVisibleSearch"><X aria-hidden="true" /></button>
      </div>
      <span class="neon-catalog__count"><span></span>{{ t('neon.catalogCount', { count: visibleTotal }) }}</span>
    </div>

    <div v-if="visibleCategories.length" class="neon-filter-row">
      <button type="button" :class="{ active: visibleSelectedCategory === null }" @click="setCategory(null)">{{ t('neon.allCategories') }}</button>
      <button v-for="category in visibleCategories" :key="category.id" type="button" :class="{ active: visibleSelectedCategory === category.id }" @click="setCategory(category.id)">{{ getLocalizedText(category.name) }}</button>
    </div>

    <div v-if="visibleLoading" class="neon-product-grid neon-catalog__grid" aria-hidden="true">
      <div v-for="index in 8" :key="index" class="neon-product-skeleton"><div></div><span></span><i></i></div>
    </div>
    <div v-else-if="visibleProducts.length" class="neon-product-grid neon-catalog__grid">
      <NeonProductCard v-for="(product, index) in visibleProducts" :key="product.id" :product="product" :index="index + (visiblePage - 1) * 12" />
    </div>
    <div v-else class="neon-empty"><PackageOpen aria-hidden="true" /><p>{{ (visibleSearchQuery || visibleSelectedCategory) ? t('products.emptyFiltered') : t('products.empty') }}</p><button v-if="visibleSearchQuery || visibleSelectedCategory" type="button" @click="resetFilters">{{ t('products.clearFilters') }}</button></div>

    <nav v-if="visibleTotalPages > 1" class="neon-pagination" :aria-label="t('pagination.label')">
      <button type="button" :disabled="visiblePage <= 1" :aria-label="t('pagination.previous')" @click="setPage(visiblePage - 1)"><ChevronLeft aria-hidden="true" /></button>
      <button v-for="page in pageWindow" :key="page" type="button" :class="{ active: page === visiblePage }" @click="setPage(page)">{{ page }}</button>
      <button type="button" :disabled="visiblePage >= visibleTotalPages" :aria-label="t('pagination.next')" @click="setPage(visiblePage + 1)"><ChevronRight aria-hidden="true" /></button>
    </nav>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ChevronLeft, ChevronRight, PackageOpen, Search, Sparkles, X } from 'lucide-vue-next'
import { useProductList } from '../../composables/useProductList'
import { useLocalized } from '../../composables/useProduct'
import { usePageSeo } from '../../composables/usePageSeo'
import type { PublicCategory } from '../../utils/category'
import NeonProductCard from './components/NeonProductCard.vue'
import { NEON_DEMO_CATEGORIES, NEON_DEMO_PRODUCTS, isNeonDemoQuery } from './demoData'

const { t } = useI18n()
const route = useRoute()
const { getLocalizedText } = useLocalized()
const {
  loading,
  products,
  categories,
  selectedCategory,
  searchQuery,
  currentPage,
  totalPages,
  total,
  categoryMap,
  selectCategory,
  changePage,
  clearSearch,
  initialize,
  cleanup,
} = useProductList({ pageSize: 12, homeRouteName: 'products' })

const demoMode = computed(() => isNeonDemoQuery(route.query))
const demoSearchQuery = ref('')
const demoSelectedCategory = ref<number | null>(null)
const demoPage = ref(1)
const demoFilteredProducts = computed(() => {
  const keyword = demoSearchQuery.value.trim().toLocaleLowerCase()
  return NEON_DEMO_PRODUCTS.filter((product) => {
    if (demoSelectedCategory.value && product.category_id !== demoSelectedCategory.value) return false
    if (!keyword) return true
    const searchableText = [product.title['zh-CN'], product.title['zh-TW'], product.title['en-US'], product.subtitle['zh-CN'], product.subtitle['zh-TW'], product.subtitle['en-US']].join(' ').toLocaleLowerCase()
    return searchableText.includes(keyword)
  })
})
const demoTotalPages = computed(() => Math.ceil(demoFilteredProducts.value.length / 12))
const visibleCategories = computed<PublicCategory[]>(() => demoMode.value ? NEON_DEMO_CATEGORIES : categories.value)
const visibleSelectedCategory = computed(() => demoMode.value ? demoSelectedCategory.value : selectedCategory.value)
const visibleSearchQuery = computed({
  get: () => demoMode.value ? demoSearchQuery.value : searchQuery.value,
  set: (value: string) => {
    if (demoMode.value) {
      demoSearchQuery.value = value
      demoPage.value = 1
    } else {
      searchQuery.value = value
    }
  },
})
const visiblePage = computed(() => demoMode.value ? demoPage.value : currentPage.value)
const visibleTotalPages = computed(() => demoMode.value ? demoTotalPages.value : totalPages.value)
const visibleTotal = computed(() => demoMode.value ? demoFilteredProducts.value.length : total.value)
const visibleLoading = computed(() => demoMode.value ? false : loading.value)
const visibleProducts = computed(() => demoMode.value
  ? demoFilteredProducts.value.slice((demoPage.value - 1) * 12, demoPage.value * 12)
  : products.value)
const selectedCategoryName = computed(() => {
  if (!visibleSelectedCategory.value) return ''
  const category = demoMode.value
    ? NEON_DEMO_CATEGORIES.find((item) => item.id === visibleSelectedCategory.value)
    : categoryMap.value.get(visibleSelectedCategory.value)
  return category ? getLocalizedText(category.name) : ''
})
const pageTitle = computed(() => selectedCategoryName.value || t('nav.products'))
const pageWindow = computed(() => {
  const start = Math.max(1, visiblePage.value - 2)
  const end = Math.min(visibleTotalPages.value, start + 4)
  const first = Math.max(1, end - 4)
  return Array.from({ length: Math.max(0, end - first + 1) }, (_, index) => first + index)
})
const setCategory = (categoryId: number | null) => {
  if (demoMode.value) {
    demoSelectedCategory.value = categoryId
    demoPage.value = 1
    return
  }
  selectCategory(categoryId)
}
const setPage = (page: number) => {
  if (demoMode.value) {
    if (page >= 1 && page <= demoTotalPages.value) demoPage.value = page
    return
  }
  changePage(page)
}
const clearVisibleSearch = () => {
  if (demoMode.value) {
    demoSearchQuery.value = ''
    demoPage.value = 1
    return
  }
  clearSearch()
}
const resetFilters = () => {
  clearVisibleSearch()
  setCategory(null)
}
usePageSeo({ canonicalPath: () => route.path, title: () => pageTitle.value })
onMounted(() => {
  if (demoMode.value) {
    const query = route.query.q
    demoSearchQuery.value = typeof query === 'string' ? query : ''
    const category = Number(route.query.category)
    demoSelectedCategory.value = Number.isFinite(category) && category > 0 ? category : null
    const page = Number(route.query.page)
    demoPage.value = Number.isFinite(page) && page > 0 ? Math.floor(page) : 1
    return
  }
  void initialize()
})
onUnmounted(() => cleanup())
</script>
