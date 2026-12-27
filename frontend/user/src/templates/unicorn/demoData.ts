import type { PublicCategory } from '../../utils/category'

export const UNICORN_DEMO_CATEGORIES: PublicCategory[] = [
  { id: 9101, slug: 'game-credit', name: { 'zh-CN': '游戏充值', 'zh-TW': '遊戲儲值', 'en-US': 'Game Credits' } },
  { id: 9102, slug: 'ai-membership', name: { 'zh-CN': 'AI 会员', 'zh-TW': 'AI 會員', 'en-US': 'AI Membership' } },
  { id: 9103, slug: 'streaming', name: { 'zh-CN': '影音订阅', 'zh-TW': '影音訂閱', 'en-US': 'Streaming' } },
  { id: 9104, slug: 'software', name: { 'zh-CN': '软件授权', 'zh-TW': '軟體授權', 'en-US': 'Software' } },
]

const categoryById = new Map(UNICORN_DEMO_CATEGORIES.map((category) => [category.id, category]))

const demoProduct = (
  id: number,
  slug: string,
  title: Record<string, string>,
  subtitle: Record<string, string>,
  categoryId: number,
  image: string,
  priceAmount: string,
  options: Record<string, string>[],
  extra: Record<string, unknown> = {},
): Record<string, any> => ({
  id,
  slug,
  title,
  subtitle,
  description: subtitle,
  category_id: categoryId,
  category: categoryById.get(categoryId),
  images: [image],
  price_amount: priceAmount,
  fulfillment_type: 'auto',
  purchase_type: 'guest',
  stock_status: 'in_stock',
  stock_display_mode: 'exact',
  stock_quantity_hidden: false,
  auto_stock_available: 46,
  manual_stock_available: 0,
  is_sold_out: false,
  demo_variants: options,
  demo: true,
  ...extra,
})

