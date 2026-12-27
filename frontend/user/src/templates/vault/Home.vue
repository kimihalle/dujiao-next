<template>
  <div>
    <!-- 顶部轮播 + 仅公告侧栏；侧栏高度随轮播卡片自动对齐 -->
    <VaultBannerHero :notices="notices" :notice-loading="noticesLoading" :notice-enabled="noticeEnabled" />

    <!-- ==================== 列表模式 ==================== -->
    <template v-if="isListMode">
      <section class="mx-auto w-full max-w-[1180px] px-4 py-6 sm:px-6">
        <div class="grid items-start gap-5 lg:grid-cols-[248px_1fr] lg:gap-7">
          <VaultCategorySidebar
            :category-groups="categoryGroups"
            :selected-category="selectedCategory"
            :expanded-parent-ids="expandedParentIds"
            @select="selectCategory"
            @toggle="toggleParentCategory"
          />

          <main class="min-w-0">
            <!-- 搜索 -->
            <div class="relative mb-4">
              <Search class="pointer-events-none absolute left-3.5 top-1/2 h-[18px] w-[18px] -translate-y-1/2 text-muted-foreground" />
              <input
                v-model="searchQuery"
                class="h-11 w-full rounded-xl border border-border bg-card pl-10 pr-10 text-[15px] text-foreground transition-colors placeholder:text-muted-foreground hover:border-hairline-strong"
                :placeholder="t('products.searchBoxPlaceholder')"
                :aria-label="t('products.searchLabel')"
              />
              <button v-if="searchQuery" type="button" class="absolute right-2.5 top-1/2 grid h-6 w-6 -translate-y-1/2 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground" :aria-label="t('blog.searchClear')" @click="clearSearch"><X class="h-3.5 w-3.5" /></button>
            </div>

            <!-- 骨架 -->
            <div v-if="listLoading" class="space-y-2.5">
              <div v-for="i in 8" :key="i" class="h-[76px] rounded-lg border bg-card"></div>
            </div>

            <!-- 分组列表 -->
            <div v-else-if="listProductGroups.length" class="space-y-6">
              <div v-for="group in listProductGroups" :key="group.categoryId ?? 'uncategorized'">
                <div class="mb-2.5 flex items-center gap-2 px-0.5">
                  <span class="h-4 w-1 flex-none rounded-full bg-primary"></span>
                  <img v-if="group.categoryIcon" :src="getImageUrl(group.categoryIcon)" :alt="group.categoryName" loading="lazy" class="h-5 w-5 flex-none rounded object-cover" />
                  <span class="min-w-0 truncate text-sm font-bold text-foreground">{{ group.categoryName }}</span>
                  <span class="flex-none text-xs text-muted-foreground">({{ group.products.length }})</span>
                </div>
                <div class="space-y-2">
                  <VaultProductListItem
                    v-for="(product, idx) in group.products"
                    :key="product.id"
                    :product="product"
                    :index="idx"
                    @quick-buy="openQuickBuy"
                  />
                </div>
              </div>

              <nav v-if="listTotalPages > 1" class="mt-[30px] flex flex-wrap justify-center gap-2">
                <button class="grid h-[42px] min-w-[42px] place-items-center rounded-full border bg-card px-3 font-bold text-muted-foreground hover:border-primary hover:text-primary disabled:cursor-not-allowed disabled:opacity-40" :disabled="listCurrentPage <= 1" @click="listChangePage(listCurrentPage - 1)"><ChevronLeft class="h-[17px] w-[17px]" /></button>
                <button
                  v-for="p in listPageWindow"
                  :key="p"
                  class="grid h-[42px] min-w-[42px] place-items-center rounded-full border px-3 text-sm font-bold"
                  :class="p === listCurrentPage ? 'border-primary bg-primary text-white' : 'border-border bg-card text-muted-foreground hover:border-primary hover:text-primary'"
                  @click="listChangePage(p)"
                >{{ p }}</button>
                <button class="grid h-[42px] min-w-[42px] place-items-center rounded-full border bg-card px-3 font-bold text-muted-foreground hover:border-primary hover:text-primary disabled:cursor-not-allowed disabled:opacity-40" :disabled="listCurrentPage >= listTotalPages" @click="listChangePage(listCurrentPage + 1)"><ChevronRight class="h-[17px] w-[17px]" /></button>
              </nav>
            </div>

            <!-- 空态 -->
            <div v-else class="flex flex-col items-center gap-3 rounded-lg border border-dashed py-14 text-center text-muted-foreground">
              <component :is="(searchQuery || selectedCategory) ? SearchX : PackageOpen" class="h-12 w-12 opacity-60" />
              <p>{{ (searchQuery || selectedCategory) ? t('products.emptyFiltered') : t('products.empty') }}</p>
              <Button v-if="searchQuery || selectedCategory" variant="outline" size="sm" class="mt-2 rounded-full" @click="resetFilters">{{ t('products.clearFilters') }}</Button>
            </div>
          </main>
        </div>
      </section>
    </template>

    <!-- ==================== 卡片模式（默认） ==================== -->
    <template v-else>
      <!-- 分类块：小图标横向滚动，带子分类展开 -->
      <section v-if="topCategories.length" class="mx-auto w-full max-w-[1180px] px-4 py-9 sm:px-6">
        <div class="mb-[18px] flex flex-wrap items-end justify-between gap-4">
          <h2 class="text-[28px] font-extrabold">{{ t('vault.categoriesTitle') }}</h2>
          <Button as-child variant="ghost" size="sm" class="rounded-full"><RouterLink to="/products">{{ t('vault.allCategories') }} <ChevronRight /></RouterLink></Button>
        </div>

        <div class="relative">
          <button
            v-if="topCategories.length > 5"
            type="button"
            class="absolute -left-3 top-1/2 z-10 grid h-9 w-9 -translate-y-1/2 place-items-center rounded-full border border-border bg-card/95 text-muted-foreground shadow-sm backdrop-blur transition hover:border-primary hover:text-primary"
            :aria-label="t('vault.scrollCategoriesPrevious')"
            @click="scrollCategoryRow('parent', -1)"
          >
            <ChevronLeft class="h-4 w-4" />
          </button>

          <div ref="categoryScroller" class="scrollbar-hide flex snap-x snap-mandatory gap-3 overflow-x-auto overscroll-x-contain px-1 py-1">
            <div
              v-for="(cat, idx) in topCategories"
              :key="cat.id"
              class="relative w-[112px] flex-none snap-start"
            >
              <RouterLink
                class="group flex h-[112px] w-full flex-col items-center justify-center gap-2 rounded-2xl border-2 border-border bg-card px-2.5 text-center transition hover:-translate-y-0.5 hover:border-primary/40 hover:shadow-[var(--shadow)]"
                :class="expandedCategoryId === cat.id ? 'border-primary/60 ring-2 ring-primary/10' : ''"
                :to="`/categories/${cat.slug}`"
              >
                <span v-if="cat.icon" class="grid h-11 w-11 place-items-center">
                  <img :src="getImageUrl(cat.icon)" :alt="catName(cat)" loading="lazy" class="h-10 w-10 object-contain" />
                </span>
                <span v-else class="grid h-11 w-11 place-items-center rounded-2xl shadow-sm" :class="catColor(idx)">
                  <Tag class="h-5 w-5" />
                </span>
                <span class="w-full truncate text-[13px] font-bold text-foreground">{{ catName(cat) }}</span>
              </RouterLink>
              <button
                v-if="cat.children.length"
                type="button"
                class="absolute right-1.5 top-1.5 grid h-6 w-6 place-items-center rounded-full bg-secondary text-muted-foreground transition hover:bg-primary/10 hover:text-primary"
                :aria-expanded="expandedCategoryId === cat.id"
                :aria-label="expandedCategoryId === cat.id
                  ? t('vault.collapseCategory', { name: catName(cat) })
                  : t('vault.expandCategory', { name: catName(cat) })"
                @click="toggleCategory(cat.id)"
              >
                <ChevronDown class="h-3.5 w-3.5 transition-transform" :class="{ 'rotate-180': expandedCategoryId === cat.id }" />
              </button>
            </div>
          </div>

          <button
            v-if="topCategories.length > 5"
            type="button"
            class="absolute -right-3 top-1/2 z-10 grid h-9 w-9 -translate-y-1/2 place-items-center rounded-full border border-border bg-card/95 text-muted-foreground shadow-sm backdrop-blur transition hover:border-primary hover:text-primary"
            :aria-label="t('vault.scrollCategoriesNext')"
            @click="scrollCategoryRow('parent', 1)"
          >
            <ChevronRight class="h-4 w-4" />
          </button>
        </div>

        <Transition name="vault-category-expand">
          <div v-if="expandedCategory?.children.length" class="mt-3 rounded-2xl border border-border bg-card/70 p-3">
            <div class="mb-2 flex items-center justify-between gap-3 px-1">
              <span class="min-w-0 truncate text-sm font-bold text-foreground">{{ catName(expandedCategory) }}</span>
              <button type="button" class="flex-none text-xs font-semibold text-muted-foreground transition hover:text-primary" @click="expandedCategoryId = null">
                {{ t('vault.collapseCategory') }}
              </button>
            </div>
            <div class="relative">
              <button
                v-if="expandedCategory.children.length > 5"
                type="button"
                class="absolute -left-2 top-1/2 z-10 grid h-8 w-8 -translate-y-1/2 place-items-center rounded-full border border-border bg-card text-muted-foreground shadow-sm transition hover:border-primary hover:text-primary"
                :aria-label="t('vault.scrollCategoriesPrevious')"
                @click="scrollCategoryRow('child', -1)"
              >
                <ChevronLeft class="h-3.5 w-3.5" />
              </button>
              <div ref="childCategoryScroller" class="scrollbar-hide flex snap-x gap-2 overflow-x-auto overscroll-x-contain px-1 pb-1">
                <RouterLink
                  v-for="(child, idx) in expandedCategory.children"
                  :key="child.id"
                  class="flex h-[68px] w-[104px] flex-none snap-start flex-col items-center justify-center gap-1.5 rounded-xl border border-border bg-background px-2 text-center transition hover:border-primary/40 hover:bg-primary/5"
                  :to="`/categories/${child.slug}`"
                >
                  <span v-if="child.icon" class="grid h-7 w-7 place-items-center">
                    <img :src="getImageUrl(child.icon)" :alt="catName(child)" loading="lazy" class="h-6 w-6 object-contain" />
                  </span>
                  <span v-else class="grid h-7 w-7 place-items-center rounded-lg" :class="catColor(idx + 1)">
                    <Tag class="h-3.5 w-3.5" />
                  </span>
                  <span class="w-full truncate text-xs font-semibold text-foreground">{{ catName(child) }}</span>
                </RouterLink>
              </div>
              <button
                v-if="expandedCategory.children.length > 5"
                type="button"
                class="absolute -right-2 top-1/2 z-10 grid h-8 w-8 -translate-y-1/2 place-items-center rounded-full border border-border bg-card text-muted-foreground shadow-sm transition hover:border-primary hover:text-primary"
                :aria-label="t('vault.scrollCategoriesNext')"
                @click="scrollCategoryRow('child', 1)"
              >
                <ChevronRight class="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
        </Transition>
      </section>

      <!-- 热门商品 -->
      <section class="mx-auto w-full max-w-[1180px] px-4 py-9 sm:px-6">
        <div class="mb-[22px] flex flex-wrap items-end justify-between gap-4">
          <h2 class="text-[28px] font-extrabold">{{ t('home.featured.title') }}</h2>
          <div class="flex flex-wrap items-center gap-2">
            <div class="inline-flex items-center rounded-[10px] border bg-card p-0.5 shadow-xs" role="group" :aria-label="t('vault.productViewLabel')">
              <button
                type="button"
                class="inline-flex h-8 items-center gap-1.5 rounded-[8px] px-2.5 text-xs font-semibold transition-colors"
                :class="featuredViewMode === 'grid' ? 'bg-secondary text-foreground' : 'text-muted-foreground hover:text-foreground'"
                :aria-pressed="featuredViewMode === 'grid'"
                @click="setFeaturedViewMode('grid')"
              >
                <LayoutGrid class="h-3.5 w-3.5" aria-hidden="true" />
                <span>{{ t('vault.viewCards') }}</span>
              </button>
              <button
                type="button"
                class="inline-flex h-8 items-center gap-1.5 rounded-[8px] px-2.5 text-xs font-semibold transition-colors"
                :class="featuredViewMode === 'list' ? 'bg-secondary text-foreground' : 'text-muted-foreground hover:text-foreground'"
                :aria-pressed="featuredViewMode === 'list'"
                @click="setFeaturedViewMode('list')"
              >
                <List class="h-3.5 w-3.5" aria-hidden="true" />
                <span>{{ t('vault.viewList') }}</span>
              </button>
            </div>
            <Button as-child variant="outline" size="sm" class="rounded-full"><RouterLink to="/products">{{ t('home.featured.viewAll') }}</RouterLink></Button>
          </div>
        </div>

        <template v-if="productsLoading">
          <div v-if="featuredViewMode === 'list'" class="space-y-2.5">
            <div v-for="i in 10" :key="i" class="h-[76px] rounded-lg border bg-card"></div>
          </div>
          <div v-else class="grid gap-4 grid-cols-[repeat(auto-fill,minmax(228px,1fr))]">
            <div v-for="i in 10" :key="i" class="h-[280px] rounded-lg border bg-card"></div>
          </div>
        </template>
        <div v-else-if="products.length" :class="featuredViewMode === 'list' ? 'space-y-2.5' : 'grid gap-4 grid-cols-[repeat(auto-fill,minmax(228px,1fr))]'">
          <template v-if="featuredViewMode === 'list'">
            <VaultProductListItem
              v-for="(product, idx) in products"
              :key="product.id"
              :product="product"
              :index="idx"
              @quick-buy="openQuickBuy"
            />
          </template>
          <template v-else>
            <VaultProductCard
              v-for="(product, idx) in products"
              :key="product.id"
              :product="product"
              :index="idx"
              @quick-buy="openQuickBuy"
            />
          </template>
        </div>
        <div v-else class="flex flex-col items-center gap-3 rounded-lg border border-dashed py-14 text-center text-muted-foreground">
          <PackageOpen class="h-12 w-12 opacity-60" />
          <p>{{ t('home.featured.empty') }}</p>
        </div>
      </section>

    </template>

    <ProductQuickBuy
      v-if="quickBuyProduct"
      :product="quickBuyProduct"
      :visible="quickBuyVisible"
      @update:visible="quickBuyVisible = $event"
    />

    <AnnouncementModal
      v-if="activeAnnouncement"
      :announcement="activeAnnouncement"
      :visible="announcementVisible"
      @update:visible="announcementVisible = $event"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ChevronDown, ChevronLeft, ChevronRight, LayoutGrid, List, PackageOpen, Search, SearchX, Tag, X } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { categoryAPI, postAPI, productAPI } from '../../api'
