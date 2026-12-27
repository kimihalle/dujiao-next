<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AdminCategory, AdminSiteConnection } from '@/api/types'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { confirmAction } from '@/utils/confirm'
import { notifyError, notifySuccess } from '@/utils/notify'
import TextDownloadPolicy from './components/TextDownloadPolicy.vue'
import { getLocalizedText } from '@/utils/format'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const loadingConnections = ref(true)
const connections = ref<AdminSiteConnection[]>([])
const connectionId = ref<number | null>(null)
const activeTab = ref('catalog')
const pendingRequests = ref(0)
const busy = computed(() => pendingRequests.value > 0)
const balance = ref<Record<string, unknown> | null>(null)
const testMode = ref(false)
const products = ref<Record<string, any>[]>([])
const categories = ref<AdminCategory[]>([])
const selectedProductIds = ref<Set<string>>(new Set())
const publishedProductRefs = ref<Set<string>>(new Set())
const publishedProductSlugs = ref<Set<string>>(new Set())
const siteCurrency = ref('CNY')
const publishCategoryId = ref('')
const exchangeRate = ref('')
const exchangeRateDate = ref('')
const exchangeRateLoading = ref(false)
const exchangeRateError = ref(false)
const markupPercent = ref('0')
const publishing = ref(false)
const blockTextDownload = ref(true)
const selectedProduct = ref<Record<string, any> | null>(null)
const quoteResult = ref<Record<string, any> | null>(null)
const result = ref<unknown>(null)
const orderItems = ref<Record<string, any>[]>([])
const downloadFormat = ref('tdata')
const depositResult = ref<Record<string, any> | null>(null)
const form = reactive({
  product: '',
  quantity: 1,
  orderId: '',
  accountId: '',
  jobId: '',
  accounts: '',
  depositAmount: 10,
  depositMethod: 'cryptobot',
  invoiceId: '',
  activityOrder: '',
  activityAccount: '',
  activityType: '',
  activityLimit: 100,
})

const selectedConnection = computed(() => connections.value.find((item) => item.id === connectionId.value) || null)
const selectableCategories = computed(() => {
  const parentIds = new Set(categories.value.map((category) => category.parent_id).filter((id) => id > 0))
  return categories.value.filter((category) => category.is_active && !parentIds.has(category.id))
})
const selectableProducts = computed(() => products.value.filter((product) => !isProductPublished(product)))
const allProductsSelected = computed(() => selectableProducts.value.length > 0 && selectableProducts.value.every((product) => selectedProductIds.value.has(String(product.id))))
const canPublishSelected = computed(() => {
  const fx = Number(exchangeRate.value)
  const markup = Number(markupPercent.value)
  return selectedProductIds.value.size > 0 && Boolean(publishCategoryId.value)
    && Number.isFinite(fx) && fx > 0 && Number.isFinite(markup) && markup >= 0
})
const tabs = computed(() => [
  { id: 'catalog', label: t('fastAccs.tabs.catalog') },
  { id: 'orders', label: t('fastAccs.tabs.orders') },
  { id: 'accounts', label: t('fastAccs.tabs.accounts') },
  { id: 'funds', label: t('fastAccs.tabs.funds') },
  { id: 'activity', label: t('fastAccs.tabs.activity') },
])

const asList = (value: any, ...keys: string[]) => {
  if (Array.isArray(value)) return value
  for (const key of keys) if (Array.isArray(value?.[key])) return value[key]
  return []
}
const pretty = (value: unknown) => value == null ? '' : JSON.stringify(value, null, 2)
const productName = (product: Record<string, any>) => getLocalizedText(product.name || product.position || product.id)
const categoryNameZh = (category: AdminCategory) => {
  const names = category.name || {}
  return String(names['zh-CN'] || names.zh || names['zh-TW'] || getLocalizedText(names) || '')
}
const money = (value: unknown) => {
  const number = Number(value)
  return Number.isFinite(number) ? number.toFixed(2) : String(value ?? '-')
}
const normalizeSupplierRef = (value: unknown) => String(value ?? '').trim().toLowerCase()
const supplierSlugPart = (id: unknown) => normalizeSupplierRef(id).replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '')
const supplierSlug = (id: unknown) => `fast-accs-${supplierSlugPart(id)}`
const legacySupplierSlug = (id: unknown) => `digital-${supplierSlugPart(id)}`
const isProductPublished = (product: Record<string, any>) => {
  const ref = normalizeSupplierRef(product.id)
  if (!ref) return false
  return publishedProductRefs.value.has(ref)
    || publishedProductSlugs.value.has(supplierSlug(ref))
    || publishedProductSlugs.value.has(legacySupplierSlug(ref))
}

