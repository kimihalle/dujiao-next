<template>
  <div class="unicorn-products-page unicorn-container">
    <div class="unicorn-page-head">
      <div><p class="unicorn-overline">{{ t('unicorn.catalogEyebrow') }}</p><h1>{{ pageTitle }}</h1></div>
      <p>{{ t('unicorn.catalogDescription') }}</p>
    </div>
    <div class="unicorn-products-toolbar">
      <div class="unicorn-catalog__search">
        <Search aria-hidden="true" />
        <label class="sr-only" for="unicorn-catalog-search">{{ t('products.searchLabel') }}</label>
        <input id="unicorn-catalog-search" v-model="visibleSearchQuery" :placeholder="t('products.searchBoxPlaceholder')" />
        <button v-if="visibleSearchQuery" type="button" :aria-label="t('blog.searchClear')" @click="clearVisibleSearch"><X aria-hidden="true" /></button>
      </div>
      <span class="unicorn-results-count">{{ t('unicorn.catalogCount', { count: visibleTotal }) }}</span>
    </div>
    <div class="unicorn-products-layout">
      <aside class="unicorn-products-filter">
        <p class="unicorn-aside-title">{{ t('products.categories') }}</p>
        <button type="button" :class="{ active: visibleSelectedCategory === null }" @click="setCategory(null)">{{ t('unicorn.allCategories') }}</button>
        <button v-for="(category, index) in visibleCategories" :key="category.id" type="button" :class="{ active: visibleSelectedCategory === category.id }" @click="setCategory(category.id)">
          <span>{{ String(index + 1).padStart(2, '0') }}</span>{{ getLocalizedText(category.name) }}
        </button>
      </aside>
      <main class="unicorn-products-results">
        <div v-if="demoMode" class="unicorn-demo-line">{{ t('unicorn.demoNotice') }}</div>
        <div v-if="visibleLoading" class="unicorn-product-grid" aria-hidden="true"><div v-for="index in 8" :key="index" class="unicorn-product-skeleton"></div></div>
        <div v-else-if="visibleProducts.length" class="unicorn-product-grid"><UnicornProductCard v-for="(product, index) in visibleProducts" :key="product.id" :product="product" :index="index + (visiblePage - 1) * 12" /></div>
        <div v-else class="unicorn-empty"><PackageOpen aria-hidden="true" /><p>{{ (visibleSearchQuery || visibleSelectedCategory) ? t('products.emptyFiltered') : t('products.empty') }}</p><button v-if="visibleSearchQuery || visibleSelectedCategory" type="button" @click="resetFilters">{{ t('products.clearFilters') }}</button></div>
        <nav v-if="visibleTotalPages > 1" class="unicorn-pagination" :aria-label="t('pagination.label')">
          <button type="button" :disabled="visiblePage <= 1" :aria-label="t('pagination.previous')" @click="setPage(visiblePage - 1)"><ChevronLeft aria-hidden="true" /></button>
          <button v-for="page in pageWindow" :key="page" type="button" :class="{ active: page === visiblePage }" @click="setPage(page)">{{ page }}</button>
          <button type="button" :disabled="visiblePage >= visibleTotalPages" :aria-label="t('pagination.next')" @click="setPage(visiblePage + 1)"><ChevronRight aria-hidden="true" /></button>
        </nav>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ChevronLeft, ChevronRight, PackageOpen, Search, X } from 'lucide-vue-next'
import { useProductList } from '../../composables/useProductList'
import { useLocalized } from '../../composables/useProduct'
import { usePageSeo } from '../../composables/usePageSeo'
import type { PublicCategory } from '../../utils/category'
import UnicornProductCard from './components/UnicornProductCard.vue'
import { UNICORN_DEMO_CATEGORIES, UNICORN_DEMO_PRODUCTS, isUnicornDemoQuery } from './demoData'

