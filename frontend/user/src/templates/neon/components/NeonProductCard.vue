<template>
  <RouterLink
    :to="product.demo ? { path: `/products/${product.slug}`, query: { demo: '1' } } : `/products/${product.slug}`"
    class="neon-product-card group"
    :class="{ 'is-sold-out': soldOut }"
  >
    <div class="neon-product-card__image">
      <img
        v-if="coverImage"
        :src="coverImage"
        :alt="title"
        loading="lazy"
        decoding="async"
        @error="imageErrored = true"
      />
      <div v-else class="neon-product-card__placeholder" aria-hidden="true">
        <PackageOpen />
        <span>{{ initials }}</span>
      </div>
      <span class="neon-product-card__index">{{ String((index ?? 0) + 1).padStart(2, '0') }}</span>
      <span v-if="categoryName" class="neon-product-card__category">{{ categoryName }}</span>
      <span v-if="soldOut" class="neon-product-card__sold-out">{{ t('products.stockStatus.outOfStock') }}</span>
      <span v-else class="neon-product-card__available"><i></i>{{ getStockStatusLabel(product) }}</span>
    </div>

    <div class="neon-product-card__body">
      <div class="neon-product-card__title-row">
        <h3>{{ title }}</h3>
        <ArrowUpRight class="neon-product-card__arrow" aria-hidden="true" />
      </div>
      <p v-if="description" class="neon-product-card__description">{{ description }}</p>
      <div class="neon-product-card__meta">
        <span>{{ getFulfillmentTypeLabel(product.fulfillment_type) }}</span>
        <span v-for="tag in (product.tags ?? []).slice(0, 2)" :key="tag">{{ tag }}</span>
      </div>
      <div class="neon-product-card__bottom">
        <div class="neon-product-card__price">
          <small v-if="exclusivePrice !== null">{{ t('products.memberPriceTag') }}</small>
          <strong>{{ formatPrice(displayPrice, siteCurrency) }}</strong>
          <del v-if="exclusivePrice !== null || promo">{{ formatPrice(product.price_amount, siteCurrency) }}</del>
        </div>
        <span class="neon-product-card__buy" :aria-label="t('common.viewDetails')"><ArrowRight aria-hidden="true" /></span>
      </div>
    </div>
  </RouterLink>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowRight, ArrowUpRight, PackageOpen } from 'lucide-vue-next'
import { getFirstImageUrl, getImageUrl } from '../../../utils/image'
import { useLocalized, useProductLabels } from '../../../composables/useProduct'

const props = withDefaults(defineProps<{ product: any; index?: number }>(), { index: 0 })
const { t } = useI18n()
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const { getStockStatusLabel, getFulfillmentTypeLabel, isSoldOut, hasPromotionPrice, getPromotionPriceAmount, getCardExclusivePrice } = useProductLabels()

const imageErrored = ref(false)
const title = computed(() => getLocalizedText(props.product?.title))
const description = computed(() => getLocalizedText(props.product?.subtitle || props.product?.description))
const categoryName = computed(() => getLocalizedText(props.product?.category?.name))
const soldOut = computed(() => isSoldOut(props.product))
const promo = computed(() => hasPromotionPrice(props.product))
const exclusivePrice = computed(() => getCardExclusivePrice(props.product))
const displayPrice = computed(() => exclusivePrice.value ?? (promo.value ? getPromotionPriceAmount(props.product) : props.product.price_amount))
const initials = computed(() => title.value.trim().slice(0, 2).toUpperCase() || 'GO')
const coverImage = computed(() => {
  if (imageErrored.value) return ''
  return getFirstImageUrl(props.product?.images) || (props.product?.category?.icon ? getImageUrl(props.product.category.icon) : '')
})
</script>
