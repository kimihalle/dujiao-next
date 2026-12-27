<template>
  <div class="neon-home">
    <section class="neon-hero">
      <div class="neon-hero__wash" aria-hidden="true"></div>
      <div class="neon-container neon-hero__inner">
        <div class="neon-hero__content">
          <div class="neon-hero__intro">
            <span class="neon-live-dot" aria-hidden="true"></span>
            <span>{{ t('neon.heroEyebrow') }}</span>
          </div>
          <h1 class="neon-hero__title"><span>{{ t('neon.heroTitleLead') }}</span><span>{{ t('neon.heroTitleAccent') }}</span></h1>
          <p class="neon-hero__description">{{ t('neon.heroDescription') }}</p>
          <RouterLink :to="productsLocation" class="neon-hero__cta">{{ t('neon.heroButton') }}<ArrowRight aria-hidden="true" /></RouterLink>
          <div class="neon-trust-row">
            <span><ShieldCheck aria-hidden="true" />{{ t('neon.trustSecure') }}</span>
            <span><Zap aria-hidden="true" />{{ t('neon.trustFast') }}</span>
          </div>
        </div>
      </div>
      <form class="neon-search" @submit.prevent="submitSearch">
        <Search aria-hidden="true" />
        <label class="sr-only" for="neon-home-search">{{ t('products.searchLabel') }}</label>
        <input id="neon-home-search" v-model="searchTerm" :placeholder="t('products.searchBoxPlaceholder')" />
        <button type="submit">{{ t('neon.searchButton') }}<ArrowRight aria-hidden="true" /></button>
        <span class="neon-search__hint">{{ t('neon.searchHint') }}</span>
      </form>
    </section>

    <div v-if="demoMode" class="neon-demo-note neon-container"><Sparkles aria-hidden="true" />{{ t('neon.demoNotice') }}</div>

    <section v-if="categories.length" class="neon-categories neon-container">
      <div class="neon-section-heading neon-section-heading--compact">
        <div><span class="neon-eyebrow">{{ t('neon.categoryEyebrow') }}</span><h2>{{ t('neon.categoriesTitle') }}</h2></div>
        <RouterLink :to="productsLocation" class="neon-text-link">{{ t('neon.allProducts') }}<ArrowUpRight aria-hidden="true" /></RouterLink>
      </div>
      <div class="neon-category-grid">
        <RouterLink v-for="(category, index) in categories" :key="category.id" :to="demoMode ? { path: '/products', query: { demo: '1', category: String(category.id) } } : `/categories/${category.slug}`" class="neon-category-card" :style="{ '--category-index': index }">
          <span class="neon-category-card__top"><span class="neon-category-card__number">{{ String(index + 1).padStart(2, '0') }}</span><span class="neon-category-card__arrow"><ArrowUpRight aria-hidden="true" /></span></span>
          <span class="neon-category-card__visual" aria-hidden="true">
            <span class="neon-category-card__orbit"></span>
            <span class="neon-category-card__icon">
              <img v-if="category.icon" :src="getImageUrl(category.icon)" alt="" loading="lazy" />
              <component :is="categoryVisualIcon(category)" v-else />
            </span>
          </span>
          <span class="neon-category-card__bottom"><span class="neon-category-card__name">{{ categoryName(category) }}</span><span class="neon-category-card__action">{{ t('neon.categoryAction') }}</span></span>
        </RouterLink>
      </div>
    </section>

    <section class="neon-products neon-container">
      <div class="neon-section-heading">
        <div><span class="neon-eyebrow">{{ t('neon.featuredEyebrow') }}</span><h2>{{ t('neon.featuredTitle') }}</h2><p>{{ t('neon.featuredDescription') }}</p></div>
        <RouterLink :to="productsLocation" class="neon-button neon-button--outline">{{ t('neon.allProducts') }}<ArrowRight aria-hidden="true" /></RouterLink>
      </div>
      <div v-if="loading" class="neon-product-grid" aria-hidden="true">
        <div v-for="index in 6" :key="index" class="neon-product-skeleton"><div></div><span></span><i></i></div>
      </div>
      <div v-else-if="products.length" class="neon-product-grid">
        <NeonProductCard v-for="(product, index) in products" :key="product.id" :product="product" :index="index" />
      </div>
      <div v-else class="neon-empty"><PackageOpen aria-hidden="true" /><p>{{ t('home.featured.empty') }}</p></div>
    </section>

    <section v-if="posts.length" class="neon-articles neon-container">
      <div class="neon-section-heading">
        <div><span class="neon-eyebrow">{{ t('neon.articleEyebrow') }}</span><h2>{{ t('neon.articlesTitle') }}</h2><p>{{ t('neon.articlesDescription') }}</p></div>
        <RouterLink to="/blog" class="neon-text-link">{{ t('blog.readMore') }}<ArrowUpRight aria-hidden="true" /></RouterLink>
      </div>
      <div class="neon-article-grid">
        <RouterLink v-for="(post, index) in posts" :key="post.id" :to="`/blog/${post.slug}`" class="neon-article-card" :class="`neon-article-card--${index + 1}`">
          <img v-if="post.thumbnail" :src="getImageUrl(post.thumbnail)" alt="" loading="lazy" />
          <div v-else class="neon-article-card__art" aria-hidden="true"><span>{{ String(index + 1).padStart(2, '0') }}</span><Sparkles /></div>
          <div class="neon-article-card__body"><time>{{ formatDate(post.published_at) }}</time><h3>{{ getLocalizedText(post.title) }}</h3><p>{{ getLocalizedText(post.summary) }}</p><span>{{ t('neon.readArticle') }}<ArrowRight aria-hidden="true" /></span></div>
        </RouterLink>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { AppWindow, ArrowRight, ArrowUpRight, Clapperboard, Gamepad2, Layers3, PackageOpen, Search, ShieldCheck, Sparkles, Zap } from 'lucide-vue-next'