import { buildCategoryGroups, type PublicCategory } from '../../utils/category'
import { getImageUrl } from '../../utils/image'
import { useLocalized } from '../../composables/useProduct'
import { useProductList } from '../../composables/useProductList'
import { useProductListGroups } from '../../composables/useProductListGroups'
import { usePageSeo } from '../../composables/usePageSeo'
import { useAppStore } from '../../stores/app'
import VaultProductCard from './components/VaultProductCard.vue'
import VaultProductListItem from './components/VaultProductListItem.vue'
import VaultCategorySidebar from './components/VaultCategorySidebar.vue'
import VaultBannerHero from './components/VaultBannerHero.vue'
import ProductQuickBuy from '../../components/ProductQuickBuy.vue'
import AnnouncementModal from '../../components/AnnouncementModal.vue'
import { useAnnouncement, type HomeAnnouncement } from '../../composables/useAnnouncement'
import { useVaultProductViewMode } from '../../composables/useVaultProductViewMode'

const route = useRoute()
const { t } = useI18n()
const { getLocalizedText } = useLocalized()
const appStore = useAppStore()
const { viewMode: featuredViewMode, setViewMode: setFeaturedViewMode } = useVaultProductViewMode()

const isListMode = computed(() => appStore.config?.template_mode === 'list')

