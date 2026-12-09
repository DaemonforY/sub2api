import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import QuotaResetSettingsCard from '../QuotaResetSettingsCard.vue'

const { getSettings, updateSettings, showSuccess, showError } = vi.hoisted(() => ({
  getSettings: vi.fn(),
  updateSettings: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string, params?: Record<string, unknown>) => (params ? `${key} ${JSON.stringify(params)}` : key) }),
}))
vi.mock('@/api/admin/payment', () => ({
  adminPaymentAPI: { getQuotaResetSettings: getSettings, updateQuotaResetSettings: updateSettings },
}))
vi.mock('@/stores', () => ({ useAppStore: () => ({ showSuccess, showError }) }))
vi.mock('@/utils/platformColors', () => ({ platformLabel: (p: string) => p }))

enableAutoUnmount(afterEach)

const stored = {
  enabled: true,
  price_per_usd: 0.4,
  max_per_day: 2,
  platforms: ['openai', 'anthropic'],
  platform_rules: { anthropic: { price_per_usd: 1.2, max_per_day: 1, max_account_usage_percent: 80 } },
  wechat_notice: true,
}

async function mountCard(data: Record<string, unknown> = stored) {
  getSettings.mockResolvedValue({ data: JSON.parse(JSON.stringify(data)) })
  const wrapper = mount(QuotaResetSettingsCard)
  await flushPromises()
  return wrapper
}

describe('QuotaResetSettingsCard platform rules', () => {
  beforeEach(() => {
    getSettings.mockReset()
    updateSettings.mockReset()
  })

  it('shows one rule row per enabled platform with its example price', async () => {
    const wrapper = await mountCard()
    expect(wrapper.find('[data-testid="quota-reset-rule-openai"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="quota-reset-rule-anthropic"]').exists()).toBe(true)
    // Claude: $50 × ¥1.2; Codex falls back to the global ¥0.4: $40 × 0.4.
    expect(wrapper.get('[data-testid="quota-reset-rule-example-anthropic"]').text()).toContain('"price":"60"')
    expect(wrapper.get('[data-testid="quota-reset-rule-example-openai"]').text()).toContain('"price":"16"')
  })

  it('hides the rules when no platform is on', async () => {
    const wrapper = await mountCard({ ...stored, platforms: [] })
    expect(wrapper.find('[data-testid="quota-reset-rules"]').exists()).toBe(false)
  })

  it('saves edited platform rules', async () => {
    updateSettings.mockImplementation(async (body: unknown) => ({ data: body }))
    const wrapper = await mountCard()
    await wrapper.get('[data-testid="quota-reset-rule-price-anthropic"]').setValue('1.5')
    await wrapper.get('[data-testid="quota-reset-rule-usage-anthropic"]').setValue('70')
    expect(wrapper.get('[data-testid="quota-reset-rule-example-anthropic"]').text()).toContain('"price":"75"')
    await wrapper.get('[data-testid="quota-reset-save"]').trigger('click')
    await flushPromises()

    expect(updateSettings).toHaveBeenCalledTimes(1)
    const body = updateSettings.mock.calls[0][0]
    expect(body.platforms).toEqual(['openai', 'anthropic'])
    expect(body.platform_rules.anthropic).toEqual({ price_per_usd: 1.5, max_per_day: 1, max_account_usage_percent: 70 })
    expect(body.platform_rules.openai).toEqual({ price_per_usd: 0, max_per_day: 0, max_account_usage_percent: 0 })
    expect(showSuccess).toHaveBeenCalled()
  })
})