const loadConnections = async () => {
  loadingConnections.value = true
  try {
    const response = await adminAPI.getSiteConnections({ page: 1, page_size: 100 })
    connections.value = (response.data.data || []).filter((item: AdminSiteConnection) => item.protocol === 'fast-accs')
    const requested = Number(route.query.connection_id)
    if (requested && connections.value.some((item) => item.id === requested)) connectionId.value = requested
    else if (!selectedConnection.value) connectionId.value = connections.value[0]?.id ?? null
  } catch (error: any) {
    notifyError(error?.response?.data?.message || error?.message || t('fastAccs.loadFailed'))
  } finally {
    loadingConnections.value = false
  }
}

const call = async (action: string, options: { resourceId?: string; query?: Record<string, string>; payload?: unknown } = {}) => {
  if (!connectionId.value) return null
  pendingRequests.value++
  try {
    const response = await adminAPI.fastAccsAction(connectionId.value, {
      action,
      resource_id: options.resourceId,
      query: options.query,
      payload: options.payload,
    })
    const data = response.data?.data
    testMode.value = Boolean(data?.test_mode)
    const value = data?.result
    result.value = value ?? null
    return value
  } catch (error: any) {
    notifyError(error?.response?.data?.msg || error?.response?.data?.message || error?.message || t('fastAccs.requestFailed'))
    return null
  } finally {
    pendingRequests.value = Math.max(0, pendingRequests.value - 1)
  }
}

const loadBalance = async () => {
  const value = await call('balance')
  if (value) balance.value = value as Record<string, unknown>
}
const loadProducts = async () => {
  const [value] = await Promise.all([
    call('products', { query: { in_stock: 'true' } }),
    loadPublishedProducts(),
  ])
  if (value) {
    products.value = asList(value, 'products', 'items')
    const availableIds = new Set(selectableProducts.value.map((product) => String(product.id)))
    selectedProductIds.value = new Set([...selectedProductIds.value].filter((id) => availableIds.has(id)))
  }
}
const loadPublishedProducts = async () => {
  if (!connectionId.value) {
    publishedProductRefs.value = new Set()
    publishedProductSlugs.value = new Set()
    return
  }

  const refs = new Set<string>()
  const slugs = new Set<string>()
  const pageSize = 200
  for (let page = 1; page <= 100; page += 1) {
    try {
      const response = await adminAPI.getProductMappings({ connection_id: connectionId.value, page, page_size: pageSize })
      const mappings = (response.data.data || []) as Array<Record<string, any>>
      for (const mapping of mappings) {
        const ref = normalizeSupplierRef(mapping.upstream_product_ref)
        if (ref) refs.add(ref)
        const slug = normalizeSupplierRef(mapping.product?.slug)
        if (slug) slugs.add(slug)
      }
      const totalPages = Number(response.data.pagination?.total_page || 1)
      if (!mappings.length || page >= totalPages) break
    } catch {
      break
    }
  }
  publishedProductRefs.value = refs
  publishedProductSlugs.value = slugs
}
const loadPublicationOptions = async () => {
  try {
    const [categoryResponse, settingsResponse] = await Promise.all([
      adminAPI.getCategories({ type: 'product' }),
      adminAPI.getSettings({ key: 'site_config' }),
    ])
    categories.value = categoryResponse.data.data || []
    const rawCurrency = String((settingsResponse.data?.data as Record<string, unknown> | undefined)?.currency || 'CNY').trim().toUpperCase()
    siteCurrency.value = /^[A-Z]{3}$/.test(rawCurrency) ? rawCurrency : 'CNY'
    if (siteCurrency.value === 'USD') {
      exchangeRate.value = '1'
      exchangeRateDate.value = ''
      exchangeRateError.value = false
    } else {
      await refreshExchangeRate()
    }
  } catch (error: any) {
    notifyError(error?.response?.data?.message || error?.message || t('fastAccs.publishOptionsFailed'))
  }
}

const refreshExchangeRate = async () => {
  if (siteCurrency.value === 'USD') {
    exchangeRate.value = '1'
    exchangeRateDate.value = ''
    exchangeRateError.value = false
    return
  }

  if (!connectionId.value) return
  exchangeRateLoading.value = true
  exchangeRateError.value = false
  try {
    // 由后端识别供应商币种并请求汇率，避免浏览器跨域请求公共汇率服务失败。
    const response = await adminAPI.refreshSiteConnectionExchangeRate(connectionId.value, siteCurrency.value)
    const data = response.data?.data as { rate?: number; date?: string } | undefined
    const rate = Number(data?.rate)
    if (!Number.isFinite(rate) || rate <= 0) throw new Error('invalid exchange rate')
    exchangeRate.value = String(rate)
    exchangeRateDate.value = String(data?.date || '')
    if (selectedConnection.value) selectedConnection.value.exchange_rate = rate
  } catch (error: any) {
    exchangeRateError.value = true
    notifyError(t('fastAccs.exchangeRateFailed') + (error?.response?.data?.message ? `: ${error.response.data.message}` : ''))
  } finally {
    exchangeRateLoading.value = false
  }
}