// ==================== 快速购买 ====================
const quickBuyProduct = ref<any>(null)
const quickBuyVisible = ref(false)
const openQuickBuy = (product: any) => {
  quickBuyProduct.value = product
  quickBuyVisible.value = true
}

// ==================== 列表模式 ====================
const {
  loading: listLoading,
  products: listProducts,
  selectedCategory,
  searchQuery,
  currentPage: listCurrentPage,
  totalPages: listTotalPages,
  expandedParentIds,
  categoryGroups,
  categoryMap: listCategoryMap,
  selectCategory,
  toggleParentCategory,
  changePage: listChangePage,
  clearSearch,
  initialize: listInitialize,
  cleanup: listCleanup,
} = useProductList({ pageSize: 20, homeRouteName: 'home' })

const listProductGroups = useProductListGroups(listProducts, listCategoryMap)

const listPageWindow = computed(() => {
  const total = listTotalPages.value
  const cur = listCurrentPage.value
  const start = Math.max(1, cur - 2)
  const end = Math.min(total, start + 4)
  const realStart = Math.max(1, end - 4)
  const pages: number[] = []
  for (let p = realStart; p <= end; p++) pages.push(p)
  return pages
})

const resetFilters = () => {
  clearSearch()
  selectCategory(null)
}

// ==================== 卡片模式 ====================
const products = ref<any[]>([])
const productsLoading = ref(true)
const notices = ref<any[]>([])
const noticesLoading = ref(true)
type VaultHomeCategory = PublicCategory & { children: PublicCategory[] }
const topCategories = ref<VaultHomeCategory[]>([])
const expandedCategoryId = ref<number | null>(null)
const categoryScroller = ref<HTMLElement | null>(null)
const childCategoryScroller = ref<HTMLElement | null>(null)

