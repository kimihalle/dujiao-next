const DELIVERY_PATH_PATTERN = /\/2fa\/([0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12})/i

function normalizeDeliveryURL(value: unknown): string {
  const raw = String(value || '').trim()
  if (!raw) return ''
  const match = raw.match(DELIVERY_PATH_PATTERN)
  return match ? `/2fa/${match[1]}` : ''
}

/** 获取订单或子订单中的第一个安全交付页路径。 */
export function deliveryLinkFromOrder(order: any): string {
  if (!order || typeof order !== 'object') return ''

  const links = Array.isArray(order.delivery_links) ? order.delivery_links : []
  for (const link of links) {
    const url = normalizeDeliveryURL(link?.url)
    if (url) return url
  }

  // 兼容旧版 API：UUID 路径可能只存在于交付文本中。
  const payloadURL = normalizeDeliveryURL(order.fulfillment?.payload)
  if (payloadURL) return payloadURL

  const children = Array.isArray(order.children) ? order.children : []
  for (const child of children) {
    const url = deliveryLinkFromOrder(child)
    if (url) return url
  }
  return ''
}

/** 判断订单是否仍在等待上游生成 UUID 交付链接。 */
export function deliveryPendingFromOrder(order: any): boolean {
  if (!order || typeof order !== 'object') return false
  if (deliveryLinkFromOrder(order)) return false
  if (order.delivery_pending || order.fulfillment?.delivery_pending) return true
  const children = Array.isArray(order.children) ? order.children : []
  return children.some((child: any) => deliveryPendingFromOrder(child))
}

export function isSettledOrderStatus(status: unknown): boolean {
  return ['paid', 'fulfilling', 'partially_delivered', 'delivered', 'completed'].includes(String(status || '').trim())
}