const toggleProductSelection = (id: string, checked: boolean | 'indeterminate') => {
  const product = products.value.find((item) => String(item.id) === id)
  if (!product || isProductPublished(product)) return
  const next = new Set(selectedProductIds.value)
  if (checked === true) next.add(id)
  else next.delete(id)
  selectedProductIds.value = next
}
const toggleAllProducts = () => {
  selectedProductIds.value = allProductsSelected.value
    ? new Set()
    : new Set(selectableProducts.value.map((product) => String(product.id)))
}
const publishSelectedProducts = async () => {
  const selected = products.value.filter((product) => selectedProductIds.value.has(String(product.id)) && !isProductPublished(product))
  const fx = Number(exchangeRate.value)
  const markup = Number(markupPercent.value)
  if (!selected.length || !publishCategoryId.value || !Number.isFinite(fx) || fx <= 0 || !Number.isFinite(markup) || markup < 0) return

  const confirmed = await confirmAction({
    description: t('fastAccs.publishConfirm', { count: selected.length, currency: siteCurrency.value }),
    confirmText: t('fastAccs.publishSelected'),
  })
  if (!confirmed) return

  publishing.value = true
  let created = 0
  let skipped = 0
  const failed: string[] = []
  try {
    for (const supplierProduct of selected) {
      const id = String(supplierProduct.id || '').trim()
      const sourcePrice = Number(supplierProduct.price)
      const slug = supplierSlug(id)
      const name = productName(supplierProduct)
      if (!id || !slug || !Number.isFinite(sourcePrice) || sourcePrice <= 0) {
        failed.push(name)
        continue
      }
      try {
        const existingResponse = await adminAPI.getProducts({ search: slug, page: 1, page_size: 200 })
        const existing = (existingResponse.data.data || []).find((item: any) => item.slug === slug)
        if (existing && (existing.is_mapped || existing.fulfillment_type === 'upstream')) {
          skipped++
          continue
        }
        await adminAPI.importUpstreamProductByRef({
          connection_id: connectionId.value,
          product_ref: id,
          category_id: Number(publishCategoryId.value),
          slug,
          exchange_rate: fx,
          markup_percent: markup,
          block_txt_download: blockTextDownload.value,
        })
        created++
      } catch {
        failed.push(name)
      }
    }
    selectedProductIds.value = new Set()
    await loadPublishedProducts()
    if (created || skipped) notifySuccess(t('fastAccs.publishResult', { created, skipped }))
    if (failed.length) notifyError(t('fastAccs.publishFailed', { count: failed.length, names: failed.slice(0, 3).join(', ') }))
  } finally {
    publishing.value = false
  }
}
const loadCatalog = async () => {
  await Promise.all([loadBalance(), loadProducts()])
}
const showProduct = async (product: Record<string, any>) => {
  selectedProduct.value = product
  form.product = String(product.id)
  const value = await call('product', { resourceId: String(product.id) })
  if (value) selectedProduct.value = value as Record<string, any>
}