const catColors = [
  'bg-[color:var(--red)] text-white',
  'bg-[color:var(--teal)] text-white',
  'bg-[color:var(--plum)] text-white',
  'bg-[color:var(--gold)] text-[color:var(--on-gold)]',
  'bg-[color:var(--ink)] text-[color:var(--bg)]',
]
const catColor = (idx: number) => catColors[idx % catColors.length]
const catName = (cat: PublicCategory) => getLocalizedText(cat.name) || cat.slug || ''
const expandedCategory = computed(() => topCategories.value.find((category) => category.id === expandedCategoryId.value))

const toggleCategory = (categoryId: number) => {
  expandedCategoryId.value = expandedCategoryId.value === categoryId ? null : categoryId
}

const scrollCategoryRow = (row: 'parent' | 'child', direction: -1 | 1) => {
  const scroller = row === 'parent' ? categoryScroller.value : childCategoryScroller.value
  if (!scroller) return
  scroller.scrollBy({ left: direction * Math.max(scroller.clientWidth * 0.75, 240), behavior: 'smooth' })
}

const noticeEnabled = computed(() => {
  const navBuiltin = (appStore.config?.nav_config as { builtin?: Record<string, boolean> } | undefined)?.builtin
  return navBuiltin?.notice !== false
})

// ==================== 公告弹窗（版本化可关闭，两种模式共用） ====================
const { shouldShow } = useAnnouncement()
const activeAnnouncement = ref<HomeAnnouncement | null>(null)
const announcementVisible = ref(false)
const showAnnouncementIfNeeded = () => {
  const announcement = appStore.config?.announcement as HomeAnnouncement | undefined
  if (announcement && shouldShow(announcement)) {
    activeAnnouncement.value = announcement
    announcementVisible.value = true
  }
}