const { t } = useI18n()
const route = useRoute()
const { getLocalizedText } = useLocalized()
const { loading, products, categories, selectedCategory, searchQuery, currentPage, totalPages, total, categoryMap, selectCategory, changePage, clearSearch, initialize, cleanup } = useProductList({ pageSize: 12, homeRouteName: 'products' })
const demoMode = computed(() => isUnicornDemoQuery(route.query))
const demoSearchQuery = ref('')
const demoSelectedCategory = ref<number | null>(null)
const demoPage = ref(1)
const demoFilteredProducts = computed(() => {
  const keyword = demoSearchQuery.value.trim().toLocaleLowerCase()
  return UNICORN_DEMO_PRODUCTS.filter((product) => {
    if (demoSelectedCategory.value && product.category_id !== demoSelectedCategory.value) return false
    if (!keyword) return true
    return [product.title['zh-CN'], product.title['zh-TW'], product.title['en-US'], product.subtitle['zh-CN'], product.subtitle['zh-TW'], product.subtitle['en-US']].join(' ').toLocaleLowerCase().includes(keyword)
  })
})
const demoTotalPages = computed(() => Math.ceil(demoFilteredProducts.value.length / 12))
const visibleCategories = computed<PublicCategory[]>(() => demoMode.value ? UNICORN_DEMO_CATEGORIES : categories.value)
const visibleSelectedCategory = computed(() => demoMode.value ? demoSelectedCategory.value : selectedCategory.value)
const visibleSearchQuery = computed({ get: () => demoMode.value ? demoSearchQuery.value : searchQuery.value, set: (value: string) => { if (demoMode.value) { demoSearchQuery.value = value; demoPage.value = 1 } else searchQuery.value = value } })
const visiblePage = computed(() => demoMode.value ? demoPage.value : currentPage.value)
const visibleTotalPages = computed(() => demoMode.value ? demoTotalPages.value : totalPages.value)
const visibleTotal = computed(() => demoMode.value ? demoFilteredProducts.value.length : total.value)
const visibleLoading = computed(() => demoMode.value ? false : loading.value)
const visibleProducts = computed(() => demoMode.value ? demoFilteredProducts.value.slice((demoPage.value - 1) * 12, demoPage.value * 12) : products.value)
const selectedCategoryName = computed(() => { const id = visibleSelectedCategory.value; if (!id) return ''; const category = demoMode.value ? UNICORN_DEMO_CATEGORIES.find((item) => item.id === id) : categoryMap.value.get(id); return category ? getLocalizedText(category.name) : '' })
const pageTitle = computed(() => selectedCategoryName.value || t('nav.products'))
const pageWindow = computed(() => { const start = Math.max(1, visiblePage.value - 2); const end = Math.min(visibleTotalPages.value, start + 4); const first = Math.max(1, end - 4); return Array.from({ length: Math.max(0, end - first + 1) }, (_, index) => first + index) })
const setCategory = (categoryId: number | null) => { if (demoMode.value) { demoSelectedCategory.value = categoryId; demoPage.value = 1 } else selectCategory(categoryId) }
const setPage = (page: number) => { if (demoMode.value) { if (page >= 1 && page <= demoTotalPages.value) demoPage.value = page } else changePage(page) }
const clearVisibleSearch = () => { if (demoMode.value) { demoSearchQuery.value = ''; demoPage.value = 1 } else clearSearch() }
const resetFilters = () => { clearVisibleSearch(); setCategory(null) }
usePageSeo({ canonicalPath: () => route.path, title: () => pageTitle.value })
onMounted(() => { if (demoMode.value) { demoSearchQuery.value = typeof route.query.q === 'string' ? route.query.q : ''; const category = Number(route.query.category); demoSelectedCategory.value = Number.isFinite(category) && category > 0 ? category : null; const page = Number(route.query.page); demoPage.value = Number.isFinite(page) && page > 0 ? Math.floor(page) : 1; return }; void initialize() })
onUnmounted(() => cleanup())
</script>
