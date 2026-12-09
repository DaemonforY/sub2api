import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import SubscriptionsView from '../SubscriptionsView.vue'

const { getMySubscriptions, getQuotaResetQuotes, push } = vi.hoisted(() => ({
  getMySubscriptions: vi.fn(),
  getQuotaResetQuotes: vi.fn(),
  push: vi.fn(),
}))

vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: () => ({ t: (key: string, params?: Record<string, unknown>) => (params ? `${key} ${JSON.stringify(params)}` : key) }),
}))
vi.mock('vue-router', () => ({ useRouter: () => ({ push }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn() }) }))
vi.mock('@/api/subscriptions', () => ({ default: { getMySubscriptions } }))
vi.mock('@/api/payment', () => ({ paymentAPI: { getQuotaResetQuotes } }))

enableAutoUnmount(afterEach)

const now = Date.now()
const subscription = {
  id: 66, user_id: 79, group_id: 9, status: 'active',
  starts_at: new Date(now - 15 * 86400e3).toISOString(),
  expires_at: new Date(now + 15 * 86400e3).toISOString(),
  daily_usage_usd: 0.95, weekly_usage_usd: 0.95, monthly_usage_usd: 0.95,
  group: { id: 9, name: 'Claude', platform: 'anthropic', daily_limit_usd: 50, weekly_limit_usd: 200, monthly_limit_usd: 750 },
}

function quote(overrides: Record<string, unknown>) {
  return {
    subscription_id: 66, group_id: 9, group_name: 'Claude', available: true, blocked: false, can_buy: false,
    reason: 'not_blocked', price: 60, price_per_usd: 1.2, balance_price: 60, daily_limit_usd: 50,
    max_per_day: 1, resets_today: 0, boost_active: false, boost_until: null, ...overrides,
  }
}

async function mountWith(q: Record<string, unknown> | null) {
  getMySubscriptions.mockResolvedValue([subscription])
  getQuotaResetQuotes.mockResolvedValue({ data: { enabled: true, balance: 0, balance_pay_enabled: true, items: q ? [quote(q)] : [] } })
  const wrapper = mount(SubscriptionsView, {
    global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } },
  })
  await flushPromises()
  return wrapper
}

describe('SubscriptionsView 重置今日额度', () => {
  it('names the reset price before the quota is used up', async () => {
    const wrapper = await mountWith({})
    const hint = wrapper.get('[data-testid="quota-reset-advance"]')
    expect(hint.text()).toContain('quotaReset.advanceHint')
    expect(hint.text()).toContain('"price":"60"')
    expect(wrapper.find('[data-testid="quota-reset-button"]').exists()).toBe(false)
  })

  it('shows the buy button instead once a limit is used up', async () => {
    const wrapper = await mountWith({ blocked: true, can_buy: true, reason: '' })
    expect(wrapper.find('[data-testid="quota-reset-button"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="quota-reset-advance"]').exists()).toBe(false)
  })

  it('says nothing when the platform is not sold', async () => {
    const wrapper = await mountWith({ available: false, reason: 'not_supported' })
    expect(wrapper.find('[data-testid="quota-reset-advance"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="quota-reset-button"]').exists()).toBe(false)
  })
})
