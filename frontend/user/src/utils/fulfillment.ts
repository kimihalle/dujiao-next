type TranslateFn = (key: string, params?: Record<string, any>) => string

export type FulfillmentLabelScope = 'orderDetail'

// 交付链接可能在后端站点 URL 未配置时以相对路径保存；展示给买家时补上当前店铺域名。
export const absolutizeDeliveryLine = (line: string, origin?: string) => {
  const normalizedOrigin = String(origin || '').trim().replace(/\/+$/, '')
  if (!normalizedOrigin) return line

  const separator = '----'
  const separatorIndex = line.indexOf(separator)
  if (separatorIndex < 0) return line

  const addressStart = separatorIndex + separator.length
  const address = line.slice(addressStart).trim()
  if (!address.startsWith('/2fa/')) return line

  return `${line.slice(0, addressStart)}${normalizedOrigin}${address}`
}

export const fulfillmentTypeLabel = (t: TranslateFn, type?: string, scope: FulfillmentLabelScope = 'orderDetail') => {
  if (!type) return '-'
  const baseKey = `${scope}.fulfillmentTypes`
  const map: Record<string, string> = {
    manual: t(`${baseKey}.manual`),
    auto: t(`${baseKey}.auto`),
    upstream: t(`${baseKey}.auto`),
  }
  return map[type] || type
}

export const fulfillmentStatusLabel = (t: TranslateFn, status?: string, scope: FulfillmentLabelScope = 'orderDetail') => {
  if (!status) return '-'
  const baseKey = `${scope}.fulfillmentStatuses`
  const map: Record<string, string> = {
    pending: t(`${baseKey}.pending`),
    delivered: t(`${baseKey}.delivered`),
  }
  return map[status] || status
}
