<template>
  <div v-if="demoMode && demoProduct" class="unicorn-demo-detail unicorn-container">
    <div class="unicorn-demo-detail__breadcrumb">
      <RouterLink to="/">{{ t('nav.home') }}</RouterLink><span>/</span>
      <RouterLink :to="{ path: '/products', query: { demo: '1' } }">{{ t('nav.products') }}</RouterLink><span>/</span>
      <span>{{ title }}</span>
    </div>

    <div class="unicorn-demo-detail__layout">
      <section class="unicorn-demo-detail__visual">
        <div class="unicorn-demo-detail__visual-info">
          <span>{{ t('unicorn.productInfo') }}</span>
          <strong>{{ categoryName }}</strong>
          <small>{{ t('unicorn.demoProductLabel') }}</small>
        </div>
      </section>

      <section class="unicorn-demo-detail__panel">
        <div class="unicorn-demo-detail__badges">
          <span>{{ categoryName }}</span>
          <span>{{ getFulfillmentTypeLabel(demoProduct.fulfillment_type) }}</span>
          <span>{{ getPurchaseTypeLabel(demoProduct.purchase_type) }}</span>
        </div>
        <h1>{{ title }}</h1>
        <p class="unicorn-demo-detail__description">{{ description }}</p>

        <div class="unicorn-demo-detail__stock">
          <span :class="{ 'is-empty': demoProduct.stock_status === 'out_of_stock' }"></span>
          {{ getStockStatusLabel(demoProduct) }}
        </div>

        <div v-if="variants.length" class="unicorn-demo-detail__options">
          <div class="unicorn-demo-detail__section-label">{{ t('productDetail.skuTitle') }}</div>
          <button
            v-for="(variant, index) in variants"
            :key="index"
            type="button"
            :class="{ active: selectedVariant === index }"
            @click="selectedVariant = Number(index)"
          >
            {{ getLocalizedText(variant) }}
          </button>
        </div>

        <div class="unicorn-demo-detail__price-row">
          <span>{{ t('products.price') }}</span>
          <div>
            <strong>{{ formatPrice(demoProduct.promotion_price_amount || demoProduct.price_amount, siteCurrency) }}</strong>
            <del v-if="demoProduct.promotion_price_amount">{{ formatPrice(demoProduct.price_amount, siteCurrency) }}</del>
          </div>
        </div>

        <div class="unicorn-demo-detail__preview-note"><ShieldCheck aria-hidden="true" />{{ t('unicorn.demoDetailNotice') }}</div>
        <button class="unicorn-demo-detail__action" type="button" disabled>{{ t('unicorn.demoAction') }}</button>
      </section>
    </div>
  </div>
  <div v-else-if="demoMode" class="unicorn-demo-detail unicorn-container unicorn-demo-detail--missing">
    <PackageOpen aria-hidden="true" />
    <h1>{{ t('productDetail.notFound') }}</h1>
    <RouterLink :to="{ path: '/products', query: { demo: '1' } }">{{ t('unicorn.allProducts') }}</RouterLink>
  </div>
  <ClassicProductDetail v-else />
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { PackageOpen, ShieldCheck } from 'lucide-vue-next'
import { useLocalized, useProductLabels } from '../../composables/useProduct'
import { UNICORN_DEMO_PRODUCTS, isUnicornDemoQuery } from './demoData'
import './styles/unicorn.css'

const ClassicProductDetail = defineAsyncComponent(() => import('../../views/ProductDetail.vue'))
const { t } = useI18n()
const route = useRoute()
const { getLocalizedText, formatPrice, siteCurrency } = useLocalized()
const { getFulfillmentTypeLabel, getPurchaseTypeLabel, getStockStatusLabel } = useProductLabels()
const demoMode = computed(() => isUnicornDemoQuery(route.query))
const demoProduct = computed(() => UNICORN_DEMO_PRODUCTS.find((product) => product.slug === route.params.slug))
const title = computed(() => getLocalizedText(demoProduct.value?.title))
const description = computed(() => getLocalizedText(demoProduct.value?.description))
const categoryName = computed(() => getLocalizedText(demoProduct.value?.category?.name))
const variants = computed(() => demoProduct.value?.demo_variants ?? [])
const selectedVariant = ref(0)
</script>