import { categoryAPI, postAPI, productAPI } from '../../api'
import { usePageSeo } from '../../composables/usePageSeo'
import { useNavConfig } from '../../composables/useNavConfig'
import { useLocalized } from '../../composables/useProduct'
import { useAppStore } from '../../stores/app'
import { getImageUrl } from '../../utils/image'
import type { PublicCategory } from '../../utils/category'
import NeonProductCard from './components/NeonProductCard.vue'
import { NEON_DEMO_CATEGORIES, NEON_DEMO_PRODUCTS, isNeonDemoQuery } from './demoData'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const automaticDemoPreview = ref(false)
const demoMode = computed(() => isNeonDemoQuery(route.query) || automaticDemoPreview.value)
const productsLocation = computed(() => ({ path: '/products', query: demoMode.value ? { demo: '1' } : {} }))
const appStore = useAppStore()
const { getLocalizedText } = useLocalized()
const { blogEnabled } = useNavConfig()
const searchTerm = ref('')
const loading = ref(true)
const products = ref<any[]>([])
const categories = ref<PublicCategory[]>([])
const posts = ref<any[]>([])
const categoryName = (category: PublicCategory) => getLocalizedText(category.name) || category.slug
const categoryVisualIcon = (category: PublicCategory) => {
  const value = `${categoryName(category)} ${category.slug || ''}`.toLowerCase()
  if (/游戏|game|gaming|playstation|xbox/.test(value)) return Gamepad2
  if (/ai|人工智能|智能|prompt/.test(value)) return Sparkles
  if (/影音|视频|video|stream|film|movie|music|订阅|subscription/.test(value)) return Clapperboard
  if (/软件|工具|license|software|app|tool/.test(value)) return AppWindow
  return Layers3
}
const formatDate = (value?: string) => value ? new Date(value).toLocaleDateString(appStore.locale) : ''

const submitSearch = () => {
  const q = searchTerm.value.trim()
  void router.push({ path: '/products', query: { ...(demoMode.value ? { demo: '1' } : {}), ...(q ? { q } : {}) } })
}

usePageSeo({ canonicalPath: () => '/', title: () => undefined })

onMounted(async () => {
  await appStore.loadConfig()
  if (demoMode.value) {
    products.value = NEON_DEMO_PRODUCTS.slice(0, 8)
    categories.value = NEON_DEMO_CATEGORIES
    loading.value = false
    return
  }
  const tasks: Promise<unknown>[] = [
    productAPI.list({ page: 1, page_size: 8 }).then((res) => { products.value = res.data.data || [] }).catch((error) => console.error('Failed to load neon products:', error)),
    categoryAPI.list().then((res) => { categories.value = (res.data.data || []).slice(0, 4) }).catch((error) => console.error('Failed to load neon categories:', error)),
  ]
  if (blogEnabled.value) {
    tasks.push(postAPI.list({ page: 1, page_size: 3, type: 'blog' }).then((res) => { posts.value = res.data.data || [] }).catch((error) => console.error('Failed to load neon articles:', error)))
  }
  await Promise.all(tasks)
  if (import.meta.env.DEV && products.value.length === 0) {
    automaticDemoPreview.value = true
    products.value = NEON_DEMO_PRODUCTS.slice(0, 8)
    categories.value = NEON_DEMO_CATEGORIES
  }
  loading.value = false
})
</script>