export const UNICORN_DEMO_PRODUCTS = [
  demoProduct(
    9201,
    'unicorn-demo-game-1000',
    { 'zh-CN': '星港游戏点券 · 1000 点', 'zh-TW': '星港遊戲點券 · 1000 點', 'en-US': 'Starport Game Credits · 1,000' },
    { 'zh-CN': '数字充值卡密，付款后自动发货，适用于对应区服。', 'zh-TW': '數位儲值卡密，付款後自動發貨，適用於對應伺服器。', 'en-US': 'Digital top-up code, delivered automatically after payment for the matching region.' },
    9101,
    '/images/neon-demo/game-topup.png',
    '29.90',
    [
      { 'zh-CN': '1000 点', 'zh-TW': '1000 點', 'en-US': '1,000 credits' },
      { 'zh-CN': '立即发货', 'zh-TW': '立即發貨', 'en-US': 'Instant delivery' },
    ],
    { promotion_price_amount: '26.90' },
  ),
  demoProduct(
    9202,
    'unicorn-demo-game-5000',
    { 'zh-CN': '星港游戏点券 · 5000 点', 'zh-TW': '星港遊戲點券 · 5000 點', 'en-US': 'Starport Game Credits · 5,000' },
    { 'zh-CN': '大额点券包，库存状态清晰可见，适合长期游玩。', 'zh-TW': '大額點券包，庫存狀態清楚可見，適合長期遊玩。', 'en-US': 'A larger credit pack with clear stock status, ideal for regular players.' },
    9101,
    '/images/neon-demo/game-topup.png',
    '129.00',
    [
      { 'zh-CN': '5000 点', 'zh-TW': '5000 點', 'en-US': '5,000 credits' },
      { 'zh-CN': '自动发货', 'zh-TW': '自動發貨', 'en-US': 'Auto delivery' },
    ],
    { stock_status: 'low_stock', auto_stock_available: 7 },
  ),
  demoProduct(
    9203,
    'unicorn-demo-ai-month',
    { 'zh-CN': '灵感引擎 AI · 专业月卡', 'zh-TW': '靈感引擎 AI · 專業月卡', 'en-US': 'Inspire AI · Pro Monthly' },
    { 'zh-CN': '创作与效率工具会员，激活说明随卡密一并交付。', 'zh-TW': '創作與效率工具會員，啟用說明隨卡密一併交付。', 'en-US': 'A creative productivity membership; activation instructions arrive with the code.' },
    9102,
    '/images/neon-demo/ai-membership.png',
    '39.00',
    [
      { 'zh-CN': '专业版 · 30 天', 'zh-TW': '專業版 · 30 天', 'en-US': 'Pro · 30 days' },
      { 'zh-CN': '个人账号兑换', 'zh-TW': '個人帳號兌換', 'en-US': 'Redeem on your account' },
    ],
  ),
  demoProduct(
    9204,
    'unicorn-demo-ai-year',
    { 'zh-CN': '灵感引擎 AI · 专业年卡', 'zh-TW': '靈感引擎 AI · 專業年卡', 'en-US': 'Inspire AI · Pro Annual' },
    { 'zh-CN': '年度会员资格，付款后即时交付，支持订单查询。', 'zh-TW': '年度會員資格，付款後即時交付，支援訂單查詢。', 'en-US': 'Annual membership delivered after payment, with order lookup available.' },
    9102,
    '/images/neon-demo/ai-membership.png',
    '299.00',
    [
      { 'zh-CN': '专业版 · 365 天', 'zh-TW': '專業版 · 365 天', 'en-US': 'Pro · 365 days' },
      { 'zh-CN': '自动发货', 'zh-TW': '自動發貨', 'en-US': 'Auto delivery' },
    ],
    { promotion_price_amount: '249.00' },
  ),
  demoProduct(
    9205,
    'unicorn-demo-stream-quarter',
    { 'zh-CN': '星幕影音会员 · 季卡', 'zh-TW': '星幕影音會員 · 季卡', 'en-US': 'Starlight Video · 3 Months' },
    { 'zh-CN': '影音娱乐会员兑换码，支持游客购买和订单追踪。', 'zh-TW': '影音娛樂會員兌換碼，支援訪客購買與訂單追蹤。', 'en-US': 'An entertainment membership code with guest checkout and order tracking.' },
    9103,
    '/images/neon-demo/stream-pass.png',
    '78.00',
    [
      { 'zh-CN': '季卡 · 90 天', 'zh-TW': '季卡 · 90 天', 'en-US': 'Quarterly · 90 days' },
      { 'zh-CN': '游客可购买', 'zh-TW': '訪客可購買', 'en-US': 'Guest checkout' },
    ],
    { fulfillment_type: 'manual', manual_stock_available: 18 },
  ),
  demoProduct(
    9206,
    'unicorn-demo-stream-year',
    { 'zh-CN': '星幕影音会员 · 年卡', 'zh-TW': '星幕影音會員 · 年卡', 'en-US': 'Starlight Video · Annual' },
    { 'zh-CN': '全年会员兑换码，支持人工核验后快速交付。', 'zh-TW': '全年會員兌換碼，支援人工核驗後快速交付。', 'en-US': 'Annual membership code, verified and delivered promptly.' },
    9103,
    '/images/neon-demo/stream-pass.png',
    '268.00',
    [
      { 'zh-CN': '年卡 · 365 天', 'zh-TW': '年卡 · 365 天', 'en-US': 'Annual · 365 days' },
      { 'zh-CN': '人工核验', 'zh-TW': '人工核驗', 'en-US': 'Manual verification' },
    ],
    { stock_status: 'low_stock', fulfillment_type: 'manual', manual_stock_available: 5 },
  ),
  demoProduct(
    9207,
    'unicorn-demo-software-year',
    { 'zh-CN': '创作工具箱 · 年度授权', 'zh-TW': '創作工具箱 · 年度授權', 'en-US': 'Creator Toolkit · Annual License' },
    { 'zh-CN': '正版软件授权码示例，包含清晰的授权周期与交付方式。', 'zh-TW': '正版軟體授權碼範例，包含清楚的授權週期與交付方式。', 'en-US': 'A software license-code example with clear term and fulfillment details.' },
    9104,
    '/images/neon-demo/software-license.png',
    '128.00',
    [
      { 'zh-CN': '个人版 · 1 年', 'zh-TW': '個人版 · 1 年', 'en-US': 'Personal · 1 year' },
      { 'zh-CN': '自动发货', 'zh-TW': '自動發貨', 'en-US': 'Auto delivery' },
    ],
  ),
  demoProduct(
    9208,
    'unicorn-demo-software-team',
    { 'zh-CN': '创作工具箱 · 团队授权码', 'zh-TW': '創作工具箱 · 團隊授權碼', 'en-US': 'Creator Toolkit · Team License' },
    { 'zh-CN': '多人协作授权示例，展示会员购买和缺货状态。', 'zh-TW': '多人協作授權範例，展示會員購買與缺貨狀態。', 'en-US': 'A collaborative team-license example demonstrating member checkout and stock states.' },
    9104,
    '/images/neon-demo/software-license.png',
    '399.00',
    [
      { 'zh-CN': '团队版 · 5 席位', 'zh-TW': '團隊版 · 5 席位', 'en-US': 'Team · 5 seats' },
      { 'zh-CN': '会员购买', 'zh-TW': '會員購買', 'en-US': 'Member checkout' },
    ],
    { purchase_type: 'member', stock_status: 'out_of_stock', is_sold_out: true, auto_stock_available: 0 },
  ),
]

export const isUnicornDemoQuery = (query: Record<string, unknown>) => query.demo === '1'
