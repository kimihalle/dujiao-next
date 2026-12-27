<template>
  <RouterLink :to="product.demo ? { path: `/products/${product.slug}`, query: { demo: '1' } } : `/products/${product.slug}`" class="unicorn-product-card" :class="{ 'is-sold-out': soldOut }">
    <div class="unicorn-product-card__head">
      <div class="unicorn-product-card__mark"><span>{{ String((index ?? 0) + 1).padStart(2, '0') }}</span></div>
      <span class="unicorn-product-card__category">{{ categoryName || t('products.categoryLabel') }}</span>
      <ArrowUpRight aria-hidden="true" />
    </div>
    <div class="unicorn-product-card__body">
      <h3>{{ title }}</h3>
      <p v-if="description">{{ description }}</p>
      <div class="unicorn-product-card__meta">
        <span>{{ getFulfillmentTypeLabel(product.fulfillment_type) }}</span>
        <span :class="{ 'is-danger': soldOut, 'is-warning': !soldOut && product.stock_status === 'low_stock' }">{{ getStockStatusLabel(product) }}</span>
      </div>
    </div>
    <div class="unicorn-product-card__bottom">
      <div class="unicorn-product-card__price">
        <small v-if="exclusivePrice !== null">{{ t('products.memberPriceTag') }}</small>
        <strong>{{ formatPrice(displayPrice, siteCurrency) }}</strong>
        <del v-if="exclusivePrice !== null || promo">{{ formatPrice(product.price_amount, siteCurrency) }}</del>
      </div>
      <span class="unicorn-product-card__buy">{{ t('common.viewDetails') }}</span>
    </div>
  </RouterLink>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowUpRight } from 'lucide-vue-next'
import { useLocalized, useProductLabels } from '../../../composables/useProduct'

const props = withDefaults(defineProps<{ product: any; index?: number }>(), { index: 0 })
const { t } = useI18n()
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const { getStockStatusLabel, getFulfillmentTypeLabel, isSoldOut, hasPromotionPrice, getPromotionPriceAmount, getCardExclusivePrice } = useProductLabels()
const title = computed(() => getLocalizedText(props.product?.title))
const description = computed(() => getLocalizedText(props.product?.subtitle || props.product?.description))
const categoryName = computed(() => getLocalizedText(props.product?.category?.name))
const soldOut = computed(() => isSoldOut(props.product))
const promo = computed(() => hasPromotionPrice(props.product))
const exclusivePrice = computed(() => getCardExclusivePrice(props.product))
const displayPrice = computed(() => exclusivePrice.value ?? (promo.value ? getPromotionPriceAmount(props.product) : props.product.price_amount))
</script>