const requestQuote = async () => {
  if (!form.product || form.quantity < 1) return
  quoteResult.value = await call('quote', {
    payload: { items: [{ product: form.product, quantity: Number(form.quantity) }] },
  }) as Record<string, any> | null
}
const placeOrder = async () => {
  if (!quoteResult.value || !form.product || form.quantity < 1) return
  const total = quoteResult.value.total
  const confirmed = await confirmAction({
    description: t('fastAccs.orderConfirm', { total: money(total), currency: String(quoteResult.value.currency || 'USD') }),
    confirmText: t('fastAccs.placeOrder'),
    variant: 'destructive',
  })
  if (!confirmed) return
  const clientOrderId = `dujiao-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
  const value = await call('create_order', {
    payload: {
      items: [{ product: form.product, quantity: Number(form.quantity) }],
      client_order_id: clientOrderId,
      expected_total: total,
      allow_partial: false,
    },
  })
  if (value) {
    notifySuccess(t('fastAccs.orderSubmitted'))
    quoteResult.value = null
    form.orderId = String((value as any).id || '')
    await loadOrders()
  }
}

const loadOrders = async () => {
  const value = await call('orders')
  if (value) orderItems.value = asList(value, 'orders', 'items')
}
const loadOrder = async (includeSessions = false) => {
  if (!form.orderId.trim()) return
  await call('order', {
    resourceId: form.orderId.trim(),
    query: includeSessions ? { include: 'sessions' } : undefined,
  })
}
const downloadFiles = async (action: 'order_files' | 'account_files') => {
  if (!connectionId.value) return
  const resourceId = action === 'order_files' ? form.orderId.trim() : form.accountId.trim()
  if (!resourceId) return
  pendingRequests.value++
  try {
    const response = await adminAPI.fastAccsAction(connectionId.value, {
      action,
      resource_id: resourceId,
      query: { format: downloadFormat.value },
    }, true)
    const blob = response.data as Blob
    const url = URL.createObjectURL(blob)
    const anchor = document.createElement('a')
    anchor.href = url
    anchor.download = `fast-accs-${resourceId}-${downloadFormat.value}.${downloadFormat.value === 'txt' ? 'txt' : 'zip'}`
    anchor.click()
    URL.revokeObjectURL(url)
  } catch (error: any) {
    notifyError(error?.response?.data?.msg || error?.message || t('fastAccs.requestFailed'))
  } finally {
    pendingRequests.value = Math.max(0, pendingRequests.value - 1)
  }
}

const openAccount = async () => {
  if (form.accountId.trim()) await call('account', { resourceId: form.accountId.trim() })
}
const checkCode = async (action: 'code_open' | 'code_poll' | 'code_close') => {
  if (!form.accountId.trim()) return
  const value = await call(action, { resourceId: form.accountId.trim() })
  if (action === 'code_poll' && value) result.value = value
}
const createJob = async (action: 'close_sessions' | 'remove_2fa') => {
  const accountIds = form.accounts.split(',').map((part) => Number(part.trim())).filter((id) => Number.isSafeInteger(id) && id > 0)
  if (!accountIds.length) return
  const confirmed = await confirmAction({
    description: t('fastAccs.jobConfirm', { action: t(action === 'close_sessions' ? 'fastAccs.closeSessions' : 'fastAccs.remove2FA'), count: accountIds.length }),
    confirmText: t('fastAccs.startJob'),
    variant: 'destructive',
  })
  if (!confirmed) return
  const value = await call('jobs', { payload: { action, accounts: accountIds } }) as Record<string, any> | null
  if (value?.id) form.jobId = String(value.id)
}
const loadJob = async () => {
  if (form.jobId.trim()) await call('job', { resourceId: form.jobId.trim() })
}

const createDeposit = async () => {
  if (Number(form.depositAmount) <= 0) return
  const value = await call('create_deposit', {
    payload: { amount: Number(form.depositAmount), method: form.depositMethod },
  }) as Record<string, any> | null
  if (value) {
    depositResult.value = value
    form.invoiceId = String(value.invoice_id || '')
  }
}
const checkDeposit = async () => {
  if (!form.invoiceId.trim()) return
  depositResult.value = await call('deposit', { resourceId: form.invoiceId.trim() }) as Record<string, any> | null
}

const loadActivity = async () => {
  const query: Record<string, string> = { limit: String(Math.min(1000, Math.max(1, Number(form.activityLimit) || 100))) }
  if (form.activityOrder.trim()) query.order = form.activityOrder.trim()
  if (form.activityAccount.trim()) query.account = form.activityAccount.trim()
  if (form.activityType.trim()) query.type = form.activityType.trim()
  await call('activity', { query })
}
const loadAccountActivity = async () => {
  if (form.accountId.trim()) await call('account_activity', { resourceId: form.accountId.trim() })
}

watch([() => form.product, () => form.quantity], () => {
  quoteResult.value = null
})

watch(connectionId, async (id) => {
  balance.value = null
  products.value = []
  publishedProductRefs.value = new Set()
  publishedProductSlugs.value = new Set()
  selectedProductIds.value = new Set()
  selectedProduct.value = null
  quoteResult.value = null
  orderItems.value = []
  result.value = null
  depositResult.value = null
  const connection = connections.value.find((item) => item.id === id)
  markupPercent.value = String(connection?.price_markup_percent ?? 0)
  if (id) await Promise.all([loadCatalog(), loadPublicationOptions()])
})

onMounted(() => {
  void loadConnections()
})
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
      <div>
        <h1 class="text-2xl font-semibold text-foreground">{{ t('fastAccs.title') }}</h1>
        <p class="mt-1 text-sm text-muted-foreground">{{ t('fastAccs.subtitle') }}</p>
      </div>
      <div class="flex items-center gap-2">
        <select v-model.number="connectionId" class="h-9 min-w-56 rounded-md border border-input bg-background px-3 text-sm" :disabled="loadingConnections || connections.length === 0">
          <option :value="null">{{ t('fastAccs.selectConnection') }}</option>
          <option v-for="connection in connections" :key="connection.id" :value="connection.id">{{ connection.name }}</option>
        </select>
        <Button variant="outline" :disabled="busy || !connectionId" @click="loadCatalog">{{ t('fastAccs.refresh') }}</Button>
      </div>
    </div>

    <div v-if="!loadingConnections && connections.length === 0" class="rounded-xl border border-dashed border-border bg-card p-8 text-center">
      <p class="text-sm text-muted-foreground">{{ t('fastAccs.noConnection') }}</p>
      <Button class="mt-4" @click="router.push('/site-connections')">{{ t('fastAccs.setupConnection') }}</Button>
    </div>

    <template v-else-if="selectedConnection">
      <div class="grid gap-3 sm:grid-cols-2">
        <div class="rounded-xl border border-border bg-card p-4">
          <div class="flex items-center justify-between">
            <span class="text-sm text-muted-foreground">{{ t('fastAccs.balance') }}</span>
            <Button size="sm" variant="ghost" :disabled="busy" @click="loadBalance">{{ t('fastAccs.refresh') }}</Button>
          </div>
          <div class="mt-2 text-3xl font-semibold tabular-nums">{{ balance ? `${money(balance.balance)} ${balance.currency || 'USD'}` : '—' }}</div>
          <span v-if="testMode" class="mt-2 inline-flex rounded-full bg-emerald-50 px-2 py-1 text-xs font-medium text-emerald-700">{{ t('fastAccs.testMode') }}</span>
          <span v-else-if="balance" class="mt-2 inline-flex rounded-full bg-amber-50 px-2 py-1 text-xs font-medium text-amber-700">{{ t('fastAccs.liveMode') }}</span>
        </div>
        <div class="rounded-xl border border-border bg-card p-4">
          <div class="text-sm text-muted-foreground">{{ t('fastAccs.connection') }}</div>
          <div class="mt-2 font-medium">{{ selectedConnection.name }}</div>
          <div class="mt-1 truncate text-xs text-muted-foreground">{{ selectedConnection.base_url }}</div>
        </div>
      </div>

      <div class="flex gap-1 overflow-x-auto rounded-lg border border-border bg-muted/40 p-1">
        <button v-for="tab in tabs" :key="tab.id" class="shrink-0 rounded-md px-3 py-2 text-sm transition-colors" :class="activeTab === tab.id ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'" @click="activeTab = tab.id">{{ tab.label }}</button>
      </div>

      <section v-if="activeTab === 'catalog'" class="grid gap-4 xl:grid-cols-[minmax(0,1.6fr)_minmax(300px,0.8fr)]">
        <div class="overflow-hidden rounded-xl border border-border bg-card">
          <div class="flex items-center justify-between gap-3 border-b border-border px-4 py-3">
            <div><h2 class="font-medium">{{ t('fastAccs.products') }}</h2><p class="mt-1 text-xs text-muted-foreground">{{ t('fastAccs.catalogRateHint') }}</p></div>
            <Button size="sm" variant="outline" :disabled="busy" @click="loadProducts">{{ t('fastAccs.refreshProducts') }}</Button>
          </div>
          <div class="space-y-3 border-b border-border bg-muted/20 p-4">
            <p class="text-xs text-muted-foreground">{{ t('fastAccs.publishWarning') }}</p>
            <div class="grid gap-2 sm:grid-cols-3">
              <label class="space-y-1 text-xs text-muted-foreground"><span>{{ t('fastAccs.publishCategory') }}</span>
                <select v-model="publishCategoryId" class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm text-foreground">
                  <option value="">{{ t('fastAccs.publishCategoryPlaceholder') }}</option>
                  <option v-for="category in selectableCategories" :key="category.id" :value="String(category.id)">{{ categoryNameZh(category) }}</option>
                </select>
              </label>
              <div class="space-y-1 text-xs text-muted-foreground">
                <label :for="'fast-accs-exchange-rate'">{{ t('fastAccs.exchangeRate', { currency: siteCurrency }) }}</label>
                <div class="flex gap-2">
                  <Input id="fast-accs-exchange-rate" v-model="exchangeRate" type="number" min="0.0001" step="0.0001" />
                  <Button type="button" variant="outline" size="sm" class="shrink-0" :disabled="exchangeRateLoading || siteCurrency === 'USD'" @click="refreshExchangeRate">
                    {{ exchangeRateLoading ? t('fastAccs.exchangeRateLoading') : t('fastAccs.refreshExchangeRate') }}
                  </Button>
                </div>
                <p v-if="exchangeRateDate" class="text-[11px]">{{ t('fastAccs.exchangeRateDate', { date: exchangeRateDate }) }}</p>
                <p v-else-if="exchangeRateError" class="text-[11px] text-destructive">{{ t('fastAccs.exchangeRateManualHint') }}</p>
                <p v-else class="text-[11px]">{{ t('fastAccs.exchangeRateHint', { currency: siteCurrency }) }}</p>
              </div>
              <label class="space-y-1 text-xs text-muted-foreground"><span>{{ t('fastAccs.markupPercent') }}</span><Input v-model="markupPercent" type="number" min="0" step="1" /></label>
            </div>
            <TextDownloadPolicy v-model="blockTextDownload" :disabled="publishing" />
            <div class="flex items-center justify-between gap-3">
              <span class="text-xs text-muted-foreground">{{ t('fastAccs.selectedCount', { count: selectedProductIds.size }) }}</span>
              <Button size="sm" :disabled="publishing || !canPublishSelected" @click="publishSelectedProducts">{{ publishing ? t('fastAccs.publishing') : t('fastAccs.publishSelected') }}</Button>
            </div>
          </div>
          <div class="overflow-x-auto">
            <Table class="min-w-[800px]">
              <TableHeader><TableRow><TableHead class="w-10"><Checkbox :model-value="allProductsSelected ? true : (selectedProductIds.size ? 'indeterminate' : false)" @update:model-value="toggleAllProducts" /></TableHead><TableHead>{{ t('fastAccs.product') }}</TableHead><TableHead>{{ t('fastAccs.status') }}</TableHead><TableHead>{{ t('fastAccs.stock') }}</TableHead><TableHead>{{ t('fastAccs.price') }}</TableHead><TableHead>{{ t('fastAccs.age') }}</TableHead><TableHead>{{ t('fastAccs.formats') }}</TableHead><TableHead /></TableRow></TableHeader>
              <TableBody>
                <TableRow v-for="product in products" :key="product.id">
                  <TableCell><Checkbox :disabled="isProductPublished(product)" :model-value="selectedProductIds.has(String(product.id))" @update:model-value="(checked) => toggleProductSelection(String(product.id), checked)" /></TableCell>
                  <TableCell><div class="font-medium">{{ productName(product) }}</div><div class="text-xs text-muted-foreground">{{ product.id }} · {{ product.phone_code || product.iso }}</div></TableCell>
                  <TableCell>
                    <span
                      class="inline-flex rounded-full border px-2 py-0.5 text-xs"
                      :class="isProductPublished(product) ? 'border-emerald-200 bg-emerald-50 text-emerald-700' : 'border-border bg-muted/30 text-muted-foreground'"
                    >
                      {{ isProductPublished(product) ? t('fastAccs.published') : t('fastAccs.notPublished') }}
                    </span>
                  </TableCell>
                  <TableCell>{{ product.stock ?? '—' }}</TableCell>
                  <TableCell>{{ money(product.price) }} {{ product.currency || 'USD' }}</TableCell>
                  <TableCell>{{ product.age_days ?? '—' }}</TableCell>
                  <TableCell class="max-w-40 truncate">{{ (product.formats || []).join(', ') || '—' }}</TableCell>
                  <TableCell><Button size="sm" variant="ghost" @click="showProduct(product)">{{ t('fastAccs.details') }}</Button></TableCell>
                </TableRow>
                <TableRow v-if="!products.length"><TableCell colspan="8" class="py-8 text-center text-muted-foreground">{{ t('fastAccs.noProducts') }}</TableCell></TableRow>
              </TableBody>
            </Table>
          </div>
        </div>
        <div class="space-y-4">
          <div class="rounded-xl border border-border bg-card p-4">
            <h2 class="font-medium">{{ t('fastAccs.buyTitle') }}</h2>
            <p class="mt-1 text-xs text-muted-foreground">{{ t('fastAccs.buyHint') }}</p>
            <div class="mt-4 space-y-3">
              <div><label class="mb-1 block text-xs text-muted-foreground">{{ t('fastAccs.productCode') }}</label><Input v-model="form.product" :placeholder="t('fastAccs.productCodePlaceholder')" /></div>
              <div><label class="mb-1 block text-xs text-muted-foreground">{{ t('fastAccs.quantity') }}</label><Input v-model.number="form.quantity" type="number" min="1" max="1000" /></div>
              <div class="flex gap-2"><Button variant="outline" :disabled="busy || !form.product" @click="requestQuote">{{ t('fastAccs.quote') }}</Button><Button :disabled="busy || !quoteResult" @click="placeOrder">{{ t('fastAccs.placeOrder') }}</Button></div>
              <div v-if="quoteResult" class="rounded-lg bg-muted/50 p-3 text-sm"><div>{{ t('fastAccs.quotedTotal') }}: <strong>{{ money(quoteResult.total) }} {{ quoteResult.currency || 'USD' }}</strong></div><div v-if="quoteResult.balance !== undefined" class="mt-1 text-xs text-muted-foreground">{{ t('fastAccs.balanceAfterQuote') }}: {{ money(quoteResult.balance) }} USD</div></div>
            </div>
          </div>
          <div v-if="selectedProduct" class="rounded-xl border border-border bg-card p-4">
            <h2 class="font-medium">{{ t('fastAccs.productDetails') }}</h2>
            <pre class="mt-3 max-h-64 overflow-auto whitespace-pre-wrap break-all text-xs">{{ pretty(selectedProduct) }}</pre>
          </div>
        </div>
      </section>

      <section v-else-if="activeTab === 'orders'" class="grid gap-4 xl:grid-cols-2">
        <div class="rounded-xl border border-border bg-card">
          <div class="flex items-center justify-between border-b border-border px-4 py-3"><h2 class="font-medium">{{ t('fastAccs.orderList') }}</h2><Button size="sm" variant="outline" :disabled="busy" @click="loadOrders">{{ t('fastAccs.refresh') }}</Button></div>
          <div class="max-h-[560px] overflow-auto">
            <Table><TableHeader><TableRow><TableHead>ID</TableHead><TableHead>{{ t('fastAccs.status') }}</TableHead><TableHead>{{ t('fastAccs.total') }}</TableHead><TableHead /></TableRow></TableHeader><TableBody>
              <TableRow v-for="order in orderItems" :key="String(order.id || order.client_order_id)"><TableCell>{{ order.id ?? order.client_order_id }}</TableCell><TableCell>{{ order.status || '—' }}</TableCell><TableCell>{{ order.total ?? order.amount ?? '—' }}</TableCell><TableCell><Button size="sm" variant="ghost" @click="form.orderId = String(order.id); loadOrder()">{{ t('fastAccs.details') }}</Button></TableCell></TableRow>
              <TableRow v-if="!orderItems.length"><TableCell colspan="4" class="py-8 text-center text-muted-foreground">{{ t('fastAccs.noOrders') }}</TableCell></TableRow>
            </TableBody></Table>
          </div>
        </div>
        <div class="space-y-4 rounded-xl border border-border bg-card p-4">
          <h2 class="font-medium">{{ t('fastAccs.orderLookup') }}</h2>
          <div class="flex gap-2"><Input v-model="form.orderId" :placeholder="t('fastAccs.orderId')" /><Button :disabled="busy || !form.orderId" @click="loadOrder()">{{ t('fastAccs.lookup') }}</Button></div>
          <Button size="sm" variant="outline" :disabled="busy || !form.orderId" @click="loadOrder(true)">{{ t('fastAccs.loadSessions') }}</Button>
          <div class="flex flex-wrap items-center gap-2 border-t border-border pt-4"><span class="text-xs text-muted-foreground">{{ t('fastAccs.fileFormat') }}</span><select v-model="downloadFormat" class="h-9 rounded-md border border-input bg-background px-2 text-sm"><option value="tdata">TData</option><option value="telethon">Telethon</option><option value="pyrogram">Pyrogram</option><option value="txt">TXT</option></select><Button variant="outline" :disabled="busy || !form.orderId" @click="downloadFiles('order_files')">{{ t('fastAccs.downloadOrderFiles') }}</Button></div>
          <pre v-if="result" class="max-h-[430px] overflow-auto whitespace-pre-wrap break-all rounded-lg bg-muted/50 p-3 text-xs">{{ pretty(result) }}</pre>
        </div>
      </section>

      <section v-else-if="activeTab === 'accounts'" class="grid gap-4 xl:grid-cols-2">
        <div class="space-y-4 rounded-xl border border-border bg-card p-4">
          <h2 class="font-medium">{{ t('fastAccs.accountTools') }}</h2>
          <div class="flex gap-2"><Input v-model="form.accountId" :placeholder="t('fastAccs.accountId')" /><Button :disabled="busy || !form.accountId" @click="openAccount">{{ t('fastAccs.lookup') }}</Button></div>
          <div class="flex flex-wrap gap-2"><Button size="sm" variant="outline" :disabled="busy || !form.accountId" @click="checkCode('code_open')">{{ t('fastAccs.openCode') }}</Button><Button size="sm" variant="outline" :disabled="busy || !form.accountId" @click="checkCode('code_poll')">{{ t('fastAccs.checkCode') }}</Button><Button size="sm" variant="outline" :disabled="busy || !form.accountId" @click="checkCode('code_close')">{{ t('fastAccs.closeCode') }}</Button><Button size="sm" variant="outline" :disabled="busy || !form.accountId" @click="loadAccountActivity">{{ t('fastAccs.accountActivity') }}</Button></div>
          <div class="flex flex-wrap items-center gap-2 border-t border-border pt-4"><span class="text-xs text-muted-foreground">{{ t('fastAccs.fileFormat') }}</span><select v-model="downloadFormat" class="h-9 rounded-md border border-input bg-background px-2 text-sm"><option value="tdata">TData</option><option value="telethon">Telethon</option><option value="pyrogram">Pyrogram</option><option value="txt">TXT</option></select><Button size="sm" variant="outline" :disabled="busy || !form.accountId" @click="downloadFiles('account_files')">{{ t('fastAccs.downloadAccountFiles') }}</Button></div>
          <p class="text-xs text-amber-700">{{ t('fastAccs.accountSensitiveHint') }}</p>
        </div>
        <div class="space-y-4 rounded-xl border border-border bg-card p-4">
          <h2 class="font-medium">{{ t('fastAccs.jobs') }}</h2>
          <Input v-model="form.accounts" :placeholder="t('fastAccs.accountIdsPlaceholder')" />
          <div class="flex flex-wrap gap-2"><Button size="sm" variant="outline" :disabled="busy || !form.accounts" @click="createJob('close_sessions')">{{ t('fastAccs.closeSessions') }}</Button><Button size="sm" variant="outline" :disabled="busy || !form.accounts" @click="createJob('remove_2fa')">{{ t('fastAccs.remove2FA') }}</Button></div>
          <div class="flex gap-2 border-t border-border pt-4"><Input v-model="form.jobId" :placeholder="t('fastAccs.jobId')" /><Button variant="outline" :disabled="busy || !form.jobId" @click="loadJob">{{ t('fastAccs.checkJob') }}</Button></div>
          <pre v-if="result" class="max-h-[320px] overflow-auto whitespace-pre-wrap break-all rounded-lg bg-muted/50 p-3 text-xs">{{ pretty(result) }}</pre>
        </div>
      </section>

      <section v-else-if="activeTab === 'funds'" class="grid gap-4 xl:grid-cols-2">
        <div class="space-y-4 rounded-xl border border-border bg-card p-4">
          <h2 class="font-medium">{{ t('fastAccs.createDeposit') }}</h2>
          <p class="text-xs text-muted-foreground">{{ t('fastAccs.depositHint') }}</p>
          <div><label class="mb-1 block text-xs text-muted-foreground">{{ t('fastAccs.amount') }}</label><Input v-model.number="form.depositAmount" type="number" min="1" step="0.01" /></div>
          <div><label class="mb-1 block text-xs text-muted-foreground">{{ t('fastAccs.paymentMethod') }}</label><select v-model="form.depositMethod" class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"><option value="cryptobot">CryptoBot</option><option value="heleket">Heleket</option><option value="xrocket">xRocket</option></select></div>
          <Button :disabled="busy" @click="createDeposit">{{ t('fastAccs.createInvoice') }}</Button>
          <a v-if="depositResult?.url" :href="String(depositResult.url)" target="_blank" rel="noopener noreferrer" class="block break-all text-sm text-primary underline">{{ t('fastAccs.openPaymentLink') }}</a>
        </div>
        <div class="space-y-4 rounded-xl border border-border bg-card p-4">
          <h2 class="font-medium">{{ t('fastAccs.checkDeposit') }}</h2>
          <div class="flex gap-2"><Input v-model="form.invoiceId" :placeholder="t('fastAccs.invoiceId')" /><Button variant="outline" :disabled="busy || !form.invoiceId" @click="checkDeposit">{{ t('fastAccs.lookup') }}</Button></div>
          <pre v-if="depositResult" class="max-h-[360px] overflow-auto whitespace-pre-wrap break-all rounded-lg bg-muted/50 p-3 text-xs">{{ pretty(depositResult) }}</pre>
        </div>
      </section>

      <section v-else class="space-y-4 rounded-xl border border-border bg-card p-4">
        <div><h2 class="font-medium">{{ t('fastAccs.activity') }}</h2><p class="mt-1 text-xs text-muted-foreground">{{ t('fastAccs.activityHint') }}</p></div>
        <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          <Input v-model="form.activityOrder" :placeholder="t('fastAccs.orderIdOptional')" />
          <Input v-model="form.activityAccount" :placeholder="t('fastAccs.accountIdOptional')" />
          <Input v-model="form.activityType" :placeholder="t('fastAccs.activityTypesPlaceholder')" />
          <Input v-model.number="form.activityLimit" type="number" min="1" max="1000" :placeholder="t('fastAccs.limit')" />
        </div>
        <Button variant="outline" :disabled="busy" @click="loadActivity">{{ t('fastAccs.searchActivity') }}</Button>
        <pre v-if="result" class="max-h-[600px] overflow-auto whitespace-pre-wrap break-all rounded-lg bg-muted/50 p-3 text-xs">{{ pretty(result) }}</pre>
      </section>
    </template>
  </div>
</template>