const loadProducts = async () => {
  productsLoading.value = true
  try {
    const res = await productAPI.list({ page: 1, page_size: 15 })
    products.value = res.data.data || []
  } catch (err) {
    console.error('Failed to load products:', err)
  } finally {
    productsLoading.value = false
  }
}

const loadCategories = async () => {
  try {
    const res = await categoryAPI.list()
    topCategories.value = buildCategoryGroups(res.data.data || [])
  } catch (err) {
    console.error('Failed to load categories:', err)
  }
}

const loadNotices = async () => {
  noticesLoading.value = true
  try {
    if (!noticeEnabled.value) {
      notices.value = []
      return
    }
    const res = await postAPI.list({ type: 'notice', page: 1, page_size: 5 })
    notices.value = res.data.data || []
  } catch (err) {
    notices.value = []
    console.error('Failed to load notices:', err)
  } finally {
    noticesLoading.value = false
  }
}

// ==================== SEO ====================
const seoCategoryName = computed(() => {
  if (!selectedCategory.value) return ''
  const cat = listCategoryMap.value.get(selectedCategory.value)
  return cat ? catName(cat) : ''
})
usePageSeo({
  canonicalPath: () => route.path,
  title: () => {
    if (route.name === 'category-products') return seoCategoryName.value || t('nav.products')
    if (route.name === 'products') return t('nav.products')
    return undefined
  },
})

onMounted(async () => {
  await appStore.loadConfig()
  if (isListMode.value) {
    await Promise.all([listInitialize(), loadNotices()])
  } else {
    await Promise.all([loadProducts(), loadCategories(), loadNotices()])
  }
  showAnnouncementIfNeeded()
})

onUnmounted(() => listCleanup())
</script>

<style scoped>
.vault-category-expand-enter-active,
.vault-category-expand-leave-active {
  overflow: hidden;
  transition: opacity 180ms ease, transform 180ms ease, max-height 180ms ease;
}

.vault-category-expand-enter-from,
.vault-category-expand-leave-to {
  max-height: 0;
  opacity: 0;
  transform: translateY(-6px);
}

.vault-category-expand-enter-to,
.vault-category-expand-leave-from {
  max-height: 220px;
  opacity: 1;
  transform: translateY(0);
}
</style>
